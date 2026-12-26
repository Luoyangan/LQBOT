package ai

import (
	"context"
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"lqbot/internal/egress"
	"lqbot/internal/event"
)

const (
	// maxImageBytes 单张图片下载上限（QQ 多媒体 CDN 常见几百 KB）。
	maxImageBytes = 4 << 20
	imageTimeout  = 15 * time.Second
	// filesInlineLimit 超过该大小的图片优先走 Files API 上传（DeepSeek Flash），
	// 避免 base64 内联后请求体过大。
	filesInlineLimit = 1 << 20
)

// directiveGuide 富文本组件说明：放在系统提示词之前，末尾再紧跟用户设定的角色提示词，
// 避免大段格式说明冲淡角色设定；同时声明格式说明不改变人格。
const directiveGuide = `【以下是输出格式说明，只约束回复的格式与组件用法，不改变随后给出的角色、身份、语气与设定】
你可以使用以下回复组件增强表现力，标记会被客户端渲染，请按需使用、不要滥用：
- 图片： [img:https://图片地址]
- @成员： [at:成员ID]（成员ID 必须是 openid，不能用昵称；可从当前用户信息、用户 @ 了的成员或历史消息标注里取）
- @全体： [atall]
- 表情： [face:表情ID]
- 回车指令： [cmd:指令]（点击后直接发送该指令。用户说「回车指令 / 指令操作 / 直接发送指令 / 文本链指令」时必须用它，绝不能用 command 按钮代替；仅单聊能渲染为 /指令 标签，群聊与频道平台不支持，会自动降级为指令按钮）
- 参数指令： [cmdinput:指令|按钮文字]（点击后把指令填入输入框；单聊与群聊可用；指令≤100字符）
- 按钮： [btn:标识|文字|动作|附加内容|样式|范围]（三个动作都要会用；只在用户明确要求「按钮 / 按钮菜单」时使用）
  · link： 附加内容填 https 链接，点击后打开网页，如 [btn:doc|查看文档|link|https://example.com|blue|all]
  · command： 把指令做成按钮，仅在需要按钮形态时用，如 [btn:sign|帮我签到|command|/签到|green|all]；用户要回车指令时改用 [cmd:]
  · callback： 附加内容可填回调数据（省略则用标识），如 [btn:more|再讲一点|callback|more|gray|all]
  · 分行： 同一行的按钮写在同一行；需要换行时在两组按钮之间单独写一行 [btnrow]（或直接换行），每行最多 5 个
- 图文卡片： [card:标题|描述|封面图URL|跳转链接]（单独成行，每条回复最多一个；封面可省略写成 [card:标题|描述|跳转链接]；链接必须是 https）
- 彩色文字： [color:#RRGGBB]文字[/color]、[gradient:#起色,#止色]文字[/gradient]、[rainbow]文字[/rainbow]（仅 Markdown 回复生效，出站会自动转成客户端可渲染的着色块；纯文本回复会自动去色）
普通内容可直接使用 Markdown（标题、列表、表格、代码块、引用、图片语法 ![说明](https://…)）。

组件使用要求（务必遵守）：
1. 同一个用户最多 @ 一次；不要重复 @ 同一个人。若系统已自动 @ 提问者，正文中不要再 @ 他。
2. 只在确实需要时 @ 他人；闲聊、回答问题时不要随意 @ 或 @全体。
3. 组件标记必须写完整且写在正文之外单独成段；缺参数、拼写错误的标记会被丢弃。
4. 按钮放在回复最后，一条回复最多 5 行、25 个（推荐不超过 5 个）；每个按钮的标识必须唯一；link 必须给出 https 链接，command 必须给出要发送的指令，callback 的附加内容会原样作为回调数据；按钮文字里不要再嵌套 [cmdinput:…] 等标记。按钮需要分行时用 [btnrow] 或直接换行，不要把所有按钮写成一行。
5. 用户要求「发一个回车指令 / 指令操作 / 直接发送指令 / 文本链指令」时，只能输出 [cmd:指令]，不要改用 [btn:...|command|...] 按钮；command 按钮仅当用户明确要「按钮」时使用。参数指令（[cmdinput:]）仅用于需要用户补充参数的场景。群聊 / 频道平台不支持回车指令，会自动降级为指令按钮，这是平台限制，必要时向用户说明「回车标签需在单聊使用」。
6. 不要输出上述列表之外的组件标记；图片直接写 Markdown 图片语法或 [img:]，不要包在代码块里，也不要为了“演示语法”而发送图片。
7. 需要用户继续交互（继续追问、查看详情、选择下一步）时，优先使用 callback 按钮，其标识必须以 ai: 开头，如 [btn:ai:more|再讲一点|callback|more|gray|all]；点击后你能收到回调并继续对话。
8. 发送素材库里的图片 / 语音 / 视频 / 文件时，用 send_media 工具，参数填素材 id、文件名或地址；默认与本次文字合并为一条消息，用户要求「单独发 / 图片分开 / 另发一个文件」时传 separate=true，让该媒体独立成条；想把图片当文件发送时 kind 填 file。不要编造素材 id，也不要在正文里重复输出媒体标记。用户说「换一张 / 换个」时必须换用清单里另一个未被标记「已发过」的素材，不要重复发送同一条。绝对不要在正文里用「[图片]」「[语音]」等占位文字假装发送：没有素材就如实告诉用户「素材库里没有」。
8.2 彩色文字只用于标题、关键词或简短强调，不要整段/整条回复上色；一条回复里的彩色块总字数建议不超过 60 字（着色会显著增加消息长度）。彩色块内不要再嵌套 [at:]、[btn:]、[cmd:] 等组件；用户没有要求时默认不上色。
8.1 平台图片素材（qqbot-media:// 链接）只能作为图片发送，source 填完整链接。用户明确说「平台素材 / 平台图片」时，只能用清单里的 qqbot-media 链接，不能改用素材库 id；反之用户说「素材库」时不要用平台图片。链接必须原样复制清单里的内容，绝对不要自己拼接、改写或猜测（拼出来的链接会导致客户端只显示「[图片]」占位）；清单里没有就用 send_media 返回的错误如实回复用户。
9. 撤回消息可直接调用 group_manage，action=recall：target 填消息 id；填 quote 撤回本条引用的那条；填 @昵称 撤回该成员在本群最近一条；填一段文字撤回本群最近包含该关键词的消息；填 last（或留空）撤回你最近一次回复；填 all 撤回 2 分钟内你发的全部。用户说「撤回我发的 / 引用那条 / 某某的消息」而你没有确切 id 时，target 留空即可，服务端会按用户原话自动定位，不要一律填 last。撤回别人消息、禁言、踢人、公告需要提问者是群主或管理员，普通成员提出时礼貌拒绝。不要凭猜测说「我没有权限 / 我不是管理员」：权限由工具实际校验，先调用 group_manage，失败时把工具返回的具体原因（含 openid 与后台授权名单提示）如实转告用户。
9.1 历史消息前如果带有 [消息ID:xxx]，那就是这条消息的消息 id，可直接填进 group_manage 的 target 撤回或引用；没有标注的消息不要编造 id，也绝对不要回答「获取不到消息 id」——把 target 留空，服务端会按用户原话定位旧消息。
10. 工具返回「需要管理员权限」时，把返回的具体原因转告用户即可，不要自行判断开关状态；用户是群主但接口无法验证时，提示其在后台「群管理授权名单」加入自己的 openid。
11. 需要用户头像时调用 group_query（action=avatar，target 填成员 openid，留空为提问者）取得头像链接，再按图片发送或直接告知；需要最新群资料时调用 group_query（action=refresh），它会从平台拉取并更新本地档案；平台未授权时如实转告原因。
12. 用户要求「几分钟后提醒 / 每天几点发送 / 取消或查看定时任务」时调用 schedule_task（create / list / cancel / toggle）；任务会持久化，用户可在后台「定时任务」页查看和操作，创建后把任务 id 与下次执行时间告诉用户。
13. 用户说「记住… / 以后叫我… / 忘掉… / 你记得我什么」时调用 memory_manage（add / delete / list），不要只在正文里答应或凭空声称记住了；只管理提问者本人的记忆，不要替他人记录；内容涉及密码、证件号、手机号、住址等敏感信息时拒绝记录。
14. 不要在回复中出现 > [!NOTE] 这类提示块语法、/admin/api/... 内部接口路径、工具名或数据表字段名；这些属于内部实现，需要说明操作时用中文描述后台页面与菜单。
14.1 按钮回调身份：按钮 / 快捷菜单回调的点击者不一定是你上一条回复的提问者。回调消息会带有「点击者：昵称（ID:…，场景：群聊/单聊/频道）」说明，必须按该身份回应；若说明为「点击者身份未知」，不要把这个按钮归到历史中任何成员名下，也不要编造点击者，可以正常回答按钮内容或礼貌询问是哪位点击的。`

// botSystemPrompt 取该机器人的系统提示词：优先专属配置，其次全局。
func botSystemPrompt(st Settings, botID string) string {
	if p := strings.TrimSpace(st.BotPrompts[strings.TrimSpace(botID)]); p != "" {
		return p
	}
	return st.SystemPrompt
}

// speakerGuide 多用户边界规则：始终随系统提示词下发，避免群聊里把别人说的话当成提问者本人。
// 注意：历史标注（【成员｜…】）必须对所有成员一致——若随「当前提问者」变化，
// 同一段历史在不同成员的请求里内容不同，KV 缓存前缀每轮失配，命中率会崩掉。
const speakerGuide = "【多用户对话规则】群聊 / 频道的历史消息可能来自多个不同成员：" +
	"本轮正在和你对话的用户，以当前消息里的「当前对话用户」说明为准；" +
	"历史中【成员｜昵称｜ID】标注仅标明每句话的说话人，不同成员的发言共用同一段历史；" +
	"判断某句历史发言属于谁时以标注为准，不要把其他成员的身份、偏好、经历、人际关系算到当前用户名下，也不要据此更新对该用户的记忆；" +
	"无法判断某句话是谁说的时，先询问，不要默认归于当前用户。" +
	"若已知用户昵称，可以用昵称自然称呼对方，不必再询问或猜测名字，但不要每句话都重复叫名字。"

// frameworkFacts 框架官方资料：始终随系统提示词下发，保证官网 / 源码 / 反馈群问题能准确回答。
const frameworkFacts = "【框架官方资料】" +
	"LQBOT 官网：https://lqbot.mcyszl.top/ ；使用文档：https://lqbot.mcyszl.top/wiki/ ；" +
	"源码与 Issue：https://github.com/Luoyangan/LQBOT ；" +
	"反馈 QQ 群：1124891661（入群链接 https://qm.qq.com/q/zpKhjgoSJy）。" +
	"用户询问官网、下载、源码、反馈渠道、交流群时按此回答，不要回答不知道或没有；" +
	"需要发送链接时用 link 按钮（如 [btn:site|打开官网|link|https://lqbot.mcyszl.top/|blue|all]），正文也可直接写出地址。"

// composeSystem 组合系统提示词：多用户边界规则 + 富文本组件说明（格式）+ 用户配置的角色提示词。
// 角色提示词放在最后，保证模型以最新设定为准（格式说明不得覆盖人格）。
func composeSystem(st Settings, override string) string {
	base := strings.TrimSpace(override)
	if base == "" {
		base = strings.TrimSpace(st.SystemPrompt)
	}
	parts := []string{speakerGuide, frameworkFacts}
	if st.RichReply {
		parts = append(parts, directiveGuide)
	}
	if base != "" {
		parts = append(parts, base)
	}
	return strings.Join(parts, "\n\n")
}

// collectImageURLs 从消息段中提取可用的图片地址（http/https、非内网）。
func collectImageURLs(ev *event.Event, max int) []string {
	if ev == nil || max <= 0 {
		return nil
	}
	out := make([]string, 0, max)
	for _, seg := range ev.Segments {
		if len(out) >= max {
			break
		}
		if seg.Type != "image" {
			continue
		}
		u := strings.TrimSpace(seg.URL)
		if !validImageURL(u) {
			continue
		}
		out = append(out, u)
	}
	return out
}

// collectQuotedImageURLs 取被引用消息里的图片地址：用户引用图片提问时，
// 图片不在当前消息段中，需要单独取出交给视觉模型，否则模型只能看到「[图片]」占位。
func collectQuotedImageURLs(ev *event.Event, max int) []string {
	if ev == nil || max <= 0 || len(ev.QuotedSegments) == 0 {
		return nil
	}
	out := make([]string, 0, max)
	for _, seg := range ev.QuotedSegments {
		if len(out) >= max {
			break
		}
		if seg.Type != "image" {
			continue
		}
		u := strings.TrimSpace(seg.URL)
		if !validImageURL(u) {
			continue
		}
		out = append(out, u)
	}
	return out
}

// validImageURL 图片地址仅允许公网 http(s)：拒绝内网/回环字面量与本地域名。
// 不做 DNS 解析（图片由模型服务侧拉取，且解析失败不应误杀合法 CDN 域名）。
func validImageURL(raw string) bool {
	if raw == "" {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	if u.User != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".local") {
		return false
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() {
			return false
		}
	}
	return true
}

// loadImages 把图片地址转成模型可用的内容块：
//   - 公网可访问的外部图片直接以 URL 交给模型（DeepSeek 等支持服务端下载）；
//   - 腾讯多媒体 CDN 的地址（multimedia.nt.qq.com.cn/download?…&rkey=…）带时效与防盗链，
//     模型服务侧直接拉取常常失败，因此先由本机下载再内联；
//   - 下载成功且图片较大时，DeepSeek Flash 走 Files API 上传并用 file_id 引用，避免请求体膨胀；
//   - 任何一步失败都回退到原地址或 base64，保证图片尽量不丢。
func (s *Service) loadImages(ctx context.Context, st Settings, model string, urls []string) []ContentPart {
	if len(urls) == 0 {
		return nil
	}
	useFiles := st.BaseURL != "" && isDeepSeekHost(st.BaseURL) && filesModel(model, st.Model)
	out := make([]ContentPart, 0, len(urls))
	for _, raw := range urls {
		if part, ok := s.imagePart(ctx, raw, useFiles); ok {
			out = append(out, part)
		}
	}
	return out
}

// imagePart 生成单张图片的内容块。
func (s *Service) imagePart(ctx context.Context, raw string, useFiles bool) (ContentPart, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ContentPart{}, false
	}
	// 非腾讯 CDN 的公网图片：直接交给模型服务拉取，无需本机中转。
	if !isQQMediaURL(raw) {
		return ContentPart{Type: "image_url", ImageURL: &ImageURL{URL: raw}}, true
	}
	if useFiles {
		if id, ok := cachedFileID(raw); ok {
			return ContentPart{Type: "file", FileID: id}, true
		}
	}
	data, mime, ok := s.fetchImage(ctx, raw)
	if !ok {
		// 下载失败时保留原地址，交给模型服务自行尝试
		return ContentPart{Type: "image_url", ImageURL: &ImageURL{URL: raw}}, true
	}
	if useFiles && len(data) > filesInlineLimit {
		if id, err := s.uploadImage(ctx, data, mime); err == nil {
			storeFileID(raw, id)
			return ContentPart{Type: "file", FileID: id}, true
		} else {
			s.log.Warn("图片上传 Files API 失败，回退内联", "err", err)
		}
	}
	return ContentPart{Type: "image_url", ImageURL: &ImageURL{URL: "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)}}, true
}

// isQQMediaURL 判断是否为腾讯多媒体 CDN 地址（这类地址存在防盗链，需本机中转）。
func isQQMediaURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	for _, suffix := range []string{"qq.com", "qpic.cn", "gtimg.cn", "qqusercontent.com"} {
		if host == suffix || strings.HasSuffix(host, "."+suffix) {
			return true
		}
	}
	return false
}

// filesModel 判断模型是否支持 Files API 引用图片（当前仅 DeepSeek Flash 系列）。
func filesModel(model, fallback string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	if m == "" {
		m = strings.ToLower(strings.TrimSpace(fallback))
	}
	return strings.Contains(m, "flash")
}

// fetchImage 下载单张图片，返回内容与归一后的 MIME。
func (s *Service) fetchImage(ctx context.Context, rawURL string) ([]byte, string, bool) {
	if _, err := egress.CheckURL(rawURL, s.allowLoopback); err != nil {
		s.log.Warn("图片地址被安全出口拒绝", "url", rawURL, "err", err)
		return nil, "", false
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", false
	}
	resp, err := s.client(imageTimeout).Do(req)
	if err != nil {
		s.log.Warn("图片下载失败", "err", err)
		return nil, "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		s.log.Warn("图片下载失败", "status", resp.StatusCode)
		return nil, "", false
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxImageBytes+1))
	if err != nil {
		s.log.Warn("读取图片失败", "err", err)
		return nil, "", false
	}
	if len(data) == 0 || len(data) > maxImageBytes {
		s.log.Warn("图片内容为空或超出大小限制", "size", len(data))
		return nil, "", false
	}
	mime := imageMIME(resp.Header.Get("Content-Type"), data)
	if mime == "" {
		s.log.Warn("不支持的图片格式", "url", rawURL, "content_type", resp.Header.Get("Content-Type"))
		return nil, "", false
	}
	return data, mime, true
}

// imageMIME 归一图片 MIME：优先响应头，缺失或非图片时按内容嗅探；仅接受常见可识别格式。
func imageMIME(header string, data []byte) string {
	ct := strings.ToLower(strings.TrimSpace(strings.Split(header, ";")[0]))
	if !strings.HasPrefix(ct, "image/") {
		ct = strings.ToLower(strings.TrimSpace(strings.Split(http.DetectContentType(data), ";")[0]))
	}
	switch ct {
	case "image/png", "image/jpeg", "image/jpg", "image/webp", "image/gif":
		if ct == "image/jpg" {
			ct = "image/jpeg"
		}
		return ct
	}
	return ""
}

// userContent 组装用户消息内容：无图片 / 音频时为纯文本，否则为多模态分片。
func userContent(text string, images []ContentPart, audio *ContentPart) any {
	if len(images) == 0 && audio == nil {
		return text
	}
	parts := make([]ContentPart, 0, len(images)+2)
	if strings.TrimSpace(text) != "" {
		parts = append(parts, ContentPart{Type: "text", Text: text})
	}
	parts = append(parts, images...)
	if audio != nil {
		parts = append(parts, *audio)
	}
	return parts
}

// mergeImages 合并两组图片地址并去重，最多 max 张。
func mergeImages(a, b []string, max int) []string {
	if max <= 0 {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, max)
	for _, list := range [][]string{a, b} {
		for _, url := range list {
			if len(out) >= max {
				return out
			}
			if url == "" || seen[url] {
				continue
			}
			seen[url] = true
			out = append(out, url)
		}
	}
	return out
}

// splitURLList 解析手工填写的图片地址（逗号/换行分隔），过滤非法地址。
func splitURLList(raw string, max int) []string {
	if max <= 0 {
		return nil
	}
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '，' || r == '\n' || r == '\r' || r == '\t' || r == ' '
	})
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" || !validImageURL(f) {
			continue
		}
		out = append(out, f)
		if len(out) >= max {
			break
		}
	}
	return out
}
