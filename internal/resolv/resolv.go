// Package resolv 出站解析辅助：本地路由器 / 运营商 DNS 可能对部分域名
// 间歇性返回污染 IP（表现为 TLS 证书校验失败、连接到无关站点），
// 出站直连场景优先走公共 DNS（阿里 223.5.5.5 → 腾讯 119.29.29.29），
// 两者均不可用时回落系统解析。
//
// 额外提供 SRV 服务发现：cardvault 这类 API 服务可通过
// `_cardvault._tcp.<domain>` SRV 记录下发 host+port，客户端按
// priority 依次尝试。
package resolv

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"time"
)

// dnsServers 公共 DNS（按顺序尝试）。直发 UDP 查询，不依赖系统解析链路，
// 因此在系统 DNS 不可用（网络切换、路由器 DNS 失联、安卓 netd 未下发）时仍可用。
var dnsServers = []string{"223.5.5.5:53", "119.29.29.29:53", "114.114.114.114:53"}

// public 公共 DNS 解析器（PreferGo 直发 UDP 查询，不走系统解析链路）。
var public = &net.Resolver{
	PreferGo: true,
	Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		d := &net.Dialer{Timeout: 3 * time.Second}
		var lastErr error
		for _, srv := range dnsServers {
			c, err := d.DialContext(ctx, "udp", srv)
			if err == nil {
				return c, nil
			}
			lastErr = err
		}
		return nil, lastErr
	},
}

// 解析结果短期缓存：网络切换或系统 DNS 抖动期间，直接用最近一次成功结果，
// 避免「连接网关失败 / 获取 token 失败」连续刷屏导致长时间无法恢复连接。
const (
	dnsCacheTTL   = 10 * time.Minute
	dnsCacheLimit = 256
)

type dnsEntry struct {
	ips    []net.IP
	expire time.Time
}

var (
	dnsMu    sync.Mutex
	dnsCache = make(map[string]dnsEntry)
)

func cacheGet(host string) ([]net.IP, bool) {
	dnsMu.Lock()
	defer dnsMu.Unlock()
	e, ok := dnsCache[host]
	if !ok || time.Now().After(e.expire) || len(e.ips) == 0 {
		return nil, false
	}
	return append([]net.IP(nil), e.ips...), true
}

// cachePeek 忽略有效期读取（全部解析器失败时的兜底）。
func cachePeek(host string) ([]net.IP, bool) {
	dnsMu.Lock()
	defer dnsMu.Unlock()
	e, ok := dnsCache[host]
	if !ok || len(e.ips) == 0 {
		return nil, false
	}
	return append([]net.IP(nil), e.ips...), true
}

func cachePut(host string, ips []net.IP) {
	dnsMu.Lock()
	defer dnsMu.Unlock()
	if len(dnsCache) >= dnsCacheLimit {
		// 简单淘汰：清空整表（条目少、重建代价低）
		dnsCache = make(map[string]dnsEntry, dnsCacheLimit)
	}
	dnsCache[host] = dnsEntry{ips: append([]net.IP(nil), ips...), expire: time.Now().Add(dnsCacheTTL)}
}

// Lookup 主机名解析：IP 字面量直接返回；命中缓存直接返回；否则优先公共 DNS，
// 其次系统解析；全部失败时回落到过期的缓存结果。
func Lookup(ctx context.Context, host string) ([]net.IP, error) {
	if ip := net.ParseIP(host); ip != nil {
		return []net.IP{ip}, nil
	}
	if ips, ok := cacheGet(host); ok {
		return ips, nil
	}
	ips, err := lookupIPs(ctx, public, host)
	if (err != nil || len(ips) == 0) && ctx.Err() == nil {
		ips, err = lookupIPs(ctx, net.DefaultResolver, host)
	}
	if err == nil && len(ips) > 0 {
		cachePut(host, ips)
		return ips, nil
	}
	if stale, ok := cachePeek(host); ok {
		return stale, nil
	}
	return nil, err
}

func lookupIPs(ctx context.Context, r *net.Resolver, host string) ([]net.IP, error) {
	addrs, err := r.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	ips := make([]net.IP, 0, len(addrs))
	for _, a := range addrs {
		ips = append(ips, a.IP)
	}
	return preferIPv4(ips), nil
}

// preferIPv4 把 IPv4 排到前面。安卓上 IPv6 经常「有地址但不通」
// （运营商 IPv6 黑洞、路由器只下发前缀不给路由），排在前面的 AAAA
// 会白等一次超时；IPv4 连不通通常能立刻失败，留给 IPv6 的机会不受影响。
func preferIPv4(ips []net.IP) []net.IP {
	if len(ips) < 2 {
		return ips
	}
	out := make([]net.IP, 0, len(ips))
	for _, ip := range ips {
		if ip.To4() != nil {
			out = append(out, ip)
		}
	}
	for _, ip := range ips {
		if ip.To4() == nil {
			out = append(out, ip)
		}
	}
	return out
}

func cacheDelete(host string) {
	dnsMu.Lock()
	delete(dnsCache, host)
	dnsMu.Unlock()
}

// SRV 条目：按 service、proto、fqdn 查询后返回的 host:port + priority/weight。
type SRV struct {
	Host     string
	Port     uint16
	Priority uint16
	Weight   uint16
}

// LookupSRV 查询 `_<service>._<proto>.<domain>` SRV 记录；
// 返回已按 priority 升序、同 priority 按 weight 加权随机排序的条目。
// 任一解析器返回记录即成功；两者均无记录返回空切片（nil err）。
func LookupSRV(ctx context.Context, service, proto, domain string) ([]SRV, error) {
	q := "_" + service + "._" + proto + "." + domain
	if targets, err := lookupSRV(ctx, public, q); err == nil && len(targets) > 0 {
		return shuffleSRV(targets), nil
	}
	targets, err := lookupSRV(ctx, net.DefaultResolver, q)
	if err != nil {
		return nil, err
	}
	return shuffleSRV(targets), nil
}

func lookupSRV(ctx context.Context, r *net.Resolver, q string) ([]SRV, error) {
	_, recs, err := r.LookupSRV(ctx, "", "", q)
	if err != nil {
		return nil, err
	}
	out := make([]SRV, 0, len(recs))
	for _, rec := range recs {
		host := rec.Target
		// SRV 返回的 FQDN 末尾带 '.'，net.LookupHost 不认，要去掉
		if n := len(host); n > 0 && host[n-1] == '.' {
			host = host[:n-1]
		}
		out = append(out, SRV{
			Host:     host,
			Port:     uint16(rec.Port),
			Priority: rec.Priority,
			Weight:   rec.Weight,
		})
	}
	return out, nil
}

// shuffleSRV 按 priority 升序分组，同 priority 内按 weight 加权随机。
func shuffleSRV(recs []SRV) []SRV {
	if len(recs) <= 1 {
		return recs
	}
	// 先按 priority 分组
	sort.SliceStable(recs, func(i, j int) bool { return recs[i].Priority < recs[j].Priority })
	// 同 priority 分组内加权随机
	out := make([]SRV, 0, len(recs))
	for i := 0; i < len(recs); {
		j := i + 1
		for j < len(recs) && recs[j].Priority == recs[i].Priority {
			j++
		}
		group := recs[i:j]
		// 按 weight 加权随机：weight 为 0 的记录权重视为 1
		total := 0
		for _, r := range group {
			w := int(r.Weight)
			if w == 0 {
				w = 1
			}
			total += w
		}
		for len(group) > 0 {
			if total <= 0 {
				// 全部 weight=0 时退化为均匀
				n := len(group)
				idx := int(time.Now().UnixNano()) % n
				out = append(out, group[idx])
				group = append(group[:idx], group[idx+1:]...)
				continue
			}
			// 不用 math/rand，直接 time-based 简化——resolv 是一次性的，不需要严格的随机分布
			pick := int(time.Now().UnixNano()) % total
			acc := 0
			for idx, r := range group {
				w := int(r.Weight)
				if w == 0 {
					w = 1
				}
				acc += w
				if pick < acc {
					out = append(out, r)
					group = append(group[:idx], group[idx+1:]...)
					break
				}
			}
			// 重新算剩余 total
			total = 0
			for _, r := range group {
				w := int(r.Weight)
				if w == 0 {
					w = 1
				}
				total += w
			}
		}
		i = j
	}
	return out
}

// 拨号预算：单个 IP 的等待上限 + 单次解析最多尝试的地址数。
// 安卓上层 WebSocket 的握手上限会包住整个拨号过程，逐个 IP 各等满 timeout
// 会让「第一个地址不通」直接耗光预算；这里改成小步快跑，保证后面的地址有机会被尝试。
const (
	dialAttemptTimeout = 4 * time.Second
	dialMaxAttempts    = 4
)

// Dialer 返回逐 IP 直连的拨号器（按 Lookup 结果依次尝试，跳过本地 DNS）。
// timeout 是整次拨号（解析 + 全部 IP 尝试）的总预算，<=0 表示不额外限制。
func Dialer(timeout time.Duration) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		if timeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, timeout)
			defer cancel()
		}
		ips, err := Lookup(ctx, host)
		if err != nil {
			return nil, fmt.Errorf("resolv: 解析 %s 失败: %w", host, err)
		}
		if len(ips) > dialMaxAttempts {
			ips = ips[:dialMaxAttempts]
		}
		d := &net.Dialer{Timeout: dialAttemptTimeout, KeepAlive: 30 * time.Second}
		var errs []string
		for _, ip := range ips {
			if ctx.Err() != nil {
				break
			}
			conn, e := d.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
			if e == nil {
				return conn, nil
			}
			errs = append(errs, ip.String()+" → "+e.Error())
		}
		// 所有地址都连不上：丢弃本次解析结果，下次重试重新查 DNS。
		// 网关域名会轮换 IP，缓存 10 分钟一直用同一批已失效地址，
		// 表现就是「连接网关失败」持续刷屏且怎么重试都不恢复。
		cacheDelete(host)
		if len(errs) == 0 {
			return nil, fmt.Errorf("resolv: %s 没有可用的连接地址", host)
		}
		return nil, fmt.Errorf("resolv: 连接 %s:%s 失败: %s", host, port, strings.Join(errs, "; "))
	}
}
