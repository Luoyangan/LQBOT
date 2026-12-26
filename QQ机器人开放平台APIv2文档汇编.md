# QQ 机器人开放平台 API v2 官方文档汇编

> 来源：[QQ 机器人官方文档 - 开发文档 API v2](https://bot.q.qq.com/wiki/develop/api-v2/)  
> 抓取范围：`https://bot.q.qq.com/wiki/develop/api-v2/` 及其下级全部页面（以站点 sitemap 为准）。  
> 抓取日期：2026-12-26（最近核对，官方变更记录新增 20261223、20261225）  
> 页面数量：199  
> 说明：本文档由官方页面内容自动汇编，保留原文结构与参数表；接口以官方最新文档为准。

## 目录

- [一、概述与快速开始](#sec-0)
  - [启动接入（文档首页）](#page-1)
  - [获取访问凭证](#page-71)
  - [API 调用指南](#page-74)
  - [启动接入（dev-prepare/getting-started.html）](#page-78)
- [二、接口调用框架（鉴权、签名、OpCode、事件推送）](#sec-1)
  - [接口通信基础框架](#page-80)
  - [接口调用与鉴权](#page-84)
  - [事件订阅与通知](#page-83)
  - [opcode](#page-81)
  - [使用 Websocket 接入](#page-82)
  - [安全和授权](#page-85)
- [三、事件订阅机制（Webhook 与 WebSocket）](#sec-2)
  - [通用数据结构](#page-76)
  - [Webhook 方式](#page-77)
  - [WebSocket 方式](#page-79)
- [四、消息收发](#sec-3)
  - [消息收发概述](#page-177)
  - [富媒体消息概述](#page-182)
  - [消息交互概述](#page-183)
  - [消息类型](#page-188)
  - [素材管理](#page-178)
  - [消息对象(Message)](#page-179)
  - [表情表态](#page-181)
  - [消息按钮](#page-180)
  - [文本交互](#page-185)
  - [结构化卡片消息](#page-184)
  - [Embed 消息](#page-186)
  - [Markdown 消息](#page-189)
- [五、群聊管理与群消息](#sec-4)
- [六、频道（子频道）接口](#sec-5)
  - [获取机器人在频道可用权限列表](#page-103)
  - [接口权限对象](#page-105)
  - [发送机器人在频道接口权限的授权链接](#page-104)
  - [删除子频道公告（2022年3月15日后废弃）](#page-107)
  - [删除频道公告【已下线】](#page-106)
  - [公告对象(Announces)](#page-109)
  - [创建子频道公告（2022年3月15日后废弃）](#page-113)
  - [创建频道公告【已下线】](#page-110)
  - [音频控制](#page-112)
  - [机器人下麦](#page-111)
  - [语音对象](#page-114)
  - [机器人上麦](#page-115)
  - [删除帖子](#page-116)
  - [论坛事件对象(ForumEvent)](#page-120)
  - [获取帖子详情](#page-117)
  - [获取帖子列表](#page-118)
  - [论坛对象(forum)](#page-119)
  - [开放论坛事件对象(OpenForumEvent)](#page-121)
  - [发表帖子](#page-124)
  - [删除精华消息](#page-123)
  - [获取精华消息](#page-122)
  - [精华消息对象(PinsMessage)](#page-126)
  - [添加精华消息](#page-125)
  - [删除日程【已下线】](#page-127)
  - [获取日程详情【已下线】](#page-129)
  - [获取频道日程列表【已下线】](#page-130)
  - [日程对象(Schedule)](#page-128)
  - [修改日程【已下线】](#page-132)
  - [创建日程【已下线】](#page-131)
  - [子频道对象(Channel)](#page-133)
  - [频道对象(Guild)](#page-135)
  - [用户对象(User)（server-inter/channel/manage/user/model.html）](#page-136)
  - [频道私信](#page-134)
  - [频道消息事件](#page-137)
  - [内嵌格式](#page-139)
  - [撤回子频道消息](#page-144)
  - [发送子频道消息](#page-140)
  - [获取频道和当前人信息](#page-141)
  - [开放数据域加密](#page-143)
  - [获取子频道用户权限](#page-149)
  - [获取子频道身份组权限](#page-146)
  - [子频道权限对象(ChannelPermissions)](#page-147)
  - [修改子频道用户权限](#page-148)
  - [修改子频道身份组权限](#page-150)
  - [删除频道身份组成员](#page-153)
  - [删除频道身份组](#page-155)
  - [获取频道身份组列表](#page-151)
  - [修改频道身份组](#page-152)
  - [创建频道身份组](#page-156)
  - [创建频道身份组成员](#page-154)
  - [音视频/直播子频道成员进出事件](#page-157)
  - [获取子频道在线成员数](#page-159)
  - [频道成员事件](#page-161)
  - [删除频道成员（server-inter/channel/role/member/delete_member.html）](#page-162)
  - [获取频道成员详情](#page-160)
  - [获取频道成员列表（server-inter/channel/role/member/get_members.html）](#page-169)
  - [获取频道身份组成员列表](#page-163)
  - [成员对象(Member)（server-inter/channel/role/member/model.html）](#page-164)
  - [频道身份组对象(Role)](#page-165)
  - [频道指定成员禁言](#page-168)
  - [频道全员禁言](#page-167)
  - [频道批量成员禁言](#page-170)
  - [获取频道消息频率的设置详情](#page-172)
  - [频道消息频率设置对象 (MessageSetting)](#page-173)
- [七、菜单与面板](#sec-6)
  - [自定义菜单与指令面板](#page-174)
- [八、用户接口](#sec-7)
  - [用户模块](#page-187)
  - [事件](#page-191)
- [九、开放接口 V2（自动生成接口文档）](#sec-8)
  - [接口文档索引](#page-0)
  - [删除子频道](#page-3)
  - [获取子频道详情](#page-2)
  - [修改子频道](#page-4)
  - [获取通用 WSS 接入点（autogen/api/gateway.get.html）](#page-5)
  - [获取频道详情](#page-7)
  - [获取子频道列表](#page-6)
  - [创建子频道](#page-8)
  - [互动事件响应](#page-9)
  - [获取机器人详情](#page-10)
  - [获取机器人频道列表](#page-11)
  - [获取用户基本信息](#page-194)
  - [生成分享链接](#page-12)
  - [群聊分片上传完成](#page-13)
  - [群聊富媒体预上传](#page-14)
  - [入群申请审批](#page-16)
  - [群成员批量移除](#page-15)
  - [获取机器人群内状态](#page-17)
  - [群聊富媒体上传](#page-18)
  - [获取群基本信息](#page-19)
  - [查询群公告列表](#page-195)
  - [入群申请列表拉取](#page-20)
  - [群黑名单查询](#page-21)
  - [群黑名单操作](#page-23)
  - [获取群成员列表](#page-22)
  - [获取群成员信息](#page-24)
  - [发送群聊消息](#page-25)
  - [撤回群聊消息](#page-26)
  - [查询群禁言状态](#page-27)
  - [设置群成员禁言](#page-30)
  - [查询入群自动审批策略列表](#page-29)
  - [创建入群自动审批策略](#page-28)
  - [删除入群自动审批策略](#page-31)
  - [修改入群自动审批策略](#page-36)
  - [执行入群自动审批策略](#page-32)
  - [修改入群自动审批策略的白名单号码](#page-34)
  - [查询全局自定义菜单](#page-33)
  - [修改全局自定义菜单](#page-35)
  - [查询指令面板列表](#page-37)
  - [创建指令面板](#page-38)
  - [删除指令面板](#page-39)
  - [查询指令面板详情](#page-40)
  - [修改指令面板](#page-41)
  - [修改指令面板关联对象](#page-43)
  - [单聊分片上传完成](#page-44)
  - [单聊富媒体预上传](#page-42)
  - [单聊富媒体上传](#page-47)
  - [发送单聊消息](#page-46)
  - [撤回单聊消息](#page-45)
  - [流式发送单聊消息](#page-48)
- [十、事件列表（自动生成事件文档）](#sec-9)
  - [单聊消息事件](#page-52)
  - [单聊消息接收开启](#page-49)
  - [单聊消息接收关闭](#page-50)
  - [子频道创建](#page-51)
  - [子频道删除](#page-55)
  - [子频道更新](#page-53)
  - [用户添加好友](#page-54)
  - [用户删除好友](#page-56)
  - [机器人加入群聊](#page-57)
  - [群@机器人消息](#page-60)
  - [机器人退出群聊](#page-58)
  - [机器人主动消息开关变更](#page-196)
  - [机器人接收消息范围变更](#page-197)
  - [机器人管理员权限变更](#page-198)
  - [用户申请加群事件](#page-62)
  - [群成员加入](#page-59)
  - [群成员退出](#page-61)
  - [群成员角色变更](#page-199)
  - [群消息（全量模式）](#page-63)
  - [群聊消息接收开启【已下线】](#page-66)
  - [群聊消息接收关闭【已下线】](#page-64)
  - [频道创建](#page-65)
  - [频道解散](#page-67)
  - [频道更新](#page-68)
  - [互动事件](#page-69)
  - [订阅消息授权状态变更](#page-70)
- [十一、错误码与排错](#sec-10)
  - [错误与调试（dev-prepare/error-trace/）](#page-73)
  - [WebSocket](#page-75)
  - [业务报错返回的数据信息(Data)（gateway/error/data/model.html）](#page-87)
  - [websocket 错误](#page-86)
- [十二、更新日志（变更记录）](#sec-11)
  - [变更记录](#page-72)
- [十三、频道（Guild）开放接口（openapi 目录）](#sec-12)
  - [表情对象](#page-88)
  - [业务报错返回的数据信息(Data)（openapi/error/data/model.html）](#page-91)
  - [错误与调试（openapi/error/error.html）](#page-89)
  - [删除频道成员（openapi/member/delete_member.html）](#page-90)
  - [获取成员详情](#page-94)
  - [获取频道成员列表（openapi/member/get_members.html）](#page-92)
  - [成员对象(Member)（openapi/member/model.html）](#page-95)
  - [表情表态对象](#page-93)
  - [获取用户频道列表](#page-96)
  - [获取用户详情](#page-97)
  - [用户对象(User)（openapi/user/model.html）](#page-99)
  - [获取带分片 WSS 接入点](#page-98)
  - [获取通用 WSS 接入点（openapi/wss/url_get.html）](#page-100)

<a id="sec-0"></a>

## 一、概述与快速开始

<a id="page-1"></a>

### 启动接入（文档首页）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/

#### 账号注册

QQ 机器人：一个机器人可以被添加到 `群聊/频道` 内互动对话，QQ 用户也可以直接跟机器人 `单独对话`。

注册地址：[QQ 开放平台官网 (opens new window)](https://q.qq.com/#/)

#### 接入票据

注册创建机器人后：获得的开发机器人接入票据 `AppID` `AppSecret`

| 名称 | 描述 | 备注 |
| --- | --- | --- |
| AppID | 机器人 ID | 必须使用 |
| AppSecret | 机器人密钥 | 用于在 oauth 场景进行请求签名的密钥 |
| Token(已弃用) | 机器人 Token | 可用于调用开放接口的鉴权。 |

Token 的鉴权方式已废弃，请使用更安全的 `Access Token` 鉴权方式。

开发过程中如遇任何问题，可联系 QQ 机器人反馈助手反馈。

![QQ 机器人反馈助手](data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAGQAAABkCAYAAABw4pVUAAAO+0lEQVR4Xu1dCahVRRjWLDdScyNBE3GB1DSVIhQjqAxXRKJUUJSQxEJDlExIDKVVrIiM3LHEBYXAxHADxS0RccsFtzS1MlNzywrhxjf1HX7/8995c869973b63zwwZsz/6zfPWdm/plzXo1chrJCDX0hQ9UiE6TMkAlSZsgEKTNkgpQZMkHKDF5Bzp8/n1u9enVqbt++PcpLxx08eFCUVDF0+n379rnrd+7cicWRmzdvzpteklizZo0LHz9+3IWvXbsWs0GbdPokRJ/64BUEGdSoUSM1+/XrF+Wl4yZPnixKqhg6/SuvvOKu//7777E48rHHHsubXpJo2rSpC8+aNcuFDx8+HLNBm3T6JESf+pAJUuM/KkgSvPjiiy6NFCQNtmzZEmvQnj17XNycOXNcuF69eiqVDZ3P6NGjtUkiQdDGJGA+mSD/QudTbQTp3bt3rk2bNiYJSxDacMAkrly5EsuHbNGiRawjKcj169dz33//fe7YsWOR/e3bt13cm2++6cKDBg2KyoEt+MQTT7h87r///lh599xzj4tr3LixCz/11FNROsISROdDoq+IkgmCgnQnaRtLENrgVyfx66+/xvLxkYIQcgzB3wDGF4TlGEKgk3We+dipUyed3BREpyPRV9qm7AR59dVXc2+99VZuw4YN7roUZPr06RUSaTV13OOPP+7ySytInz59XH6ffvqpTl79BCE5y5KChACdLPORYwj+lnFpBeEYYqHaCvLyyy/nfvjhh9yBAwdi6S9fvuziLl68GF0jBgwYkHvooYfccx5p6tat62zB9u3buzgStgRtMK4grkmTJlG5Mg34/vvvO9uffvpJlPwPqq0gFgnMgBDGrzkfOMuS5BhigTaYuQGLFy+OlUvg7sX1/8UY4iORCZIHliAhsAQh0EjEWSt1loXOAuQ6JAQcQyAWgBmZ7iRLEM3/1DokBJkgcTCfogmCCoQSAyPSSEEYt2DBgtzKlStzM2fOdOGXXnopsmFZPkHeeOONKB/gzz//jPJetmyZy5s2Y8eOdWGQ+ViC0KZBgwYuHCII2qjb7SPzKZogaWiNIVwYotEIw12hbXyCcNprORd9C0PaWIIQSVwnaVmQIPD9owJpOW3atCgvXlu6dGlu3bp1ubffftuFhwwZ4sIgbWbPnu3CmH6yIcSECROczeuvv+5ssIfBdLhbACzoEIYtwXyQJ9KhDKYj8EtGmJ1mCYI26XYmodwjsuAVpBTQY4i1MOQsS1KjFM5FDUuQUqPySvoXmSB+eEsKGUMwuGlwEMMtStBeOxct+ATRrpO0tATRY4gE0+Fxp6HzJku6DsnHTJBKFASb/OhAyZYtW95V6H333eceQ5KYksIWAzivMf0ff/yhi4nhwoULsXKZD9caw4YNi9nAryXr1rlz5yhOd5YUhHl/++23zhaPUeDkyZOx+t+4cSNKRzBO79/IvqEN+tQHryAWfK4TEnN6AL8mXisUugxOeyV83l6dXgrCaxSCkEKGgOsvi6HwWmJ3D7evvIUxXcWA3KtXL1cQFlMI0/8Djhw50qUZM2ZMrEKLFi2K8gStPQfi3LlzkR3zGTFihCsL009c/+ijjyJ7LAhZF/Djjz+O4nitVatWLh+IpfMOEQSPHFl/SUzFUUbPnj1LI4jPdYKNIFyXY4iuhFUhzrJIuTDUKOaeOuHbDwkRBOOiTkfCZQ9gc0vHhcJrKQVBZSUhCDqza9eukT3C+UjgzkK4fv36Ll/sS+i8SSz6dMMoyMKFC10+GNM0bt686dL/9ttv0TXm2bdvX5cOe+o6bwpy69Yt9zfGFNaf6Z955hlnW7t27SiO6X2CMD0Xr/kQLIgmCi0E8lGRhHpP3UJS1wlJQSz3u7bFTFLH+QQhC5plZYKUsSAh0IWHrEPQCUnKIKwxRLvfQ6HrjR+LhraxBNEs+jokEyS/TZUIcubMGXdr0x1eEWhLbty4MRZ39epVF/7mm2/cWmD48OFRZYn58+e7uHfffTe6pnH06FGX35dffhld04LggBvykcTBOmDbtm3RNV1vTKl1OsZ16dIl6mzGaSFKJkgpYY0hBBvp21O3oAUJ3THUkGsqbeOb9moWXZBLly65BrARErh7cH3Xrl06yj2WmE6nRychPG7cOFdBuBfQ8SBtX3vtNRceNWpULP3evXtdWB9JBbQguBuYNzskRJDPPvvMpZF+MwKLP+ap85ZC4PrgwYOj+tN269atoqQ44rUR8I0h1sKQkFuWOr1vYchr6CwADdHp9Y6hhBZEgvmECEJYC0MLsj0g+gbAIzMkvYTXMhOkzASxQOci1yGYe+sK0bloIUQQErd4EmhB5BhC8BEjnYsEV90hsywfKYiVvqAxxEImSMWsUkHgm0HDZePbtm3rHi0W4Z+iPQd4xsnrIKeoEvAkw/a9995zYeyvMP3OnTtdukmTJrlwx44dozoRyBM2n3zySaxuqAvirDO9um4+om903ozD+zA+FCyIhP6lWCx0YYjGwTbkGJCkhhxDSLpOCoXlOglFsCUeAyBv6/79+0fXSBb+3HPPuU4ZOHBgrGJYdMF2x44dLl94ZmEL6vy++uqrWPmtW7d2+VCQv/76K0qPv4GkgjA96gKgbihr+fLlkb2u2/r166M4YsmSJS4OgiA/7N2wDKY7deqUTnYX4jXNA91AH60dQ03fUVJSjiE6zpplEUkF0UjqXCS4Y2jNssiijSEYMMGaNWu6jO+9914XlvvYtMGRTjw+MF7wGm1gjzAaDRtJ2mCvATa40wjdsMoQ5OGHH47VjXz++edj9cf7Kag3BEEY7h2drmiCEHoMkbMsIuTUieU6IbkOkdA2lSFIUpbc/W4hEyQ/q1QQPrJwm/KW1Y8suV1Jm27dulX4yLIEoU2PHj3uKh9bwAT+xjUcnNB5s24kHossj8B2MOKQt+5InZ9Vbz6OrUcWbfFtFh9SC0JahxxCFoa+Qd0ShOC0l0QHEPgb1zCb0ZBpNAm5P67pg7a1BvVQeC3xxR1OCUkcrUGD8UIlCrIE4bRXHvFh+g8//NClnzFjRixvpn/66acjW41Vq1a59DgoB1spyNy5c13coUOHXPjs2bOxvCdOnOhssMDUneUThPl89913zhZeZ503WTJBrD11ftXAci5q27RjCOlznaBTYSMF0cDKWOfpcy76BCF5lFS+BKRZKYLQBfDjjz+6uHnz5rmwfPVYuwvk+xm8dvr0aRemIHheM043DOMFXQ4aliD41UoXxhdffBHLE3cR4qTrhMARH1l/HEXV7eeCVgrCOI5LlSJIsUFBfM5FSQ1LEI4hIbScixo+97sUhPAtDEPhtcwE+Q8KYrnfffQ5FzVDxhBJTCsBDrTycUTQ/S5J+NzvBPfUQ1wnaZC/p3OZIBbKTpChQ4e6RuEUOyAF4Ya+RdpQkBUrVrh8cNZW25L79++PyiXwjRSkwzoGNvC6akFwAAJxGOQJpAEbNWoUE4RxOHCBMPZzeI0kLEFoU6dOHRfHQw7oq6RILEiI68SCFsQaQ0LA2RjuAkCulCmIBdqkJWEJom1JeQwoFN5e9AmCIy6Yy3/++eexw2SkPCjHfPB+CeLw60FYCsJ0J06ccGHs3PEaQUGweMR1TL+ZNwXB0STEff3111E61lG/5RRK1oMH5SxBXnjhBVfGo48+6sLNmjWL0pE4PuVDakHIpAtDTWuWhYoD8lFHWOsVMu0YkoaWICV3LmaC5GeVCCLBDOk6IXxjSMiOoTXLsgQhuWq3Zlmkz7mIPAGUwWsalvudCBlDrFkW4zJB/gXjqp0g+LQeHjPkI488Er2uReALP4jDd0wYp/nBBx84G/mpPcbhZVHEYUqs0+GRg7jx48fH4ridHCIIjg8xnQZfaZMk8FozwvhMLUEbvjKO1/VkH4G0KeiVNgn9KyB9R0nlGKJheXsJ3+l3Pe2VCNkPoSClQMlfi8Z/MMDtC6IDQX58krQEweEG2PIVaovW4Erg3RGkf+edd2LpOG31CfLss8/G0rH+U6dOjcXlw88//xyzwbsrCMOTrAFPMsvRZD4V/VcIryBJZ1kavjHEooY1hpA+QSwSvh+ChuVctMaQEDCfgsYQfOyYn4Yg8JFhhJs3b+4KwC8WFbeIRaNufLt27Vz6Bx980IVr1aoV+/wE37KSgtCGnW4J0r17d2ej72LZoRTkgQceiJXL/W7cGQjL17Jp8+STT7owxjfdXh7U++WXX2JxzKcgQXzgjmFSonKA5TqhjTXLInxjCGFtqxIURLrfacPBG48WnT6ElboO0cgEibNKBUkKXTFSCqIRMoaEOhcJawwh9RRYPmp80PlUyjqkUOhKk5kgd8NbUjE/gskPXWpu2rRJlPgP+IFK/q8PiyGCYF+EdSHw/RJdBxILWdiy0yxB+BFMTMkJXbcOHTrE+qIogshpbxrKjkgC37vfZIgg8hhQCHC3whbjG2AJws71uU58LJogqEAouWINEQSuBH7ImAgRBIfxkAbHVlku3RLYKUQcpt2M04BPTpcLlw9sMd0FLEFwZ8BGfqeLNngfRvcFSZuiCZIErECIIHhu6zJCBCGtg3I+9zvhcy4SliAWaMNZlgXaZILkQbURRLtOJAmfIL7D1oQliIZ1Louw1iGaSc9lhdAnSCjiLRXIBKnGgmCgB3nUxicI/+WRpAY+14rr+FAmgekmysAJfcStXbs2VkdSCsK6kfDaAmkFwbRd50nysHY+VJog2tYnSFro/RDr9DtpuU5Ia9obwpK7TkopCD6liorzAwAWMDWFDc+AVQTsv2CVzDQgwpKsvyXIlClT7kovH31Mj7tQt4XUgsCjrMs/cuRIVK6FKhOEDHWdJIFvlpXWuUjIVbemFqRSDsql/deruvINGzZ0afCZWdwJFnHcVJeP91MQp/1OAA6hIQ7f20Levn+9agmCN8ZggzslX9uQTseRu3fvjsqvNEFCECIIxxC5DvGR8Lnf9RgiofOzBCE5hiQFPRRkJsj/SZA09Ali0QdtazHk5KIFnU9aQQiOIRaLNstKw0yQOAsS5Pz58y6DtJT/AEvHWfRB21rkIQUMzghv3rxZ5WJD52N9YDMJsH7ReZLoUx+8gmSofGSClBkyQcoMmSBlhkyQMkMmSJkhE6TM8DeZrT+grg5FvwAAAABJRU5ErkJggg==)

#### SDK DEMO

快速搭建机器人服务端可参考以下 SDK DEMO。（SDK 仅提供接入参考，详情能力以官方文档能力描述为准）

Go: [botgo (opens new window)](https://github.com/tencent-connect/botgo)

Python: [botpy (opens new window)](https://github.com/tencent-connect/botpy)

NodeJs: [bot-node-sdk (opens new window)](https://github.com/tencent-connect/bot-node-sdk)

<a id="page-71"></a>

### 获取访问凭证

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/access-token.html

QQ 机器人开放平台提供以下类型的访问凭证：

| 凭证类型 | 是否需要用户授权 | 说明 |
| --- | --- | --- |
| access_token | 否 | 机器人身份调用 API 时使用的凭证，可读写的数据范围由机器人的权限范围决定。适用于机器人主动发消息、管理群聊等场景。 |

#### 获取 access_token

##### 请求

| 基本 |  |
| --- | --- |
| HTTP URL | https://api.bot.qq.com/app/getAppAccessToken |
| HTTP Method | POST |

##### 请求参数

| 属性 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| appId | string | 是 | 在开放平台管理端上获得。 |
| clientSecret | string | 是 | 在开放平台管理端上获得。 |

##### 返回参数

**成功响应**

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| access_token | string | 获取到的凭证。 |
| expires_in | number | 凭证有效时间，单位：秒。目前是 7200 秒之内的值。 |

**失败响应**

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| code | number | 错误码，取值见下方「业务错误码」。 |
| message | string | 错误信息，仅用于人工排查，内容可能随时调整。 |

注意

该接口的业务错误通过响应体的 `code` 返回，即使调用失败，HTTP 返回码仍为 `200`。请优先依据 `code` 判断请求是否成功，不要只依赖 HTTP 返回码；也不要依据 `message` 判定错误类型。详见下方「错误返回码」。

##### 错误码

###### 业务错误码

| 错误码 | 错误信息 | 排查指南 |
| --- | --- | --- |
| 100001 | Too many requests | 请求过于频繁，请降低调用频率后重试 |
| 100007 | appid invalid | AppID 无效，或机器人状态不正常（被封禁或已删除），请检查 AppID 是否正确以及机器人状态 |
| 100016 | invalid appid or secret | AppID 或 ClientSecret 不正确，请检查传入的 appId 和 clientSecret 是否与开放平台管理端一致 |
| 10004 | 机器人不存在 | AppID 对应的机器人不存在，请确认 AppID 是否正确 |

##### 调用示例

```shell
curl --location 'https://api.bot.qq.com/app/getAppAccessToken' \
--header 'Content-Type: application/json' \
--data '{
  "appId": "APPID",
  "clientSecret": "CLIENTSECRET"
}'
```

##### 返回示例

**成功**

```json
{
  "access_token": "ACCESS_TOKEN",
  "expires_in": "7200"
}
```

**失败**

```json
{
  "code": 100007,
  "message": "appid invalid"
}
```

#### 凭证有效期与刷新

目前 `access_token` 生命周期默认 `7200` 秒（2 小时），开发者需要在过期后自行刷新 `access_token`，保证调用链路权限正常。

* 每次请求不会刷新新的 `access_token`，在有效期内重复获取会返回相同的值
* 在上一个 `access_token` 接近过期时间 `60` 秒内，获取 `access_token` 时，会获得一个新的 `access_token`，老的 `access_token` 在这个 `60` 秒内仍然有效
* 建议开发者在服务端设置定时刷新凭证的业务逻辑，以防止过期

#### 使用访问凭证

在每次调用 OpenAPI 开放接口时，需要在 HTTP 请求头中引入 `access_token` 进行调用权限验证。

**请求头**：

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 格式值： QQBot ACCESS_TOKEN |

**示例**：

```shell
curl --location 'https://api.bot.qq.com/users/@me' \
--header 'Authorization: QQBot ACCESS_TOKEN'
```

注意

为了安全考虑，请勿在应用前端使用访问凭证。请在应用服务端发起 API 访问请求。

<a id="page-74"></a>

### API 调用指南

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/api-call-guide.html

QQ 机器人开放平台提供了基于 HTTPS 协议的 OpenAPI 接口，开发者可以通过这些接口实现消息收发、群聊管理、频道管理等功能。

#### 调用方式

##### 统一请求地址

```text
https://api.bot.qq.com
```

##### 鉴权方式

调用 API 时，需要将 access_token 放入请求 Header 中：

```text
Authorization: QQBot {ACCESS_TOKEN}
```

##### 请求示例

以发送单聊消息为例：

```shell
curl -X POST 'https://api.bot.qq.com/v2/users/A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4/messages' \
-H 'Authorization: QQBot {ACCESS_TOKEN}' \
-H 'Content-Type: application/json; charset=utf-8' \
-d '{
  "content": "Hello World",
  "msg_type": 0,
  "msg_id": "previous_msg_id"
}'
```

##### 响应结构

API 调用成功时，响应体直接返回业务数据；调用失败时，响应体包含 `err_code`、`message` 等错误信息：

* **err_code**：错误码。成功时为 0
* **message**：错误信息
* **trace_id**：链路追踪 ID，用于问题排查

**成功响应示例**：

```json
{
  "id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "timestamp": "2026-07-21T10:30:00+08:00"
}
```

**失败响应示例**：

```json
{
  "err_code": 40034005,
  "message": "回复消息msg_id已过期",
  "trace_id": "4a8a61565b909f199b1ec169fdd6f49e"
}
```

注意

请不要依据 `message` 来判定一个请求是否失败，`message` 可能会随时调整，建议根据 `err_code` 判断请求是否失败。

#### 唯一身份机制

不同的 `bot(AppID)` 获取到的用户 `openid`，群 `openid`，频道 `openid` 均不相同，若跨业务有关联用户身份需求，后续提供跨 `AppID` 绑定后，使用类似 `unionid` 的机制打通身份。

举例

* 不同 `bot` 在单聊场景，获取到的用户唯一识别 `openid` 不一样，称为 `user_openid`
* 不同 `bot` 在群聊场景，获取到的群唯一识别号 `openid` 不一样，称为 `group_openid`
* `bot` 在群聊场景，获取到用户在群内的唯一识别号，称为 `member_openid`

#### 全链路追踪

平台的链路追踪 `TraceID` 可通过两种方式获取：

* **HTTP 响应头**：`X-Tps-trace-ID` 字段
* **响应 Body**：返回体中的 `trace_id` 字段

如果开发者有无法自行定位的问题，需要找平台协助时，可提取该 ID 提交给平台方，方便查询相关日志。

#### 错误处理与重试策略

调用失败时，请依据响应体中的 `err_code` 判断错误类型，不要依据 `message` 判断（它可能随时调整）。只有以下错误可以重试，其它错误均不能重试。

##### 可以重试

| 错误码 | 说明 | 重试方式 |
| --- | --- | --- |
| 50000000~59999999 | 服务端内部错误 | 采用指数退避（如 1s、2s、4s…）加随机抖动，并限制总重试次数 |
| 40011027 | AccessToken 无效或过期 | 重新调用 [获取 access_token](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/access-token.html) 接口获取新的凭证后再重试 |

注意

「可重试」不等于无限重试。请始终设置总重试次数上限，并使用指数退避加随机抖动，避免重试风暴。

##### 处罚策略

对于开发者无限重试等异常调用，平台将会对该机器人暂停使用该接口能力的处理。请遵循上述重试策略，合理控制重试次数与调用频率。

##### 不要重试

除上述错误码外，其它错误均不能重试。请根据 `message` 修正请求参数或业务状态后再发起新的请求。

##### 重点错误场景处理

| 错误码 | 场景 | 处理建议 |
| --- | --- | --- |
| 40011028、40054004、40034101、40011036 | 资源不存在、无好友关系、机器人非群成员、Query 参数 `user_id` 无效 | 说明本地缓存的关系链已失效。请清除本地的关系链数据（用户/群/成员 `openid` 映射、好友关系、群成员关系），并停止继续向该对象发送消息；待关系重新建立后再恢复发送。此类错误不能通过重试解决 |
| 40034145、40034146 | 主动消息达到单用户/单群每日 1000 条上限 | 检查回复场景是否正常：确认 `msg_id` / `event_id` 是否来自被动回复事件、`msg_seq` 是否复用，排查是否因异常重试导致重复发送。不要通过重试绕过上限，应降低发送频率或改为被动回复 |
| 40054013 | 用户拒收 | 用户已关闭主动消息推送，请停止发送；不要重试，可引导用户重新开启推送 |
| 40034105 | 群聊主动消息开关未开 | 需群主或管理员在群机器人资料卡中打开「机器人主动在群聊内发言」开关，或改用被动回复；开关未打开前不要重试 |

##### 重试时的幂等要求

重试发送消息类接口时，请复用同一个 `msg_id` 与 `msg_seq`。平台按 `msg_id + msg_seq` 去重，相同组合的重复请求不会发出第二条消息；若改用新值，则会真正发出多条消息。

相关文档

WebSocket 连接的断线重连规则与 HTTP 接口不同，详见 [WebSocket 错误码](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/event-emit/websocket.html#websocket-错误码)。

#### OpenAPI 错误码

错误码分为两部分：

* HTTP 状态码
* HTTP Body 返回的 JSON 中的 `err_code`

##### HTTP 状态码

| 值 | 含义 |
| --- | --- |
| 200 | 成功 |
| 204 | 成功，但是无包体，一般用于删除操作 |
| 201, 202 | 异步操作成功，虽然说成功，但是会返回一个 error body，需要特殊处理 |
| 401 | 认证失败 |
| 404 | 未找到 API |
| 405 | HTTP Method 不允许 |
| 429 | 频率限制 |
| 500 | 处理失败 |
| 504 | 处理失败 |

##### 公共错误码

> 以下为所有接口通用的公共错误码。各接口特有的错误码请查阅具体接口文档中的「错误码」章节。

| 值 | 含义 |
| --- | --- |
| 10001 | UnknownAccount 账号异常 |
| 10003 | UnknownChannel 子频道异常 |
| 10004 | UnknownGuild 频道异常 |
| 11281 | ErrorCheckAdminFailed 检查是否是管理员失败，系统错误，一般重试一次会好，最多只能重试一次 |
| 11282 | ErrorCheckAdminNotPass 检查是否是管理员未通过，该接口需要管理员权限，但是用户在添加机器人的时候并未授予该权限，属于逻辑错误，可以提示用户进行授权 |
| 11251 | ErrorWrongAppid 参数中的 appid 错误，开发者填的 token 错误，appid 无法识别 |
| 11252 | ErrorCheckAppPrivilegeFailed 检查应用权限失败，系统错误，一般重试一次会好，最多只能重试一次 |
| 11253 | ErrorCheckAppPrivilegeNotPass 应用无接口访问权限 |
| 11254 | ErrorInterfaceForbidden 应用接口被封禁，该机器人虽然获得了该接口权限，但是被封禁了 |
| 11261 | ErrorWrongAppid 参数中缺少 appid，同 11251 |
| 11262 | ErrorCheckRobot 当前接口不支持使用机器人 Bot Token 调用 |
| 11263 | ErrorCheckGuildAuth 检查频道权限失败，系统错误，一般重试一次会好，最多只能重试一次 |
| 11264 | ErrorGuildAuthNotPass 检查小站权限未通过，管理员添加机器人的时候未授予该接口权限，属于逻辑错误，可提示用户进行授权，如果已经给予授权，请检查传递的 guild id 是否正确 |
| 11265 | ErrorRobotHasBaned 机器人已经被封禁 |
| 11241 | ErrorWrongToken 参数中缺少 token |
| 11242 | ErrorCheckTokenFailed 校验 token 失败，系统错误，一般重试一次会好，最多只能重试一次 |
| 11243 | ErrorCheckTokenNotPass 校验 token 未通过，用户填充的 token 错误，需要开发者进行检查 |
| 11273 | ErrorCheckUserAuth 检查用户权限失败，当前接口不支持使用 Bearer Token 调用 |
| 11274 | ErrorUserAuthNotPass 检查用户权限未通过，用户 OAuth 授权时未给与该接口权限，可提示用户重新进行授权 |
| 11275 | ErrorWrongAppid 无 appid，同 11251 |
| 11301 | ErrorGetHTTPHeader HTTP Header 无效 |
| 11302 | ErrorGetHeaderUIN HTTP Header 无效 |
| 11303 | ErrorGetNick 获取昵称失败 |
| 11304 | ErrorGetAvatar 获取头像失败 |
| 11305 | ErrorGetGuildID 获取频道 ID 失败 |
| 11306 | ErrorGetGuildInfo 获取频道信息失败 |
| 12001 | ReplaceIDFailed 替换 id 失败 |
| 12002 | RequestInvalid 请求体错误 |
| 12003 | ResponseInvalid 回包错误 |
| 20028 | ChannelHitWriteRateLimit 子频道消息触发限频 |
| 50006 | CannotSendEmptyMessage 消息为空 |
| 50035 | InvalidFormBody form-data 内容异常 |
| 50037 | 带有 markdown 消息只支持 markdown 或者 keyboard 组合 |
| 50038 | 非同频道同子频道 |
| 50039 | 获取消息失败 |
| 50040 | 消息模版类型错误 |
| 50041 | markdown 有空值 |
| 50042 | markdown 列表长达最大值 |
| 50043 | guild_id 转换失败 |
| 50045 | 不能回复机器人自己产生的消息 |
| 50046 | 非 at 机器人消息 |
| 50047 | 非机器人产生的消息 或者 at 机器人消息 |
| 50048 | message id 不能为空 |
| 50049 | 只能修改含有 keyboard 元素的消息 |
| 50050 | 修改消息时，keyboard 元素不能为空 |
| 50051 | 只能修改机器人自己发送的消息 |
| 50053 | 修改消息错误 |
| 50054 | markdown 模版参数错误 |
| 50055 | 无效的 markdown content |
| 50056 | 不允许发送 markdown content |
| 50057 | markdown 参数只支持原生语法或者模版二选一 |
| 301000~301099 | 子频道权限错误 |
| 301000 | 参数错误 |
| 301001 | 查询频道信息错误 |
| 301002 | 查询子频道权限错误 |
| 301003 | 修改子频道权限错误 |
| 301004 | 私密子频道关联的人数到达上限 |
| 301005 | 调用 Rpc 服务失败 |
| 301006 | 非群成员没有查询权限 |
| 301007 | 参数超过数量限制 |
| 302000 | 参数错误 |
| 302001 | 查询频道信息错误 |
| 302002 | 查询日程列表失败 |
| 302003 | 查询日程失败 |
| 302004 | 修改日程失败 |
| 302005 | 删除日程失败 |
| 302006 | 创建日程失败 |
| 302007 | 获取创建者信息失败 |
| 302008 | 子频道 ID 不能为空 |
| 302009 | 频道系统错误，请联系客服 |
| 302010 | 暂无修改日程权限 |
| 302011 | 日程活动已被删除 |
| 302012 | 每天只能创建 10 个日程，明天再来吧！ |
| 302013 | 创建日程触发安全打击 |
| 302014 | 日程持续时间超过 7 天，请重新选择 |
| 302015 | 开始时间不能早于当前时间 |
| 302016 | 结束时间不能早于开始时间 |
| 302017 | Schedule 对象为空 |
| 302018 | 参数类型转换失败 |
| 302019 | 调用下游失败，请联系客服 |
| 302020 | 日程内容违规、账号违规 |
| 302021 | 频道内当日新增活动达上限 |
| 302022 | 不能绑定非当前频道的子频道 |
| 302023 | 开始时跳转不可绑定日程子频道 |
| 302024 | 绑定的子频道不存在 |
| 304003 | URL_NOT_ALLOWED url 未报备 |
| 304004 | ARK_NOT_ALLOWED 没有发 ark 消息权限 |
| 304005 | EMBED_LIMIT embed 长度超限 |
| 304006 | SERVER_CONFIG 后台配置错误 |
| 304007 | GET_GUILD 查询频道异常 |
| 304008 | GET_BOT 查询机器人异常 |
| 304009 | GET_CHENNAL 查询子频道异常 |
| 304010 | CHANGE_IMAGE_URL 图片转存错误 |
| 304011 | NO_TEMPLATE 模板不存在 |
| 304012 | GET_TEMPLATE 取模板错误 |
| 304014 | TEMPLATE_PRIVILEGE 没有模板权限 |
| 304016 | SEND_ERROR 发消息错误 |
| 304017 | UPLOAD_IMAGE 图片上传错误 |
| 304018 | SESSION_NOT_EXIST 机器人没连上 gateway |
| 304019 | AT_EVERYONE_TIMES @全体成员 次数超限 |
| 304020 | FILE_SIZE 文件大小超限 |
| 304021 | GET_FILE 下载文件错误 |
| 304022 | PUSH_TIME 推送消息时间限制 |
| 304023 | PUSH_MSG_ASYNC_OK 推送消息异步调用成功，等待人工审核 |
| 304024 | REPLY_MSG_ASYNC_OK 回复消息异步调用成功，等待人工审核 |
| 304025 | BEAT 消息被打击 |
| 304026 | MSG_ID 回复的消息 id 错误 |
| 304027 | MSG_EXPIRE 回复的消息过期 |
| 304028 | MSG_PROTECT 非 At 当前用户的消息不允许回复 |
| 304029 | CORPUS_ERROR 调语料服务错误 |
| 304030 | CORPUS_NOT_MATCH 语料不匹配 |
| 304031 | 私信已关闭 |
| 304032 | 私信不存在 |
| 304033 | 拉私信错误 |
| 304034 | 不是私信成员 |
| 304035 | 推送消息超过子频道数量限制 |
| 304036 | 没有 markdown 模板的权限 |
| 304037 | 没有发消息按钮组件的权限 |
| 304038 | 消息按钮组件不存在 |
| 304039 | 消息按钮组件解析错误 |
| 304040 | 消息按钮组件消息内容错误 |
| 304044 | 取消息设置错误 |
| 304045 | 子频道主动消息数限频 |
| 304046 | 不允许在此子频道发主动消息 |
| 304047 | 主动消息推送超过限制的子频道数 |
| 304048 | 不允许在此频道发主动消息 |
| 304049 | 私信主动消息数限频 |
| 304050 | 私信主动消息总量限频 |
| 304051 | 消息设置引导请求构造错误 |
| 304052 | 发消息设置引导超频 |
| 306001 | param invalid 撤回消息参数错误 |
| 306002 | msgid error 消息 id 错误 |
| 306003 | fail to get message 获取消息错误(可重试) |
| 306004 | no permission to delete message 没有撤回此消息的权限 |
| 306005 | retract message error 消息撤回失败(可重试) |
| 306006 | fail to get channel 获取子频道失败(可重试) |
| 501000~501999 | 公告错误 |
| 501001 | 参数校验失败 |
| 501002 | 创建子频道公告失败(可重试) |
| 501003 | 删除子频道公告失败(可重试) |
| 501004 | 获取频道信息失败(可重试) |
| 501005 | MessageID 错误 |
| 501006 | 创建频道全局公告失败(可重试) |
| 501007 | 删除频道全局公告失败(可重试) |
| 501008 | MessageID 不存在 |
| 501009 | MessageID 解析失败 |
| 501010 | 此条消息非子频道内消息 |
| 501011 | 创建精华消息失败(可重试) |
| 501012 | 删除精华消息失败(可重试) |
| 501013 | 精华消息超过最大数量 |
| 501014 | 安全打击 |
| 501015 | 此消息不允许设置 |
| 501016 | 频道公告子频道推荐超过最大数量 |
| 501017 | 非频道主或管理员 |
| 501018 | 推荐子频道 ID 无效 |
| 501019 | 公告类型错误 |
| 501020 | 创建推荐子频道类型频道公告失败 |
| 502000~502099 | 禁言相关错误 |
| 502001 | 频道 id 无效 |
| 502002 | 频道 id 为空 |
| 502003 | 用户 id 无效 |
| 502004 | 用户 id 为空 |
| 502005 | timestamp 不合法 |
| 502006 | timestamp 无效 |
| 502007 | 参数转换错误 |
| 502008 | rpc 调用失败 |
| 502009 | 安全打击 |
| 502010 | 请求头错误 |
| 503001 | 频道 id 无效 |
| 503002 | 频道 id 为空 |
| 503003 | 获取子频道信息失败 |
| 503004 | 超出发布帖子的频次限制 |
| 503005 | 帖子标题为空 |
| 503006 | 帖子内容为空 |
| 503007 | 帖子ID为空 |
| 503008 | 获取X-Uin失败 |
| 503009 | 帖子ID无效或不合法 |
| 503010 | 通过Uin获取TinyID失败 |
| 503011 | 帖子ID里面的时间戳无效或不合法 |
| 503012 | 帖子不存在或已删除 |
| 503013 | 服务器内部错误 |
| 503014 | 帖子JSON内容解析失败 |
| 503015 | 帖子内容转换失败 |
| 503016 | 链接数量超过限制 |
| 503017 | 字数超过限制 |
| 503018 | 图片数量超过限制 |
| 503019 | 视频数量超过限制 |
| 503020 | 标题长度超过限制 |
| 504000~504999 | 消息频率相关错误 |
| 504001 | 请求参数无效错误 |
| 504002 | 获取 HTTP 头失败 |
| 504003 | 获取 BOT UIN 错误 |
| 504004 | 获取消息频率设置信息错误 |
| 610000-619999 | 频道权限错误 |
| 610001 | 获取频道 ID 失败 |
| 610002 | 获取 HTTP 头失败 |
| 610003 | 获取机器人号码失败 |
| 610004 | 获取机器人角色失败 |
| 610005 | 获取机器人角色内部错误 |
| 610006 | 拉取机器人权限列表失败 |
| 610007 | 机器人不在频道内 |
| 610008 | 无效参数 |
| 610009 | 获取 API 接口详情失败 |
| 610010 | API 接口已授权 |
| 610011 | 获取机器人信息失败 |
| 610012 | 限频失败 |
| 610013 | 已限频 |
| 610014 | api 授权链接发送失败 |
| 620001-629999 | 表情表态错误 |
| 620001 | 表情表态无效参数 |
| 620002 | 已经达到表情反应的类型数量上限 |
| 620003 | 已经设置过该表情表态 |
| 620004 | 没有设置过该表情表态 |
| 620005 | 没有权限设置表情表态 |
| 620006 | 操作限频 |
| 620007 | 表情表态操作失败，请重试 |
| 630001-639999 | 互动回调数据更新 |
| 630001 | 互动回调数据更新无效参数 |
| 630002 | 互动回调数据更新获取AppID失败 |
| 630003 | 互动回调数据AppID不匹配 |
| 630004 | 互动回调数据更新内部存储错误 |
| 630005 | 互动回调数据更新内部存储读取错误 |
| 630006 | 互动回调数据更新读取请求AppID失败 |
| 630007 | 互动回调数据太大 |
| 1000000~2999999 | 发消息错误 |
| 1100100 | 安全打击：消息被限频 |
| 1100101 | 安全打击：内容涉及敏感，请返回修改 |
| 1100102 | 安全打击：抱歉，暂未获得新功能体验资格 |
| 1100103 | 安全打击 |
| 1100104 | 安全打击：该群已失效或当前群已不存在 |
| 1100300 | 系统内部错误 |
| 1100301 | 调用方不是群成员 |
| 1100302 | 获取指定频道名称失败 |
| 1100303 | 主页频道非管理员不允许发消息 |
| 1100304 | @次数鉴权失败 |
| 1100305 | TinyId 转换 Uin 失败 |
| 1100306 | 非私有频道成员 |
| 1100307 | 非白名单应用子频道 |
| 1100308 | 触发频道内限频 |
| 1100499 | 其他错误 |
| 3000000~3999999 | 编辑消息错误 |
| 3300006 | 安全打击 |

#### 最新业务错误码

以下为当前有效的 OpenAPI `err_code` 与 `message`。是否需要重试见上文「错误处理与重试策略」。

| err_code | message |
| --- | --- |
| 40011000 | 请求参数错误 |
| 40011001 | 请求方法非法 |
| 40011002 | 不支持的调用 |
| 40011003 | 请求过快 |
| 40011004 | 请求异常 |
| 40011005 | 请求头Authorization参数格式错误 |
| 40011006 | 请求被主动取消 |
| 40011007 | 请求协议解析失败，请检查请求字段填写。参考文档：https://bot.q.qq.com/wiki/develop/api-v2/ |
| 40011008 | 激励广告能力暂未开放 |
| 40011020 | 请求参数Appid错误 |
| 40011021 | 请求参数无效 |
| 40011022 | 请求参数不支持 |
| 40011023 | 链路超时，建议链路超时大于5秒 |
| 40011024 | 请求数据过大，读取超时 |
| 40011025 | 请求读取异常 |
| 40011026 | 鉴权失败，机器人非群成员 |
| 40011027 | AccessToken无效或过期 |
| 40011028 | 请求的资源不存在(用户/群已注销) |
| 40011029 | 固定Token已禁用，请使用AccessToken鉴权，参考文档：https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/api-use.html |
| 40011030 | 机器人不是群管理员 |
| 40011031 | 机器人状态异常 |
| 40011032 | 请求参数无效 |
| 40011033 | 用户处于未成年人模式，暂不支持该操作 |
| 40011034 | 链路校验失败 |
| 40011035 | Authorization登录态类型必须为QQBot |
| 40011036 | 请求Query参数无效 |
| 40011037 | 服务商凭证校验失败，请检查 Partner Token 与 X-Partner-Client-ID 是否正确 |
| 40011038 | 无权操作该机器人，请确认机器人属于当前开发者账号 |
| 40011039 | 无权限执行该操作，需要平台超管权限 |
| 40011040 | 请求参数错误，请检查后重试 |
| 40012001 | 鉴权失败 |
| 40012002 | Token错误 |
| 40012004 | 沙箱环境不能访问此资源 |
| 40012005 | 无管理员权限 |
| 40012006 | 用户未授权机器人调用该接口 |
| 40012007 | 互动应用鉴权失败 |
| 40012008 | 机器人被封禁或者已下线 |
| 40012009 | 频道未授权机器人调用该接口，请在频道内开启对应接口权限 |
| 40012010 | 应用无接口访问权限 |
| 40012011 | 互动应用接口权限被封禁 |
| 40022001 | 频道不存在 |
| 40023001 | 接口调用超过频率限制 |
| 40023002 | 接口访问源IP不在白名单 |
| 40023003 | 请求来源网络不允许访问该接口 |
| 40031001 | 请求繁忙，请稍后重试 |
| 40031002 | 该用户已观看过此广告 |
| 40032001 | 广告请求参数有误 |
| 40034001 | 富媒体文件下载失败 |
| 40034002 | 富媒体文件格式不支持 |
| 40034003 | 富媒体文件上传超时 |
| 40034004 | 富媒体信息转存失败，请重试 |
| 40034005 | 回复消息msg_id已过期 |
| 40034006 | 消息内容违规 |
| 40034007 | markdown 参数个数超限 |
| 40034008 | markdown 参数有空值 |
| 40034009 | markdown 参数有换行符 |
| 40034010 | 模版参数中不能含有 markdown 语法 |
| 40034011 | 无效 markdown content |
| 40034012 | 不允许发送原生 markdown |
| 40034013 | markdown 只能原生语法或者模版二选一 |
| 40034014 | 消息被查重，请修改msgseq取值 |
| 40034015 | 请求参数strem.id无效 |
| 40034016 | 流式消息msgtype不同 |
| 40034017 | 流式消息md分片需要\n结束 |
| 40034018 | 流式消息已经结束，不能继续发送 |
| 40034019 | 流式引导已经结束，不能继续发送 |
| 40034020 | 同一流式消息发送超过时间限制 |
| 40034021 | 其它流式消息发送中 |
| 40034022 | 已经开启新流式消息 |
| 40034023 | 消息发送失败, 富媒体转存失败 |
| 40034024 | 请求参数msg_id无效或越权 |
| 40034025 | 请求参数event_id无效 |
| 40034026 | 请求参数event_id已过期 |
| 40034027 | 请求参数event_id对应事件不能回复消息 |
| 40034028 | 请求参数不允许包含url |
| 40034029 | 请求错误，内联键盘行/列超限 |
| 40034030 | 消息content字段不能为空 |
| 40034031 | 消息发送失败，回复的msg_id被限制回复. |
| 40034032 | 请求参数file_info无效 |
| 40034033 | 请求参数msg_type无效 |
| 40034034 | 用户今日广告次数已达上限 |
| 40034035 | 消息发送失败，单聊主动消息需要用户在机器人资料卡中打开"允许主动发消息"开关 |
| 40034036 | 消息发送失败，回复的msgid已经过期,不能回复 |
| 40034100 | 消息发送失败，主动消息发送超过频控限制 |
| 40034101 | 消息发送失败，机器人非群成员 |
| 40034102 | 消息发送失败，用户已经关闭主动消息推送 |
| 40034103 | 消息发送失败, 不允许发送url |
| 40034105 | 消息发送失败，群聊主动消息需要群主在群机器人资料卡中打开"机器人主动在群聊内发言"开关 |
| 40034106 | 请求参数有错误 |
| 40034107 | 请求参数有错误 |
| 40034108 | 请求参数有错误 |
| 40034109 | 请求参数有错误 |
| 40034110 | 请求参数有错误 |
| 40034111 | 主动消息不能在00:00:00 - 05:59:59 推送 |
| 40034112 | 频道不存在 |
| 40034113 | 消息发送失败，@次数超限 |
| 40034114 | 消息发送失败，无权在当前子频道发送消息 |
| 40034115 | 消息发送失败，频道禁言中 |
| 40034116 | 消息发送失败，消息过长 |
| 40034117 | 消息发送失败 |
| 40034119 | 消息发送失败, 请求参数错误 |
| 40034120 | 消息提交安全审核成功 |
| 40034122 | 消息发送失败，召回消息已达区间上限 |
| 40034123 | 消息发送失败，不支持召回消息 |
| 40034124 | markdown消息参数错误 |
| 40034125 | 请求参数keyboard.id不存在 |
| 40034126 | 消息发送失败，无ark模板权限 |
| 40034127 | 消息发送失败，无markdown模板权限 |
| 40034128 | 回复消息失败，被动回复时间或者次数超过限制 |
| 40034130 | 子频道主动消息数限频 |
| 40034131 | 私信主动消息数限频 |
| 40034132 | 不允许在此子频道发主动消息 |
| 40034133 | 消息发送超过频率限制 |
| 40034134 | 不允许在此频道发主动消息 |
| 40034135 | 消息内容不能为空 |
| 40034136 | 发送失败，重复消息 |
| 40034137 | 消息发送失败，私信不存在 |
| 40034138 | 消息发送失败，引用消息越权 |
| 40034139 | 消息发送失败，推送消息数量达到频道上限 |
| 40034140 | 订阅消息发送次数超过限制 |
| 40034141 | 图片转存失败，请重试 |
| 40034142 | 消息发送失败，@全体成员次数超限 |
| 40034143 | 消息发送失败，@全体成员需要管理员权限 |
| 40034144 | 消息发送失败，开发者未授权@全体成员 |
| 40034145 | 消息发送失败，主动消息达到单用户每日发送上限条 |
| 40034146 | 消息发送失败，主动消息达到单群每日发送上限条 |
| 40054002 | 消息发送失败, 机器人被禁言 |
| 40054003 | 消息发送失败, 机器人不是群成员 |
| 40054004 | 消息发送失败, 无好友关系 |
| 40054005 | 消息被去重，请检查请求msgseq |
| 40054006 | 消息发送失败, 验证好友关系失败,请重试 |
| 40054007 | 消息发送失败, 长度超长 |
| 40054008 | 消息发送失败, 群禁言 |
| 40054009 | 消息发送失败, 无@all权限 |
| 40054010 | 消息发送失败, 不允许发送url |
| 40054011 | 消息发送失败, arkjson不合法 |
| 40054012 | 消息发送失败 |
| 40054013 | 消息发送失败, 用户拒收 |
| 40054014 | 流式消息分片过长，请拆分发送 |
| 40054015 | 流式消息分片数超限 |
| 40054016 | 消息发送失败，机器人已经下线 |
| 40054017 | 消息发送失败，消息内容被拦截 |
| 40054018 | 消息发送失败，消息过长或异常 |
| 40061001 | 请求参数无效 |
| 40061002 | 请求参数msgid无效 |
| 40062003 | 无操作权限 |
| 40064004 | 已经超出消息撤回时限 |
| 40064005 | 操作过于频繁 |
| 40064007 | 操作失败, 机器人已经关闭撤回权限 |
| 40064008 | 操作失败，群主未授权机器人撤回他人消息 |
| 40064009 | 操作失败，消息已被其他成员撤回 |
| 40064010 | 操作失败，消息已被本机器人撤回 |
| 40064011 | 消息已经被其他人撤回 |
| 40071001 | GroupOpenID无效 |
| 40071002 | UinOpenID无效 |
| 40073001 | 主动消息超过频率限制 |
| 40073003 | 消息发送成功，设置群待办失败 |
| 40073004 | 主动消息失败, 无权限 |
| 40083001 | 图片转存失败, 原始图片下载失败 |
| 40083002 | 图片转存失败, 原始图片上传失败 |
| 40093003 | 群文件超过上限 |
| 40093004 | 上传内容违规 |
| 40093005 | 仅允许群主和管理员上传文件 |
| 40093006 | 请求参数错误 |
| 40093007 | 富媒体文件下载失败 |
| 40093008 | 音频转换失败 |
| 40093009 | 音频文件为空 |
| 40093010 | 上传URL错误 |
| 40093011 | 上传文件大小超过限制 |
| 40093013 | 上传音频时长超过限制 |
| 40093014 | 音频转换超时，请压缩后发送 |
| 40103001 | 查询的成员不在群中 |
| 40103002 | 请求错误，无效的member_id |
| 40103003 | 群不可用 |
| 40103004 | 目标成员为机器人/群主/管理员，不允许被禁言或解除禁言 |
| 40103005 | 申请已经被处理 |
| 40103006 | 操作失败，无权限 |
| 40103007 | 无效或已过期的审批令牌 |
| 40103008 | 审批失败，当前群成员已达上限 |
| 40103009 | 请求参数无效 |
| 40103010 | 黑名单操作参数无效 |
| 40103011 | 操作失败, 机器人已经关闭操作权限 |
| 40103012 | 操作失败, 群主已经关闭操作权限 |
| 40104001 | 成员不在群中 |
| 40104002 | 机器人或操作者自身不可被移除 |
| 40104003 | 审批策略不存在 |
| 40104004 | member_openid 参数无效 |
| 40111001 | 流式消息已下发内容前缀不可修改 |
| 40111002 | 分片索引错误：同一 stream_msg_id 下 index 必须递增 |
| 40111003 | 请求错误，参数不能为空 |
| 40113001 | 请求参数stream_msg_id不存在 |
| 40113002 | 请求参数index需要递增 |
| 40113003 | 已经提交的消息内容不可修改 |
| 40113004 | 消息分片发送过快 |
| 40121001 | 呀来晚了，数据已被删除 |
| 40121002 | 帖子审核中，请稍后查看 |
| 40121003 | 无访问权限 |
| 40121004 | 帖子已经不存在 |
| 40121005 | 请求参数thread_id无效 |
| 40131001 | 请求参数错误 |
| 40131002 | 请求参数错误 |
| 40131003 | 请求参数错误：身份组不存在 |
| 40133001 | 无权限操作该身份组成员 |
| 40134001 | 操作被安全策略拦截 |
| 40134002 | 被操作用户不在频道内 |
| 40134003 | 身份组成员数已达上限 |
| 40134004 | 管理员身份组成员数已达上限 |
| 40134005 | 子频道管理员人数已达上限 |
| 40151001 | 请求参数无效 |
| 40151002 | 接收方 ID 无效 |
| 40153001 | 操作者不是来源频道成员 |
| 40153002 | 账号已被取消频道资格，无法创建私信 |
| 40153003 | 无创建私信权限 |
| 40154001 | 接收者不是来源频道成员 |
| 40154002 | 接收者已关闭私信功能 |
| 40154003 | 创建私信失败，用户拒收 |
| 40154004 | 当前频道不允许创建私信 |
| 40154005 | 安全检查不通过 |
| 40154006 | 私信创建次数超过限制，请稍后重试 |
| 40154007 | 不是私信会话成员 |
| 40154008 | 接收者与发起者不在同一频道 |
| 40161001 | 请求参数无效 |
| 40161002 | 请求参数 user_ids 数量超过限制（最多 50 个） |
| 40161003 | 请求参数校验失败 |
| 40163001 | 鉴权失败，非群成员无查询权限 |
| 40163002 | 鉴权失败，获取机器人身份失败 |
| 40164001 | 私密子频道关联人数已达上限 |
| 40181001 | 查询失败，user_openid已经无效 |
| 40184001 | 无好友关系 |
| 50011001 | 系统超时 |
| 50011003 | 系统异常 |
| 50011004 | 沙箱环境检查异常 |
| 50012001 | 检查管理权限异常 |
| 50012002 | 互动应用鉴权异常 |
| 50015001 | 系统繁忙，请稍后重试 |
| 50015002 | 系统繁忙，请稍后重试 |
| 50015003 | 系统繁忙，请稍后重试 |
| 50015004 | 系统繁忙，请稍后重试 |
| 50015005 | 系统繁忙，请稍后重试 |
| 50015006 | 系统繁忙，请稍后重试 |
| 50015007 | 系统繁忙，请稍后重试 |
| 50015008 | 系统繁忙，请稍后重试 |
| 50015009 | 系统繁忙，请稍后重试 |
| 50015010 | 系统繁忙，请稍后重试 |
| 50015011 | 系统繁忙，请稍后重试 |
| 50015012 | 系统繁忙，请稍后重试 |
| 50015013 | 系统繁忙，请稍后重试 |
| 50015014 | 系统繁忙，请稍后重试 |
| 50015015 | 系统繁忙，请稍后重试 |
| 50015016 | 系统繁忙，请稍后重试 |
| 50015017 | 系统繁忙，请稍后重试 |
| 50015018 | 系统繁忙，请稍后重试 |
| 50015019 | 系统繁忙，请稍后重试 |
| 50015020 | 系统繁忙，请稍后重试 |
| 50015021 | 系统繁忙，请稍后重试 |
| 50015022 | 系统繁忙，请稍后重试 |
| 50015023 | 系统繁忙，请稍后重试 |
| 50015024 | 系统繁忙，请稍后重试 |
| 50015025 | 系统繁忙，请稍后重试 |
| 50015026 | 系统繁忙，请稍后重试 |
| 50035001 | 消息发送异常，请稍后重试 |
| 50035002 | 查询频道信息失败，请稍后重试 |
| 50035003 | 消息发送异常，请稍后重试 |
| 50035004 | 图片处理异常，请稍后重试 |
| 50035005 | 消息发送异常，请稍后重试 |
| 50035006 | 消息发送异常，请稍后重试 |
| 50055001 | 消息发送异常，请稍后重试 |
| 50055002 | 消息发送异常，请稍后重试 |
| 50055003 | 消息发送异常，请稍后重试 |
| 50055006 | ARK消息发送异常，请稍后重试 |
| 50055007 | 流式消息分片发送失败，请重试 |
| 50065001 | 消息撤回失败,请稍后重试 |
| 50095001 | 文件上传失败，请重试 |
| 50105001 | 查询失败 |
| 50105002 | 处理失败，请稍后重试 |
| 50135001 | 系统繁忙，请稍后重试 |
| 50155001 | 系统繁忙，请稍后重试 |
| 50155002 | 系统繁忙，请稍后重试 |
| 50165001 | 系统繁忙，请稍后重试 |
| 50165002 | 系统繁忙，请稍后重试 |
| 50165003 | 系统繁忙，请稍后重试 |
| 50165004 | 系统繁忙，请稍后重试 |

<a id="page-78"></a>

### 启动接入（dev-prepare/getting-started.html）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/getting-started.html

#### 账号注册

QQ 机器人：一个机器人可以被添加到 `群聊/频道` 内互动对话，QQ 用户也可以直接跟机器人 `单独对话`。

注册地址：[QQ 开放平台官网 (opens new window)](https://q.qq.com/#/)

#### 接入票据

注册创建机器人后：获得的开发机器人接入票据 `AppID` `AppSecret`

| 名称 | 描述 | 备注 |
| --- | --- | --- |
| AppID | 机器人 ID | 必须使用 |
| AppSecret | 机器人密钥 | 用于请求签名的密钥 |

Token 的鉴权方式已废弃，请使用更安全的 `Access Token` 鉴权方式。

开发过程中如遇任何问题，可联系 QQ 机器人反馈助手反馈。

![QQ 机器人反馈助手](data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAGQAAABkCAYAAABw4pVUAAAO+0lEQVR4Xu1dCahVRRjWLDdScyNBE3GB1DSVIhQjqAxXRKJUUJSQxEJDlExIDKVVrIiM3LHEBYXAxHADxS0RccsFtzS1MlNzywrhxjf1HX7/8995c869973b63zwwZsz/6zfPWdm/plzXo1chrJCDX0hQ9UiE6TMkAlSZsgEKTNkgpQZMkHKDF5Bzp8/n1u9enVqbt++PcpLxx08eFCUVDF0+n379rnrd+7cicWRmzdvzpteklizZo0LHz9+3IWvXbsWs0GbdPokRJ/64BUEGdSoUSM1+/XrF+Wl4yZPnixKqhg6/SuvvOKu//7777E48rHHHsubXpJo2rSpC8+aNcuFDx8+HLNBm3T6JESf+pAJUuM/KkgSvPjiiy6NFCQNtmzZEmvQnj17XNycOXNcuF69eiqVDZ3P6NGjtUkiQdDGJGA+mSD/QudTbQTp3bt3rk2bNiYJSxDacMAkrly5EsuHbNGiRawjKcj169dz33//fe7YsWOR/e3bt13cm2++6cKDBg2KyoEt+MQTT7h87r///lh599xzj4tr3LixCz/11FNROsISROdDoq+IkgmCgnQnaRtLENrgVyfx66+/xvLxkYIQcgzB3wDGF4TlGEKgk3We+dipUyed3BREpyPRV9qm7AR59dVXc2+99VZuw4YN7roUZPr06RUSaTV13OOPP+7ySytInz59XH6ffvqpTl79BCE5y5KChACdLPORYwj+lnFpBeEYYqHaCvLyyy/nfvjhh9yBAwdi6S9fvuziLl68GF0jBgwYkHvooYfccx5p6tat62zB9u3buzgStgRtMK4grkmTJlG5Mg34/vvvO9uffvpJlPwPqq0gFgnMgBDGrzkfOMuS5BhigTaYuQGLFy+OlUvg7sX1/8UY4iORCZIHliAhsAQh0EjEWSt1loXOAuQ6JAQcQyAWgBmZ7iRLEM3/1DokBJkgcTCfogmCCoQSAyPSSEEYt2DBgtzKlStzM2fOdOGXXnopsmFZPkHeeOONKB/gzz//jPJetmyZy5s2Y8eOdWGQ+ViC0KZBgwYuHCII2qjb7SPzKZogaWiNIVwYotEIw12hbXyCcNprORd9C0PaWIIQSVwnaVmQIPD9owJpOW3atCgvXlu6dGlu3bp1ubffftuFhwwZ4sIgbWbPnu3CmH6yIcSECROczeuvv+5ssIfBdLhbACzoEIYtwXyQJ9KhDKYj8EtGmJ1mCYI26XYmodwjsuAVpBTQY4i1MOQsS1KjFM5FDUuQUqPySvoXmSB+eEsKGUMwuGlwEMMtStBeOxct+ATRrpO0tATRY4gE0+Fxp6HzJku6DsnHTJBKFASb/OhAyZYtW95V6H333eceQ5KYksIWAzivMf0ff/yhi4nhwoULsXKZD9caw4YNi9nAryXr1rlz5yhOd5YUhHl/++23zhaPUeDkyZOx+t+4cSNKRzBO79/IvqEN+tQHryAWfK4TEnN6AL8mXisUugxOeyV83l6dXgrCaxSCkEKGgOsvi6HwWmJ3D7evvIUxXcWA3KtXL1cQFlMI0/8Djhw50qUZM2ZMrEKLFi2K8gStPQfi3LlzkR3zGTFihCsL009c/+ijjyJ7LAhZF/Djjz+O4nitVatWLh+IpfMOEQSPHFl/SUzFUUbPnj1LI4jPdYKNIFyXY4iuhFUhzrJIuTDUKOaeOuHbDwkRBOOiTkfCZQ9gc0vHhcJrKQVBZSUhCDqza9eukT3C+UjgzkK4fv36Ll/sS+i8SSz6dMMoyMKFC10+GNM0bt686dL/9ttv0TXm2bdvX5cOe+o6bwpy69Yt9zfGFNaf6Z955hlnW7t27SiO6X2CMD0Xr/kQLIgmCi0E8lGRhHpP3UJS1wlJQSz3u7bFTFLH+QQhC5plZYKUsSAh0IWHrEPQCUnKIKwxRLvfQ6HrjR+LhraxBNEs+jokEyS/TZUIcubMGXdr0x1eEWhLbty4MRZ39epVF/7mm2/cWmD48OFRZYn58+e7uHfffTe6pnH06FGX35dffhld04LggBvykcTBOmDbtm3RNV1vTKl1OsZ16dIl6mzGaSFKJkgpYY0hBBvp21O3oAUJ3THUkGsqbeOb9moWXZBLly65BrARErh7cH3Xrl06yj2WmE6nRychPG7cOFdBuBfQ8SBtX3vtNRceNWpULP3evXtdWB9JBbQguBuYNzskRJDPPvvMpZF+MwKLP+ap85ZC4PrgwYOj+tN269atoqQ44rUR8I0h1sKQkFuWOr1vYchr6CwADdHp9Y6hhBZEgvmECEJYC0MLsj0g+gbAIzMkvYTXMhOkzASxQOci1yGYe+sK0bloIUQQErd4EmhB5BhC8BEjnYsEV90hsywfKYiVvqAxxEImSMWsUkHgm0HDZePbtm3rHi0W4Z+iPQd4xsnrIKeoEvAkw/a9995zYeyvMP3OnTtdukmTJrlwx44dozoRyBM2n3zySaxuqAvirDO9um4+om903ozD+zA+FCyIhP6lWCx0YYjGwTbkGJCkhhxDSLpOCoXlOglFsCUeAyBv6/79+0fXSBb+3HPPuU4ZOHBgrGJYdMF2x44dLl94ZmEL6vy++uqrWPmtW7d2+VCQv/76K0qPv4GkgjA96gKgbihr+fLlkb2u2/r166M4YsmSJS4OgiA/7N2wDKY7deqUTnYX4jXNA91AH60dQ03fUVJSjiE6zpplEUkF0UjqXCS4Y2jNssiijSEYMMGaNWu6jO+9914XlvvYtMGRTjw+MF7wGm1gjzAaDRtJ2mCvATa40wjdsMoQ5OGHH47VjXz++edj9cf7Kag3BEEY7h2drmiCEHoMkbMsIuTUieU6IbkOkdA2lSFIUpbc/W4hEyQ/q1QQPrJwm/KW1Y8suV1Jm27dulX4yLIEoU2PHj3uKh9bwAT+xjUcnNB5s24kHossj8B2MOKQt+5InZ9Vbz6OrUcWbfFtFh9SC0JahxxCFoa+Qd0ShOC0l0QHEPgb1zCb0ZBpNAm5P67pg7a1BvVQeC3xxR1OCUkcrUGD8UIlCrIE4bRXHvFh+g8//NClnzFjRixvpn/66acjW41Vq1a59DgoB1spyNy5c13coUOHXPjs2bOxvCdOnOhssMDUneUThPl89913zhZeZ503WTJBrD11ftXAci5q27RjCOlznaBTYSMF0cDKWOfpcy76BCF5lFS+BKRZKYLQBfDjjz+6uHnz5rmwfPVYuwvk+xm8dvr0aRemIHheM043DOMFXQ4aliD41UoXxhdffBHLE3cR4qTrhMARH1l/HEXV7eeCVgrCOI5LlSJIsUFBfM5FSQ1LEI4hIbScixo+97sUhPAtDEPhtcwE+Q8KYrnfffQ5FzVDxhBJTCsBDrTycUTQ/S5J+NzvBPfUQ1wnaZC/p3OZIBbKTpChQ4e6RuEUOyAF4Ya+RdpQkBUrVrh8cNZW25L79++PyiXwjRSkwzoGNvC6akFwAAJxGOQJpAEbNWoUE4RxOHCBMPZzeI0kLEFoU6dOHRfHQw7oq6RILEiI68SCFsQaQ0LA2RjuAkCulCmIBdqkJWEJom1JeQwoFN5e9AmCIy6Yy3/++eexw2SkPCjHfPB+CeLw60FYCsJ0J06ccGHs3PEaQUGweMR1TL+ZNwXB0STEff3111E61lG/5RRK1oMH5SxBXnjhBVfGo48+6sLNmjWL0pE4PuVDakHIpAtDTWuWhYoD8lFHWOsVMu0YkoaWICV3LmaC5GeVCCLBDOk6IXxjSMiOoTXLsgQhuWq3Zlmkz7mIPAGUwWsalvudCBlDrFkW4zJB/gXjqp0g+LQeHjPkI488Er2uReALP4jDd0wYp/nBBx84G/mpPcbhZVHEYUqs0+GRg7jx48fH4ridHCIIjg8xnQZfaZMk8FozwvhMLUEbvjKO1/VkH4G0KeiVNgn9KyB9R0nlGKJheXsJ3+l3Pe2VCNkPoSClQMlfi8Z/MMDtC6IDQX58krQEweEG2PIVaovW4Erg3RGkf+edd2LpOG31CfLss8/G0rH+U6dOjcXlw88//xyzwbsrCMOTrAFPMsvRZD4V/VcIryBJZ1kavjHEooY1hpA+QSwSvh+ChuVctMaQEDCfgsYQfOyYn4Yg8JFhhJs3b+4KwC8WFbeIRaNufLt27Vz6Bx980IVr1aoV+/wE37KSgtCGnW4J0r17d2ej72LZoRTkgQceiJXL/W7cGQjL17Jp8+STT7owxjfdXh7U++WXX2JxzKcgQXzgjmFSonKA5TqhjTXLInxjCGFtqxIURLrfacPBG48WnT6ElboO0cgEibNKBUkKXTFSCqIRMoaEOhcJawwh9RRYPmp80PlUyjqkUOhKk5kgd8NbUjE/gskPXWpu2rRJlPgP+IFK/q8PiyGCYF+EdSHw/RJdBxILWdiy0yxB+BFMTMkJXbcOHTrE+qIogshpbxrKjkgC37vfZIgg8hhQCHC3whbjG2AJws71uU58LJogqEAouWINEQSuBH7ImAgRBIfxkAbHVlku3RLYKUQcpt2M04BPTpcLlw9sMd0FLEFwZ8BGfqeLNngfRvcFSZuiCZIErECIIHhu6zJCBCGtg3I+9zvhcy4SliAWaMNZlgXaZILkQbURRLtOJAmfIL7D1oQliIZ1Louw1iGaSc9lhdAnSCjiLRXIBKnGgmCgB3nUxicI/+WRpAY+14rr+FAmgekmysAJfcStXbs2VkdSCsK6kfDaAmkFwbRd50nysHY+VJog2tYnSFro/RDr9DtpuU5Ia9obwpK7TkopCD6liorzAwAWMDWFDc+AVQTsv2CVzDQgwpKsvyXIlClT7kovH31Mj7tQt4XUgsCjrMs/cuRIVK6FKhOEDHWdJIFvlpXWuUjIVbemFqRSDsql/deruvINGzZ0afCZWdwJFnHcVJeP91MQp/1OAA6hIQ7f20Levn+9agmCN8ZggzslX9uQTseRu3fvjsqvNEFCECIIxxC5DvGR8Lnf9RgiofOzBCE5hiQFPRRkJsj/SZA09Ali0QdtazHk5KIFnU9aQQiOIRaLNstKw0yQOAsS5Pz58y6DtJT/AEvHWfRB21rkIQUMzghv3rxZ5WJD52N9YDMJsH7ReZLoUx+8gmSofGSClBkyQcoMmSBlhkyQMkMmSJkhE6TM8DeZrT+grg5FvwAAAABJRU5ErkJggg==)

#### SDK DEMO

快速搭建机器人服务端可参考以下 SDK DEMO。（SDK 仅提供接入参考，详情能力以官方文档能力描述为准）

Go: [botgo (opens new window)](https://github.com/tencent-connect/botgo)

Python: [botpy (opens new window)](https://github.com/tencent-connect/botpy)

NodeJs: [bot-node-sdk (opens new window)](https://github.com/tencent-connect/bot-node-sdk)

<a id="sec-1"></a>

## 二、接口调用框架（鉴权、签名、OpCode、事件推送）

<a id="page-80"></a>

### 接口通信基础框架

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/

接口通信基础框架，BOT 开发者对接 QQ 机器人开放平台提供的接口能力，开发出一款让普通 QQ 用户可用的机器人。

![单聊](https://qq-ai.cdn-go.cn/web/bot-docs/-/v1.46.0/assets/img/interface-base-framework.d01e0c4a.png)

<a id="page-84"></a>

### 接口调用与鉴权

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/api-use.html

说明

`QQ 机器人` 服务端开放的 `openapi` 接口，均使用 `https` 方式进行调用，通过 `AccessToken` 机制实现对 `openapi` 接口调用的鉴权。

#### 获取调用凭证

* **请求**

| 基本 |  |
| --- | --- |
| HTTP URL | https://api.bot.qq.com/app/getAppAccessToken |
| HTTP Method | POST |

* **请求参数**

| 属性 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| appId | string | 是 | 在开放平台管理端上获得。 |
| clientSecret | string | 是 | 在开放平台管理端上获得。 |

* **返回参数**

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| access_token | string | 获取到的凭证。 |
| expires_in | number | 凭证有效时间，单位：秒。目前是7200秒之内的值。 |

* **错误码**

| 错误码 | 错误码取值 |
| --- | --- |
| 0 | ok |

* **调用示例**

```shell
curl --location 'https://api.bot.qq.com/app/getAppAccessToken' \
--header 'Content-Type: application/json' \
--data '{
  "appId": "APPID",
  "clientSecret": "CLIENTSECRET"
}'
```

* **返回示例**

```json
{
  "access_token": "ACCESS_TOKEN",
  "expires_in": "7200"
}
```

* **其他说明**

目前 `access_token` 生命周期默认 `7200` 秒，每次请求不会刷新新的 `access_token`，开发者需要在过期后自行刷新 `access_token`，保证调用链路权限正常。

在上一个 `access_token` 接近过期时间 `60` 秒内，获取 `access_token` 时，会获得一个新的 `access_token`，老的 `access_token` 在这个`60`秒内仍然有效。

#### 鉴权方式

在每次调用 https 的 openapi 开放接口请求的时候，需要在 header 内引入 `access_token` 进行调用权限验证。

**统一地址**

```text
https://api.bot.qq.com
```

**请求头**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 格式值："QQBot ACCESS_TOKEN" |

**示例**

```json
{
  "headers": {
    "Authorization": "QQBot {ACCESS_TOKEN}"
  }
}
```

<a id="page-83"></a>

### 事件订阅与通知

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/event-emit.html

说明

当用户在QQ平台内的一些行为操作或某些接口的有异步返回通知确认机制的场景的时候，QQ 会通过"事件"的方式，通知到开发者服务器，开发者可自行根据具体事件通知来进行下一步响应。譬如用户跟机器人发消息，用户添加机器人好友，机器人被拉入群聊等等事件。

#### 通用数据结构 Payload

`payload` 指的是在 `webhook`或`websocket` 连接上传输的数据，网关的上下行消息采用的都是同一个结构，如下：

```json
{
  "id":"event_id",
  "op": 0,
  "d": {},
  "s": 42,
  "t": "GATEWAY_EVENT_NAME"
}
```

| 字段 | 描述 |
| --- | --- |
| id | 事件id |
| op | 指的是 opcode，参考连接维护 |
| s | 下行消息都会有一个序列号，标识消息的唯一性，客户端需要再发送心跳的时候，携带客户端收到的最新的s |
| t | 代表事件类型。主要用在op为 0 Dispatch 的时候 |
| d | 代表事件内容，不同事件类型的事件内容格式都不同，请注意识别。主要用在op为 0 Dispatch 的时候 |

##### OpCode 含义

所有 `opcode` 列表如下：

| CODE | 名称 | 接入方式 | 客户端行为 | 描述 |
| --- | --- | --- | --- | --- |
| 0 | Dispatch | webhook/websocket | Receive | 服务端进行消息推送 |
| 1 | Heartbeat | websocket | Send/Receive | 客户端或服务端发送心跳 |
| 2 | Identify | websocket | Send | 客户端发送鉴权 |
| 6 | Resume | websocket | Send | 客户端恢复连接 |
| 7 | Reconnect | websocket | Receive | 服务端通知客户端重新连接 |
| 9 | Invalid Session | websocket | Receive | 当 identify 或 resume 的时候，如果参数有错，服务端会返回该消息 |
| 10 | Hello | websocket | Receive | 当客户端与网关建立 ws 连接之后，网关下发的第一条消息 |
| 11 | Heartbeat ACK | websocket | Receive/Reply | 当发送心跳成功之后，就会收到该消息 |
| 12 | HTTP Callback ACK | webhook | Reply | 仅用于 http 回调模式的回包，代表机器人收到了平台推送的数据 |
| 13 | 回调地址验证 | webhook | Receive | 开放平台对机器人服务端进行验证 |

客户端行为含义如下：

`Receive` 客户端接收到服务端 `push` 的消息

`Send` 客户端发送消息

`Reply` 客户端接收到服务端发送的消息之后的回包（HTTP 回调模式）

#### Webhook方式

QQ机器人开放平台支持通过使用HTTP接口接收事件。开发者可通过[管理端 (opens new window)](https://q.qq.com/qqbot/#/developer/webhook-setting)设定回调地址，监听事件等。

目前回调地址允许配置的端口号为： 80、443、8080、8443。

##### 签名校验

机器人服务端需要对回调请求进行签名验证以保证数据没有被篡改过。 [签名算法](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/sign.html)

##### 回调地址及事件监听配置

开发者需要提供一个HTTPS回调地址。并选定监听的事件类型。开放平台会将事件通过回调的方式推送给机器人。

![event_subscription](https://qq-ai.cdn-go.cn/web/bot-docs/-/v1.46.0/assets/img/webhook_new.b24ed4d6.png)

配置回调地址后，开放平台会对回调地址进行验证：

* 请求结构(Payload.d)

| 字段 | 描述 |
| --- | --- |
| plain_token | 需要计算签名的字符串 |
| event_ts | 计算签名使用时间戳 |

* 返回结果

| 字段 | 描述 |
| --- | --- |
| plain_token | 需要计算签名的字符串 |
| signature | 签名 |

计算过程如下(golang)：

```go
func handleValidation(rw http.ResponseWriter, r *http.Request, botSecret string) {
	httpBody, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println("read http body err", err)
		return
	}
	payload := &Payload{}
	if err = json.Unmarshal(httpBody, payload); err != nil {
		log.Println("parse http payload err", err)
		return
	}
	validationPayload := &ValidationRequest{}
	if 	err = json.Unmarshal(payload.Data, validationPayload);err != nil {
		log.Println("parse http payload failed:", err)
		return
	}
	seed := botSecret
	for len(seed) < ed25519.SeedSize {
		seed = strings.Repeat(seed, 2)
	}
	seed = seed[:ed25519.SeedSize]
	reader := strings.NewReader(seed)
	// GenerateKey 方法会返回公钥、私钥，这里只需要私钥进行签名生成不需要返回公钥
	_, privateKey, err := ed25519.GenerateKey(reader)
	if err != nil {
		log.Println("ed25519 generate key failed:", err)
		return
	}
	var msg bytes.Buffer
	msg.WriteString(validationPayload.EventTs)
	msg.WriteString(validationPayload.PlainToken)
	signature := hex.EncodeToString(ed25519.Sign(privateKey, msg.Bytes()))
	if err != nil {
		log.Println("generate signature failed:", err)
		return
	}
	rspBytes, err := json.Marshal(
		&ValidationResponse{
			PlainToken: validationPayload.PlainToken,
			Signature:  signature,
		})
	if err != nil {
		log.Println("handle validation failed:", err)
		return
	}
	rw.Write(rspBytes)
}
```

例如机器人账号

```text
appid: 11111111
secret: DG5g3B4j9X2KOErG
```

回调验证请求：

```text
headers: User-Agent:[QQBot-Callback] X-Bot-Appid:[11111111]
body: {"d":{"plain_token":"Arq0D5A61EgUu4OxUvOp","event_ts":"1725442341"},"op":13},
```

机器人应返回：

```text
body: {"plain_token": "Arq0D5A61EgUu4OxUvOp","signature": "87befc99c42c651b3aac0278e71ada338433ae26fcb24307bdc5ad38c1adc2d01bcfcadc0842edac85e85205028a1132afe09280305f13aa6909ffc2d652c706"}
```

#### WebSocket方式

##### 发起连接到 Gateway

第一步先调用 [获取通用WSS 接入点 | QQ机器人文档](https://bot.q.qq.com/wiki/develop/api-v2/openapi/wss/url_get.html) 或 [获取带分片WSS 接入点 | QQ机器人文档](https://bot.q.qq.com/wiki/develop/api-v2/openapi/wss/shard_url_get.html) 接口获取网关地址。

会得到一个类似下面这样的地址：

```text
wss://api.bot.qq.com/websocket/
```

然后进行 `websocket` 长连接建立，一旦连接成功，就会返回 [OpCode 10 Hello](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/opcode.html) 消息。这个消息主要的内容是心跳周期，单位毫秒(milliseconds)，如下：

```json
{
  "op": 10,
  "d": {
    "heartbeat_interval": 45000
  }
}
```

##### 登录鉴权获得 Session

`websocket` 长连接建立之后，需要进行登录鉴权，登录鉴权成功后会获得一个 session 会话 id，只有登录成功后，QQ后台才会下发事件通知，

发送一个 OpCode 2 Identify 消息， `payload` 如下：

```json
{
  "op": 2,
  "d": {
    "token": "token string",
    "intents": 513,
    "shard": [0, 4],
    "properties": {
      "$os": "linux",
      "$browser": "my_library",
      "$device": "my_library"
    }
  }
}
```

| 字段 | 描述 |
| --- | --- |
| token | 格式为"QQBot {AccessToken}" |
| intents | 是此次连接所需要接收的事件，具体可参考 Intents [事件订阅intents\ |
| shard | 考虑到开发者事件接收时可以实现负载均衡，QQ 提供了分片逻辑，事件通知会落在不同的分片上，该参数是个拥有两个元素的数组。 例如：[0,4]，代表分为四个片，当前链接是第 0 个片，业务稍后应该继续建立 shard 为[1,4],[2,4],[3,4]的链接，才能完整接收事件，更多详细的内容可以参考 Shard [Shard机制\ |
| properties | 目前无实际作用，可以按照自己的实际情况填写，也可以留空 |

鉴权成功之后，QQ 后台会下发一个 Ready Event， `payload` 如下：

```json
{
  "op": 0,
  "s": 1,
  "t": "READY",
  "d": {
    "version": 1,
    "session_id": "082ee18c-0be3-491b-9d8b-fbd95c51673a",
    "user": {
      "id": "6158788878435714165",
      "username": "群pro测试机器人",
      "bot": true
    },
    "shard": [0, 0]
  }
}
```

##### 发送心跳 Ack

鉴权成功之后，就需要按照周期进行心跳发送。d 为客户端收到的最新的消息的 s，如果是首次连接，d 为传 null， `payload` 如下：

```json
{
  "op": 1,
  "d": 251
}
```

心跳发送成功之后会收到 [OpCode 11 Heartbeat ACK](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/opcode.html) 消息， `payload` 如下：

```json
{
  "op": 11
}
```

##### 恢复登录态 Session

有很多原因可能会导致 `websocket` 长连接断开，断开之后短时间内重连会补发中间遗漏的事件，以保障业务逻辑的正确性。断开重连 gateway 后不需要发送重新登录 [Opcode 2 Identify](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/opcode.html)请求。在连接到 `Gateway` 之后，需要发送 [Opcode 6 Resume](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/opcode.html)消息， `payload` 如下：

```json
{
  "op": 6,
  "d": {
    "token": "my_token",
    "session_id": "session_id_i_stored",
    "seq": 1337
  }
}
```

其中 `seq` 指的是在接收事件时候的 `s` 字段，我们推荐开发者在处理过事件之后记录下 `s` 这样可以在 `resume` 的时候传递给 `websocket`， `websocket` 会自动补发这个 seq 之后的事件。

恢复成功之后，就开始补发遗漏事件，所有事件补发完成之后，会下发一个 `Resumed Event`， `payload` 如下：

```json
{
  "op": 0,
  "s": 2002,
  "t": "RESUMED",
  "d": ""
}
```

##### 事件订阅Intents

事件的 `intents` 是一个标记位，每一位都代表不同的事件，如果需要接收某类事件，就将该位置为 `1`。

每个 `intents` 位代表的是一类事件，可以使用使用 `websocket` 传输的数据中的 `t` 字段的值来区分。

事件和位移的关系如下：

```text
GUILDS (1 << 0)
  - GUILD_CREATE           // 当机器人加入新guild时
  - GUILD_UPDATE           // 当guild资料发生变更时
  - GUILD_DELETE           // 当机器人退出guild时
  - CHANNEL_CREATE         // 当channel被创建时
  - CHANNEL_UPDATE         // 当channel被更新时
  - CHANNEL_DELETE         // 当channel被删除时

GUILD_MEMBERS (1 << 1)
  - GUILD_MEMBER_ADD       // 当成员加入时
  - GUILD_MEMBER_UPDATE    // 当成员资料变更时
  - GUILD_MEMBER_REMOVE    // 当成员被移除时

GUILD_MESSAGES (1 << 9)    // 消息事件，仅 *私域* 机器人能够设置此 intents。
  - MESSAGE_CREATE         // 发送消息事件，代表频道内的全部消息，而不只是 at 机器人的消息。内容与 AT_MESSAGE_CREATE 相同
  - MESSAGE_DELETE         // 删除（撤回）消息事件

GUILD_MESSAGE_REACTIONS (1 << 10)
  - MESSAGE_REACTION_ADD    // 为消息添加表情表态
  - MESSAGE_REACTION_REMOVE // 为消息删除表情表态

DIRECT_MESSAGE (1 << 12)
  - DIRECT_MESSAGE_CREATE   // 当收到用户发给机器人的私信消息时
  - DIRECT_MESSAGE_DELETE   // 删除（撤回）消息事件

GROUP_AND_C2C_EVENT (1 << 25)
  - C2C_MESSAGE_CREATE      // 用户单聊发消息给机器人时候
  - FRIEND_ADD              // 用户添加使用机器人
  - FRIEND_DEL              // 用户删除机器人
  - C2C_MSG_REJECT          // 用户在机器人资料卡手动关闭"主动消息"推送
  - C2C_MSG_RECEIVE         // 用户在机器人资料卡手动开启"主动消息"推送开关
  - GROUP_AT_MESSAGE_CREATE // 用户在群里@机器人时收到的消息
  - GROUP_ADD_ROBOT         // 机器人被添加到群聊
  - GROUP_DEL_ROBOT         // 机器人被移出群聊
  - GROUP_BOT_RECV_SCOPE_CHANGE // 机器人接收消息范围变更

INTERACTION (1 << 26)
  - INTERACTION_CREATE     // 互动事件创建时

MESSAGE_AUDIT (1 << 27)
  - MESSAGE_AUDIT_PASS     // 消息审核通过
  - MESSAGE_AUDIT_REJECT   // 消息审核不通过

FORUMS_EVENT (1 << 28)  // 论坛事件，仅 *私域* 机器人能够设置此 intents。
  - FORUM_THREAD_CREATE     // 当用户创建主题时
  - FORUM_THREAD_UPDATE     // 当用户更新主题时
  - FORUM_THREAD_DELETE     // 当用户删除主题时
  - FORUM_POST_CREATE       // 当用户创建帖子时
  - FORUM_POST_DELETE       // 当用户删除帖子时
  - FORUM_REPLY_CREATE      // 当用户回复评论时
  - FORUM_REPLY_DELETE      // 当用户回复评论时
  - FORUM_PUBLISH_AUDIT_RESULT      // 当用户发表审核通过时

AUDIO_ACTION (1 << 29)
  - AUDIO_START             // 音频开始播放时
  - AUDIO_FINISH            // 音频播放结束时
  - AUDIO_ON_MIC            // 上麦时
  - AUDIO_OFF_MIC           // 下麦时

PUBLIC_GUILD_MESSAGES (1 << 30) // 消息事件，此为公域的消息事件
  - AT_MESSAGE_CREATE       // 当收到@机器人的消息时
  - PUBLIC_MESSAGE_DELETE   // 当频道的消息被删除时
```

###### 举例

如开发者需要接收用户 at 机器人的消息，那么就需要在 `intents` 中设置接收 `PUBLIC_GUILD_MESSAGES`。则需要先计算 `1 << 30` 的值。然后与 `0` 做位或操作，得到最终需要传递的 `intents`。

如果涉及到多个事件类型的接收，则需要将多个结果做位或操作，如：`0|1<<30|1<<1` 代表订阅 `PUBLIC_GUILD_MESSAGES` 和 `GUILD_MEMBERS` 这两类事件。

###### 权限

事件类型的订阅，是有权限控制的，除了 `GUILDS`，`PUBLIC_GUILD_MESSAGES`，`GUILD_MEMBERS` 事件是基础的事件，默认有权限订阅之外，其他的特殊事件，都需要经过申请才能够使用，如果在鉴权的时候传递了无权限的 `intents`， `websocket` 会报错，并直接关闭连接。请开发者注意订阅事件的范围需要控制在自己所需要的范围之内。

如果拥有的某个特殊事件类型的权限被取消，则在当前连接上不会报错，但是将不会收到对应的事件类型，如果重新连接，则报错，所以如果开发者的事件类型权限被取消，请及时调整监听事件代码，避免报错导致的无法连接。

##### 分片连接LoadBalance

随着`bot`的增长并被添加到越来越多的频道中，事件越来越多，业务有必要对事件进行水平分割，实现负载均衡。机器人网关实现了一种用户可控制的分片方法，该方法允许跨多个网关连接拆分事件。 分片完全由用户控制，并且不需要在单独的连接之间进行状态共享。

要在连接上启用分片，需要在建立连接的时候指定分片参数，具体参考[gateway](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/reference.html)

###### 获得合适的分片数

使用[/gateway/bot](https://bot.q.qq.com/wiki/develop/api-v2/openapi/wss/shard_url_get.html)接口获取网关地址的时候，会同时返回一个建议的 `shard`数，及最大并发限制。

```json
{
  "url": "wss://api.bot.qq.com/websocket",
  "shards": 1,
  "session_start_limit": {
    "total": 1000,
    "remaining": 1000,
    "reset_after": 86400000,
    "max_concurrency": 1
  }
}
```

###### 分片规则

分片是按照频道id进行哈希的，同一个频道的信息会固定从同一个链接推送。具体哈希计算规则如下：

```bash
shard_id = (guild_id >> 22) % num_shards
```

###### 最大连接数

每个机器人创建的连接数不能超过`remaining`剩余连接数

<a id="page-81"></a>

### opcode

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/opcode.html

所有opcode列表如下：

| CODE | 名称 | 客户端操作 | 描述 |
| --- | --- | --- | --- |
| 0 | Dispatch | Receive | 服务端进行消息推送 |
| 1 | Heartbeat | Send/Receive | 客户端或服务端发送心跳 |
| 2 | Identify | Send | 客户端发送鉴权 |
| 6 | Resume | Send | 客户端恢复连接 |
| 7 | Reconnect | Receive | 服务端通知客户端重新连接 |
| 9 | Invalid Session | Receive | 当identify或resume的时候，如果参数有错，服务端会返回该消息 |
| 10 | Hello | Receive | 当客户端与网关建立ws连接之后，网关下发的第一条消息 |
| 11 | Heartbeat ACK | Receive/Reply | 当发送心跳成功之后，就会收到该消息 |
| 12 | HTTP Callback ACK | Reply | 仅用于 http 回调模式的回包，代表机器人收到了平台推送的数据() |
| 13 | 回调地址验证 | Receive | 开放平台对机器人服务端进行验证 |

客户端操作含义如下：

* `Receive` 客户端接收到服务端 push 的消息
* `Send` 客户端发送消息
* `Reply` 客户端接收到服务端发送的消息之后的回包（HTTP 回调模式）

<a id="page-82"></a>

### 使用 Websocket 接入

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/reference.html

##### payload

payload 指的是在 websocket 连接上传输的数据，网关的上下行消息采用的都是同一个结构，如下：

```json
{
  "op": 0,
  "d": {},
  "s": 42,
  "t": "GATEWAY_EVENT_NAME"
}
```

`op` 指的是 opcode，全部 opcode 列表参考 [opcode](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/opcode.html)。

`s` 下行消息都会有一个序列号，标识消息的唯一性，客户端需要再发送心跳的时候，携带客户端收到的最新的`s`。

`t`和`d` 主要是用在`op`为 `0 Dispatch` 的时候，`t` 代表事件类型，`d` 代表事件内容，不同事件类型的事件内容格式都不同，请注意识别。

##### 1.连接到 Gateway

第一步先调用 [/gateway](https://bot.q.qq.com/wiki/develop/api-v2/openapi/wss/url_get.html) 或 [/gateway/bot](https://bot.q.qq.com/wiki/develop/api-v2/openapi/wss/shard_url_get.html) 接口获取网关地址。 会得到一个类似下面这样的地址：

```text
wss://api.bot.qq.com/websocket/
```

然后进行 websocket 连接，一旦连接成功，就会返回 [OpCode 10 Hello](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/opcode.html) 消息。这个消息主要的内容是心跳周期，单位毫秒(milliseconds)，如下：

```json
{
  "op": 10,
  "d": {
    "heartbeat_interval": 45000
  }
}
```

##### 2.鉴权连接

建立 websocket 连接之后，就需要进行鉴权了，需要发送一个 [OpCode 2 Identify](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/opcode.html) 消息，如下：

```json
{
  "op": 2,
  "d": {
    "token": "my_token",
    "intents": 513,
    "shard": [0, 4],
    "properties": {
      "$os": "linux",
      "$browser": "my_library",
      "$device": "my_library"
    }
  }
}
```

`token` 是创建机器人的时候分配的，格式为`Bot {appid}.{app_token}`

`intents` 是此次连接所需要接收的事件，具体可参考 [Intents](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/event-emit.html#事件类型Intents)

`shard` 该参数是用来进行水平分片的。该参数是个拥有两个元素的数组。例如：`[0,4]`，代表分为四个片，当前链接是第 0 个片，业务稍后应该继续建立 shard 为`[1,4]`,`[2,4]`,`[3,4]`的链接，才能完整接收事件。更多详细的内容可以参考[Shard](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/event-emit.html#分片连接LoadBalance)。

`properties` 目前无实际作用，可以按照自己的实际情况填写，也可以留空

鉴权成功之后，后台会下发一个 `Ready Event`，结构如下：

```json
{
  "op": 0,
  "s": 1,
  "t": "READY",
  "d": {
    "version": 1,
    "session_id": "082ee18c-0be3-491b-9d8b-fbd95c51673a",
    "user": {
      "id": "6158788878435714165",
      "username": "群pro测试机器人",
      "bot": true
    },
    "shard": [0, 0]
  }
}
```

##### 3.发送心跳

鉴权成功之后，就需要按照周期进行心跳发送。`d`为客户端收到的最新的消息的`s`，如果是第一次连接，传`null`。

```json
{
  "op": 1,
  "d": 251
}
```

心跳发送成功之后会收到 [OpCode 11 Heartbeat ACK](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/opcode.html) 消息，如下：

```json
{
  "op": 11
}
```

##### 4.恢复连接

有很多原因都会导致连接断开，断开之后短时间内重连会补发中间遗漏的事件，以保障业务逻辑的正确性。断开重连不需要发送`Identify`请求。在连接到 Gateway 之后，需要发送 [Opcode 6 Resume](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/opcode.html)消息，结构如下：

```json
{
  "op": 6,
  "d": {
    "token": "my_token",
    "session_id": "session_id_i_stored",
    "seq": 1337
  }
}
```

其中 `seq` 指的是在接收事件时候的 `s` 字段，我们推荐开发者在处理过事件之后记录下 `s` 这样可以在 resume 的时候传递给 websocket，websocket 会自动补发这个 seq 之后的事件。

恢复成功之后，就开始补发遗漏事件，所有事件补发完成之后，会下发一个 `Resumed Event`，结构如下：

```json
{
  "op": 0,
  "s": 2002,
  "t": "RESUMED",
  "d": ""
}
```

<a id="page-85"></a>

### 安全和授权

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/sign.html

开发者需要对每一次回调请求，根据回调中的签名等信息验证请求者身份，避免安全隐患。目前签名算法使用Ed25519。

#### 安全凭证

开发者平台的 Bot Secret 用于加密签名字符串和服务器端验证签名字符串的密钥。用户必须严格保管安全凭证，避免泄露。

#### 验证签名

##### 1\. 签名验证参数

| 字段名 | 说明 | 参考值 |
| --- | --- | --- |
| X-Signature-Ed25519 | HTTP Header 中透传 Signature | 3ecd***（64字节） |
| X-Signature-Timestamp | HTTP Header 透传的签名时间戳 | 1636373772 |
| HTTP Body | HTTP 请求中 Body 值 | {"msg":"hello"} |

##### 2\. 验证签名过程

以下代码以Go语言为例,引用 `crypto/ed25519` 包实现 `Ed25519` 算法

* 根据开发者平台的 Bot Secret 值进行repeat操作得到签名32字节的 seed ,根据 seed 调用 Ed25519 算法生成32字节公钥

```go
  // 根据botSecret进行repeat操作后得到seed值计算出公钥
  seed := botSecret
  for len(seed) < ed25519.SeedSize {
    seed = strings.Repeat(seed, 2)
  }
  rand := strings.NewReader(seed[:ed25519.SeedSize])
  publicKey, privateKey, err := ed25519.GenerateKey(rand)
```

DEMO

```text
【输入】
secret: naOC0ocQE3shWLAfffVLB1rhYPG7
seed: naOC0ocQE3shWLAfffVLB1rhYPG7naOC
【输出】
publicKey: [215 195 98 254 120 174 248 31 242 50 135 180 147 98 139 93 176 42 60 79 227 11 33 94 77 25 96 155 93 118 103 58]
privateKey: [110 97 79 67 48 111 99 81 69 51 115 104 87 76 65 102 102 102 86 76 66 49 114 104 89 80 71 55 110 97 79 67 215 195 98 254 120 174 248 31 242 50 135 180 147 98 139 93 176 42 60 79 227 11 33 94 77 25 96 155 93 118 103 58]
```

* 获取 HTTP Header 中 X-Signature-Ed25519 的值进行 hec (十六进制解码)操作后的得到 Signature 并进行校验

```go
  // 取HTTP header中X-Signature-Ed25519(进行hex解码)并校验
  signature := req.Header.Get("X-Signature-Ed25519")
  if signature == "" {
    return false
  }
  sig, err := hex.DecodeString(signature)
  if err != nil {
    return false
  }
  if len(sig) != ed25519.SignatureSize || sig[63]&224 != 0 {
    return false
  }
```

* 获取 HTTP Header 中 X-Signature-Timestamp 的和 HTTP Body 的值按照 timestamp+body 顺序进行组合成签名体msg

```go
    // 取HTTP header中 X-Signature-Timestamp 并校验
  timestamp := req.Header.Get("X-Signature-Timestamp")
  if timestamp == "" {
    return false
  }
  httpBody, err := io.ReadAll(req.Body)
  if err != nil {
    return false
  }
  // 按照timestamp+Body顺序组成签名体
  var msg bytes.Buffer
  msg.WriteString(timestamp)
  msg.Write(httpBody)
  if err != nil {
    return false
  }
```

* 根据公钥、Signature、签名体调用 Ed25519 算法进行验证

```go
  ed25519.Verify(publicKey, msg.Bytes(), sig)
```

DEMO

```text
【输入】
secret: naOC0ocQE3shWLAfffVLB1rhYPG7
body: { "op": 0,"d": {}, "t": "GATEWAY_EVENT_NAME"}
timestamp: 1725442341

【输出】
sig: 865ad13a61752ca65e26bde6676459cd36cf1be609375b37bd62af366e1dc25a8dc789ba7f14e017ada3d554c671a911bfdf075ba54835b23391d509579ed002
```

<a id="sec-2"></a>

## 三、事件订阅机制（Webhook 与 WebSocket）

<a id="page-76"></a>

### 通用数据结构

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/event-emit/payload.html

`payload` 指的是在 `webhook` 或 `websocket` 连接上传输的数据，网关的上下行消息采用的都是同一个结构，如下：

```json
{
  "id":"event_id",
  "op": 0,
  "d": {},
  "s": 42,
  "t": "GATEWAY_EVENT_NAME"
}
```

| 字段 | 描述 |
| --- | --- |
| id | 事件id |
| op | 指的是 opcode，参考连接维护 |
| s | 下行消息都会有一个序列号，标识消息的唯一性，客户端需要再发送心跳的时候，携带客户端收到的最新的 s |
| t | 代表事件类型。主要用在 op 为 0 Dispatch 的时候 |
| d | 代表事件内容，不同事件类型的事件内容格式都不同，请注意识别。主要用在 op 为 0 Dispatch 的时候 |

#### OpCode 含义

所有 `opcode` 列表如下：

| CODE | 名称 | 接入方式 | 客户端行为 | 描述 |
| --- | --- | --- | --- | --- |
| 0 | Dispatch | webhook/websocket | Receive | 服务端进行消息推送 |
| 1 | Heartbeat | websocket | Send/Receive | 客户端或服务端发送心跳 |
| 2 | Identify | websocket | Send | 客户端发送鉴权 |
| 6 | Resume | websocket | Send | 客户端恢复连接 |
| 7 | Reconnect | websocket | Receive | 服务端通知客户端重新连接 |
| 9 | Invalid Session | websocket | Receive | 当 identify 或 resume 的时候，如果参数有错，服务端会返回该消息 |
| 10 | Hello | websocket | Receive | 当客户端与网关建立 ws 连接之后，网关下发的第一条消息 |
| 11 | Heartbeat ACK | websocket | Receive/Reply | 当发送心跳成功之后，就会收到该消息 |
| 12 | HTTP Callback ACK | webhook | Reply | 仅用于 http 回调模式的回包，代表机器人收到了平台推送的数据 |
| 13 | 回调地址验证 | webhook | Receive | 开放平台对机器人服务端进行验证 |

客户端行为含义如下：

* `Receive` 客户端接收到服务端 `push` 的消息
* `Send` 客户端发送消息
* `Reply` 客户端接收到服务端发送的消息之后的回包（HTTP 回调模式）

#### 事件订阅 Intents

事件的 `intents` 是一个标记位，每一位都代表不同的事件，如果需要接收某类事件，就将该位置为 `1`。

每个 `intents` 位代表的是一类事件，可以使用 `websocket` 传输的数据中的 `t` 字段的值来区分。

事件和位移的关系如下：

```text
GUILDS (1 << 0)
  - GUILD_CREATE           // 当机器人加入新guild时
  - GUILD_UPDATE           // 当guild资料发生变更时
  - GUILD_DELETE           // 当机器人退出guild时
  - CHANNEL_CREATE         // 当channel被创建时
  - CHANNEL_UPDATE         // 当channel被更新时
  - CHANNEL_DELETE         // 当channel被删除时

GUILD_MEMBERS (1 << 1)
  - GUILD_MEMBER_ADD       // 当成员加入时
  - GUILD_MEMBER_UPDATE    // 当成员资料变更时
  - GUILD_MEMBER_REMOVE    // 当成员被移除时

GUILD_MESSAGES (1 << 9)    // 消息事件，仅 *私域* 机器人能够设置此 intents。
  - MESSAGE_CREATE         // 发送消息事件，代表频道内的全部消息，而不只是 at 机器人的消息。内容与 AT_MESSAGE_CREATE 相同
  - MESSAGE_DELETE         // 删除（撤回）消息事件

GUILD_MESSAGE_REACTIONS (1 << 10)
  - MESSAGE_REACTION_ADD    // 为消息添加表情表态
  - MESSAGE_REACTION_REMOVE // 为消息删除表情表态

DIRECT_MESSAGE (1 << 12)
  - DIRECT_MESSAGE_CREATE   // 当收到用户发给机器人的私信消息时
  - DIRECT_MESSAGE_DELETE   // 删除（撤回）消息事件

GROUP_AND_C2C_EVENT (1 << 25)
  - C2C_MESSAGE_CREATE      // 用户单聊发消息给机器人时候
  - FRIEND_ADD              // 用户添加使用机器人
  - FRIEND_DEL              // 用户删除机器人
  - C2C_MSG_REJECT          // 用户在机器人资料卡手动关闭"主动消息"推送
  - C2C_MSG_RECEIVE         // 用户在机器人资料卡手动开启"主动消息"推送开关
  - GROUP_AT_MESSAGE_CREATE // 用户在群里@机器人时收到的消息
  - GROUP_ADD_ROBOT         // 机器人被添加到群聊
  - GROUP_DEL_ROBOT         // 机器人被移出群聊
  - GROUP_BOT_RECV_SCOPE_CHANGE // 机器人接收消息范围变更

INTERACTION (1 << 26)
  - INTERACTION_CREATE     // 互动事件创建时

MESSAGE_AUDIT (1 << 27)
  - MESSAGE_AUDIT_PASS     // 消息审核通过
  - MESSAGE_AUDIT_REJECT   // 消息审核不通过

FORUMS_EVENT (1 << 28)  // 论坛事件，仅 *私域* 机器人能够设置此 intents。
  - FORUM_THREAD_CREATE     // 当用户创建主题时
  - FORUM_THREAD_UPDATE     // 当用户更新主题时
  - FORUM_THREAD_DELETE     // 当用户删除主题时
  - FORUM_POST_CREATE       // 当用户创建帖子时
  - FORUM_POST_DELETE       // 当用户删除帖子时
  - FORUM_REPLY_CREATE      // 当用户回复评论时
  - FORUM_REPLY_DELETE      // 当用户回复评论时
  - FORUM_PUBLISH_AUDIT_RESULT      // 当用户发表审核通过时

AUDIO_ACTION (1 << 29)
  - AUDIO_START             // 音频开始播放时
  - AUDIO_FINISH            // 音频播放结束时
  - AUDIO_ON_MIC            // 上麦时
  - AUDIO_OFF_MIC           // 下麦时

PUBLIC_GUILD_MESSAGES (1 << 30) // 消息事件，此为公域的消息事件
  - AT_MESSAGE_CREATE       // 当收到@机器人的消息时
  - PUBLIC_MESSAGE_DELETE   // 当频道的消息被删除时
```

##### 举例

如开发者需要接收用户 at 机器人的消息，那么就需要在 `intents` 中设置接收 `PUBLIC_GUILD_MESSAGES`。则需要先计算 `1 << 30` 的值。然后与 `0` 做位或操作，得到最终需要传递的 `intents`。

如果涉及到多个事件类型的接收，则需要将多个结果做位或操作，如：`0|1<<30|1<<1` 代表订阅 `PUBLIC_GUILD_MESSAGES` 和 `GUILD_MEMBERS` 这两类事件。

##### 权限

事件类型的订阅，是有权限控制的，除了 `GUILDS`，`PUBLIC_GUILD_MESSAGES`，`GUILD_MEMBERS` 事件是基础的事件，默认有权限订阅之外，其他的特殊事件，都需要经过申请才能够使用，如果在鉴权的时候传递了无权限的 `intents`，`websocket` 会报错，并直接关闭连接。请开发者注意订阅事件的范围需要控制在自己所需要的范围之内。

如果拥有的某个特殊事件类型的权限被取消，则在当前连接上不会报错，但是将不会收到对应的事件类型，如果重新连接，则报错，所以如果开发者的事件类型权限被取消，请及时调整监听事件代码，避免报错导致的无法连接。

<a id="page-77"></a>

### Webhook 方式

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/event-emit/webhook.html

QQ 机器人开放平台支持通过使用 HTTP 接口接收事件。开发者可通过[管理端 (opens new window)](https://q.qq.com/qqbot/#/developer/webhook-setting)设定回调地址，监听事件等。

目前回调地址允许配置的端口号为：80、443、8080、8443。

#### 签名校验

机器人服务端需要对回调请求进行签名验证以保证数据没有被篡改过。[签名算法](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/sign.html)

#### 回调地址及事件监听配置

开发者需要提供一个 HTTPS 回调地址。并选定监听的事件类型。开放平台会将事件通过回调的方式推送给机器人。

![event_subscription](https://qq-ai.cdn-go.cn/web/bot-docs/-/v1.46.0/assets/img/webhook_new.b24ed4d6.png)

配置回调地址后，开放平台会对回调地址进行验证：

* 请求结构(Payload.d)

| 字段 | 描述 |
| --- | --- |
| plain_token | 需要计算签名的字符串 |
| event_ts | 计算签名使用时间戳 |

* 返回结果

| 字段 | 描述 |
| --- | --- |
| plain_token | 需要计算签名的字符串 |
| signature | 签名 |

计算过程如下(golang)：

```go
func handleValidation(rw http.ResponseWriter, r *http.Request, botSecret string) {
	httpBody, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println("read http body err", err)
		return
	}
	payload := &Payload{}
	if err = json.Unmarshal(httpBody, payload); err != nil {
		log.Println("parse http payload err", err)
		return
	}
	validationPayload := &ValidationRequest{}
	if 	err = json.Unmarshal(payload.Data, validationPayload);err != nil {
		log.Println("parse http payload failed:", err)
		return
	}
	seed := botSecret
	for len(seed) < ed25519.SeedSize {
		seed = strings.Repeat(seed, 2)
	}
	seed = seed[:ed25519.SeedSize]
	reader := strings.NewReader(seed)
	// GenerateKey 方法会返回公钥、私钥，这里只需要私钥进行签名生成不需要返回公钥
	_, privateKey, err := ed25519.GenerateKey(reader)
	if err != nil {
		log.Println("ed25519 generate key failed:", err)
		return
	}
	var msg bytes.Buffer
	msg.WriteString(validationPayload.EventTs)
	msg.WriteString(validationPayload.PlainToken)
	signature := hex.EncodeToString(ed25519.Sign(privateKey, msg.Bytes()))
	if err != nil {
		log.Println("generate signature failed:", err)
		return
	}
	rspBytes, err := json.Marshal(
		&ValidationResponse{
			PlainToken: validationPayload.PlainToken,
			Signature:  signature,
		})
	if err != nil {
		log.Println("handle validation failed:", err)
		return
	}
	rw.Write(rspBytes)
}
```

例如机器人账号

```text
appid: 11111111
secret: DG5g3B4j9X2KOErG
```

回调验证请求：

```text
headers: User-Agent:[QQBot-Callback] X-Bot-Appid:[11111111]
body: {"d":{"plain_token":"Arq0D5A61EgUu4OxUvOp","event_ts":"1725442341"},"op":13},
```

机器人应返回：

```text
body: {"plain_token": "Arq0D5A61EgUu4OxUvOp","signature": "87befc99c42c651b3aac0278e71ada338433ae26fcb24307bdc5ad38c1adc2d01bcfcadc0842edac85e85205028a1132afe09280305f13aa6909ffc2d652c706"}
```

<a id="page-79"></a>

### WebSocket 方式

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/event-emit/websocket.html

#### 发起连接到 Gateway

第一步先调用 [获取通用WSS 接入点](https://bot.q.qq.com/wiki/develop/api-v2/openapi/wss/url_get.html) 或 [获取带分片WSS 接入点](https://bot.q.qq.com/wiki/develop/api-v2/openapi/wss/shard_url_get.html) 接口获取网关地址。

会得到一个类似下面这样的地址：

```text
wss://api.bot.qq.com/websocket/
```

然后进行 `websocket` 长连接建立，一旦连接成功，就会返回 OpCode 10 Hello 消息。这个消息主要的内容是心跳周期，单位毫秒(milliseconds)，如下：

```json
{
  "op": 10,
  "d": {
    "heartbeat_interval": 45000
  }
}
```

#### 登录鉴权获得 Session

`websocket` 长连接建立之后，需要进行登录鉴权，登录鉴权成功后会获得一个 session 会话 id，只有登录成功后，QQ 后台才会下发事件通知。

发送一个 OpCode 2 Identify 消息，`payload` 如下：

```json
{
  "op": 2,
  "d": {
    "token": "token string",
    "intents": 513,
    "shard": [0, 4],
    "properties": {
      "$os": "linux",
      "$browser": "my_library",
      "$device": "my_library"
    }
  }
}
```

| 字段 | 描述 |
| --- | --- |
| token | 格式为 "QQBot {AccessToken}" |
| intents | 是此次连接所需要接收的事件，具体可参考 事件订阅 Intents |
| shard | 考虑到开发者事件接收时可以实现负载均衡，QQ 提供了分片逻辑，事件通知会落在不同的分片上，该参数是个拥有两个元素的数组。例如： [0,4]，代表分为四个片，当前链接是第 0 个片，业务稍后应该继续建立 shard 为 [1,4] , [2,4] , [3,4] 的链接，才能完整接收事件，更多详细的内容可以参考 Shard 机制。若无需分片，使用 [0, 1] 即可。 |
| properties | 目前无实际作用，可以按照自己的实际情况填写，也可以留空 |

鉴权成功之后，QQ 后台会下发一个 Ready Event，`payload` 如下：

```json
{
  "op": 0,
  "s": 1,
  "t": "READY",
  "d": {
    "version": 1,
    "session_id": "082ee18c-0be3-491b-9d8b-fbd95c51673a",
    "user": {
      "id": "6158788878435714165",
      "username": "群pro测试机器人",
      "bot": true
    },
    "shard": [0, 0]
  }
}
```

#### 发送心跳 Ack

鉴权成功之后，就需要按照周期进行心跳发送。d 为客户端收到的最新的消息的 s，如果是首次连接，d 为传 null，`payload` 如下：

```json
{
  "op": 1,
  "d": 251
}
```

心跳发送成功之后会收到 OpCode 11 Heartbeat ACK 消息，`payload` 如下：

```json
{
  "op": 11
}
```

#### 恢复登录态 Session

有很多原因可能会导致 `websocket` 长连接断开，断开之后短时间内重连会补发中间遗漏的事件，以保障业务逻辑的正确性。断开重连 gateway 后不需要发送重新登录 OpCode 2 Identify 请求。在连接到 `Gateway` 之后，需要发送 OpCode 6 Resume 消息，`payload` 如下：

```json
{
  "op": 6,
  "d": {
    "token": "my_token",
    "session_id": "session_id_i_stored",
    "seq": 1337
  }
}
```

其中 `seq` 指的是在接收事件时候的 `s` 字段，我们推荐开发者在处理过事件之后记录下 `s` 这样可以在 `resume` 的时候传递给 `websocket`，`websocket` 会自动补发这个 seq 之后的事件。

恢复成功之后，就开始补发遗漏事件，所有事件补发完成之后，会下发一个 `Resumed Event`，`payload` 如下：

```json
{
  "op": 0,
  "s": 2002,
  "t": "RESUMED",
  "d": ""
}
```

#### 分片连接 LoadBalance

随着 bot 的增长并被添加到越来越多的频道中，事件越来越多，业务有必要对事件进行水平分割，实现负载均衡。机器人网关实现了一种用户可控制的分片方法，该方法允许跨多个网关连接拆分事件。分片完全由用户控制，并且不需要在单独的连接之间进行状态共享。

要在连接上启用分片，需要在建立连接的时候指定分片参数，具体参考 [gateway](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/reference.html)

##### 获得合适的分片数

使用 [/gateway/bot](https://bot.q.qq.com/wiki/develop/api-v2/openapi/wss/shard_url_get.html) 接口获取网关地址的时候，会同时返回一个建议的 `shard` 数，及最大并发限制。

```json
{
  "url": "wss://api.bot.qq.com/websocket",
  "shards": 1,
  "session_start_limit": {
    "total": 1000,
    "remaining": 1000,
    "reset_after": 86400000,
    "max_concurrency": 1
  }
}
```

##### 分片规则

分片是按照频道 id 进行哈希的，同一个频道的信息会固定从同一个链接推送。具体哈希计算规则如下：

```bash
shard_id = (guild_id >> 22) % num_shards
```

##### 最大连接数

每个机器人创建的连接数不能超过 `remaining` 剩余连接数。

#### WebSocket 错误码

| 值 | 含义 | 是否可以重试 RESUME | 是否可以重试 IDENTIFY |
| --- | --- | --- | --- |
| 4001 | 无效的 opcode | 否 | 否 |
| 4002 | 无效的 payload | 否 | 否 |
| 4007 | seq 错误 | 否 | 是 |
| 4006 | 无效的 session id，无法继续 resume，请 identify | 否 | 是 |
| 4008 | 发送 payload 过快，请重新连接，并遵守连接后返回的频控信息 | 是 | 是 |
| 4009 | 连接过期，请重连并执行 resume 进行重新连接 | 是 | 是 |
| 4010 | 无效的 shard | 否 | 否 |
| 4011 | 连接需要处理的 guild 过多，请进行合理的分片 | 否 | 否 |
| 4012 | 无效的 version | 否 | 否 |
| 4013 | 无效的 intent | 否 | 否 |
| 4014 | intent 无权限 | 否 | 否 |
| 4900~4913 | 内部错误，请重连 | 否 | 是 |
| 4914 | 机器人已下架，只允许连接沙箱环境，请断开连接，检验当前连接环境 | 否 | 否 |
| 4915 | 机器人已封禁，不允许连接，请断开连接，申请解封后再连接 | 否 | 否 |

针对 WebSocket 错误码的简单处理逻辑：

* 4009 可以重新发起 resume
* 4914，4915 不可以连接，请联系官方解封
* 其他错误，请重新发起 identify

<a id="sec-3"></a>

## 四、消息收发

<a id="page-176"></a>

### 消息相关

> 该页面为分组/索引页，无独立正文内容。

原链接：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/

<a id="page-177"></a>

### 消息收发概述

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/overview.html

机器人可在 QQ 单聊、群聊、频道三种场景下收发消息。本页介绍基础概念与通用规则，具体接口与事件请参考对应子分类。

#### 收发场景

| 场景 | 发送消息 | 接收事件 |
| --- | --- | --- |
| QQ 单聊 | 发送单聊消息 / 流式消息 | C2C_MESSAGE_CREATE |
| QQ 群聊 | 发送群消息 | GROUP_AT_MESSAGE_CREATE / GROUP_MESSAGE_CREATE |
| 频道 | 发送子频道消息 / 频道私信 | 频道消息事件 |

##### 对话场景图示

说明

机器人可以被添加各种聊天场景下

| 单聊 | 群聊 | 文字子频道 | 频道私信 |
| --- | --- | --- | --- |
|  |  |  |  |

#### 主动消息与被动消息

| 类型 | 特征 | 说明 |
| --- | --- | --- |
| 主动消息 | 无任何条件 | 机器人主动触达用户，用户可在客户端关闭「允许主动发送」开关，关闭后主动消息将发送失败 |
| 互动召回消息 | is_wakeup=true | 用户主动与机器人对话之后每个周期内可下发 1 条召回消息 |
| 被动消息（回复用户） | 携带 msg_id | 对用户消息的回复 |
| 被动消息（响应事件） | 携带 event_id | 对事件的回复 |

#### 消息类型

通过 `msg_type` 指定消息内容格式：

| msg_type | 类型 | 内容字段 | 发送 | 接收 |
| --- | --- | --- | --- | --- |
| 0 | 文本 | content | ✅ | ✅ |
| 2 | Markdown | markdown | ✅ | - |
| 6 | 输入中状态 | input_notify | ✅（单聊 / 群聊） | - |
| 7 | 富媒体 | media （需先上传文件获取 file_info） | ✅ | ✅ |
| 8 | 图文卡片 | card（Type=tuwen） | ✅（单聊 / 群聊） | - |

除上述之外，响应中还可能收到图片、视频、语音、表情、卡片等类型，详见 [消息类型](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/type/overview.html)。

#### 富媒体消息

图片、视频、语音、文件等富媒体需先上传获取 `file_info`，再通过发消息接口（`msg_type=7`）携带 `media.file_info` 发送。

上传方式：

* **分片上传**：推荐使用，无需开发者提供公网 CDN 地址，参考 [分片上传流程](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/rich-media.html#分片上传（推荐）)
* **整文件上传**：[单聊上传](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/rich-media.html#url-上传) / [群聊上传](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/rich-media.html#url-上传)

>   * `file_info` 有时效性（`ttl`），过期需重新上传。
>   * 单聊和群聊的文件上传接口不互通。
>

#### 频率与时效规则

##### 被动消息

| 场景 | 有效期 | 每条消息可回复次数 |
| --- | --- | --- |
| 单聊 | 60 分钟 | 4 次 |
| 群聊 | 60 分钟 | 5 次（机器人开发者为群主或管理员时 50 次） |
| 频道 | 5 分钟 | - |

> 注：群消息的 `msg_id` 也可用于单聊消息接口（`POST /v2/users/{user_openid}/messages`）私聊回复该群消息的发送者，需用户与机器人为好友关系；有效期与回复次数按群消息规则计算，并与群内回复共用次数上限。
>
> 注：官方「消息收发概述」页面的被动消息表格尚未同步 20261117 变更（仍写 5 分钟 / 5 次），此处以更新日志为准。

##### 主动消息

主动消息与被动消息说明： QQ 用户可以在 QQ 客户端主动设置是否接收机器人发送的主动消息，如果设置了关闭，主动消息一律发送失败。

###### 单聊

* 主动消息发送频率限制（HTTP接口）

| 认证类型 | 场景 | Bot 维度频控 | 单关系维度频控 | 每日上限 |
| --- | --- | --- | --- | --- |
| 企业认证 | 单聊 | 10/qps | 20/qpm | 1000 条/用户 |
| 个人认证 | 单聊 | 10/qps | 20/qpm | 1000 条/用户 |
| 未认证 | 单聊 | 5/qps & 30/qpm | 20/qpm | 1000 条/用户 |

* 互动召回消息：在用户主动与机器人对话之后，机器人在未来 30 天内可下发互动召回消息给用户（消息类型与当前机器人拥有的消息类型权限一致），每个周期内可下发一条。分别为：当天、1 - 3 天、3 - 7 天、7 - 30 天，合计：4 个周期。在发消息接口中使用 is_wakeup 字段声明使用该能力。

###### 群聊

* 主动消息发送频率限制（HTTP接口）

| 认证类型 | 场景 | Bot 维度频控 | 单关系维度频控 | 每日上限 |
| --- | --- | --- | --- | --- |
| 企业认证 | 群 | 60/qpm | 20/qpm | 1000 条/群 |
| 个人认证 | 群 | 60/qpm | 20/qpm | 1000 条/群 |
| 未认证 | 群 | 30/qpm | 20/qpm | 1000 条/群 |

###### 文字子频道

* 主动消息在频道主或管理设置了情况下，按设置的数量进行限频。在未设置的情况遵循如下限制:
  * 主动推送消息，默认每天往每个子频道可推送的消息数是 20 条，超过会被限制。
  * 主动推送消息在每个频道中，每天可以往 2 个子频道推送消息。超过后会被限制。
* 不论主动消息还是被动消息，在一个子频道中，每秒 最多可发送 5 条 消息。
* 被动回复消息有效期为 5 分钟，超时会发送失败。
* 发送消息接口要求机器人接口需要连接到 WebSocket 上保持在线状态
* 有关主动消息审核，可以通过 事件订阅 Intents 中审核事件 MESSAGE_AUDIT 返回 MessageAudited 对象获取结果。

###### 频道私信

* 私信场景下，每个机器人每天可以对一个用户发 2 条 主动消息。
* 私信场景下，每个机器人每天累计可以发 200 条 主动消息。
* 被动回复消息有效期为 5 分钟，超时会发送失败。

#### 消息去重

相同 `msg_id` 可能多次推送，请结合 `msg_seq` 去重。被动回复时，相同的 `msg_id + msg_seq` 重复发送会失败，可递增 `msg_seq` 实现对同一消息的多次回复。

#### 撤回消息

机器人可撤回自己发送的消息（发送超过 **2 分钟** 不可撤回）：

* [撤回单聊消息](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_messages_message_id.delete.html)
* [撤回群聊消息](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages_message_id.delete.html)
* [撤回频道消息](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/recall.html) / [撤回频道私信](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/dms.html#撤回私信)

<a id="page-182"></a>

### 富媒体消息概述

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/rich-media.html

富媒体消息支持发送图片、视频、语音、文件等类型，需先将文件上传获取 `file_info`，再通过发消息接口（`msg_type=7`）携带 `media.file_info` 发送。

#### 支持的消息类型

| 图片 | 语音 | 视频 | 文件 |
| --- | --- | --- | --- |
|  |  |  |  |
| 支持 jpg/png/gif/webp/bmp 格式，发送后直接展示图片 | 支持 silk/mp3/wav/ogg 格式，发送后展示语音条 | 支持 mp4 格式，发送后展示视频封面可播放 | 支持任意格式，发送后展示文件卡片可下载 |

#### 文件类型与限制

| file_type | 类型 | 格式 | 软限制 | 硬限制 |
| --- | --- | --- | --- | --- |
| 1 | 图片 | png / jpg | 20 MB | 200 MB |
| 2 | 视频 | mp4 | 30 MB | 200 MB |
| 3 | 语音 | silk | 20 MB | 200 MB |
| 4 | 文件 | - | 200 MB | 200 MB |

超过软限制会降级为文件类型上传，超过硬限制会报错。

#### 上传方式

整文件上传使用 [单聊上传](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_files.post.html) / [群聊上传](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_files.post.html) 接口，直接传入文件 URL；文件较大时使用分片上传，参考 [单聊预上传](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_id_upload_prepare.post.html) 开始分片流程。

##### 分片上传（推荐）

适用于大文件或本地文件。分四步完成：

```text
1. 预上传
   调用 upload_prepare，传入文件信息和校验值
   → 获取 upload_id + block_size + 各分片预签名 URL

2. 分片 PUT
   按 block_size 将文件分片，逐片 HTTP PUT 到对应的预签名 URL

3. 确认分片
   每片 PUT 成功后调用 upload_part_finish，通知服务端该分片完成

4. 完成合并
   全部分片完成后，携带 upload_id 调用上传接口
   → 返回 file_info
```

流程图：

```text
 upload_prepare         分片 PUT + part_finish        上传接口（合并）
┌──────────────┐    ┌─────────────────────────┐    ┌──────────────────┐
│ 获取        │    │  for each chunk:        │    │ POST .../files   │
│ upload_id   │───▶│  PUT → presigned_url    │───▶│ { upload_id }   │
│ block_size  │    │  POST → part_finish     │    │ → file_info      │
│ presigned   │    └─────────────────────────┘    └──────────────────┘
│ URLs        │
└──────────────┘
```

##### URL 上传

适用于文件已在公网可访问的场景，直接传入文件 URL，平台自动下载转存。

```text
POST /v2/users/{user_openid}/files
{
  "file_type": 1,
  "url": "https://example.com/image.png"
}
```

返回 `file_info`，即可用于发消息。

#### 使用 file_info 发送

获取 `file_info` 后，在发消息接口中设置 `msg_type=7`，将 `file_info` 填入 `media` 字段：

```json
POST /v2/users/{user_openid}/messages
{
  "msg_type": 7,
  "media": {
    "file_info": "{上一步返回的 file_info}"
  }
}
```

> `srv_send_msg=true` 可在上传的同时直接发送，跳过单独调用发消息接口这一步，但会占用主动消息频次。

#### 单聊与群聊隔离

单聊和群聊的文件上传接口相互独立，上传的文件不能跨场景使用：

| 场景 | 上传接口 |
| --- | --- |
| 单聊 | /v2/users/{user_openid}/files |
| 群聊 | /v2/groups/{group_openid}/files |

对应的预上传和分片接口也需使用同场景的端点。

#### 注意事项

* `file_info` 有有效期（`ttl`），过期后需重新上传。
* `md5_10m`（文件前 10002432 字节，约 9.54 MB 的 MD5）可用于秒传判断，避免重复上传。
* 分片大小默认 5MB，并发数、重试策略由服务端在 `upload_config` 中下发。
* 上传接口超时建议设为 ≥ 5 秒。

<a id="page-183"></a>

### 消息交互概述

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/trans/overview.html

说明

在各种消息场景内，开发者可在消息体上实现自定义一些与用户的交互方式。

| 消息按钮 | 文字链 |
| --- | --- |
|  |  |

#### 消息按钮互动流程

消息按钮互动的整体流程如下：

1. **发送带按钮的消息**：机器人下发包含 `keyboard` 字段的消息，用户端看到消息底部挂载的按钮
2. **用户点击按钮**：平台推送 [`INTERACTION_CREATE`](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/interaction_create.html) 事件给机器人
3. **机器人响应互动**：机器人调用 [PUT /interactions/{interaction_id}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/interactions_interaction_id.put.html) 回复用户

##### 发送消息时携带 keyboard

在消息的 `keyboard` 字段中传入按钮配置，支持模板按钮和自定义按钮两种模式。

* 发送单聊消息：[keyboard 字段参考](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_messages.post.html#schema-keyboard)
* 发送群聊消息：[keyboard 字段参考](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages.post.html#schema-keyboard)

**按钮数据示例** （一处配置缓存一批按钮，动态提取生成行为按钮）：

```json
{
  "keyboard": {
    "id": "keyboard_id_xxx",
    "content": {
      "rows": [
        {
          "buttons": [
            {
              "id": "button_1",
              "render_data": {
                "label": "确认",
                "visited_label": "已确认",
                "style": 1
              },
              "action": {
                "type": 2,
                "permission": {
                  "type": 2,
                  "specify_role_ids": [],
                  "specify_user_ids": []
                },
                "click_limit": 1,
                "data": "/action_confirm",
                "at_bot_show_channel_list": false,
                "reply": true,
                "enter": true
              }
            }
          ]
        }
      ]
    }
  }
}
```

##### 响应互动

收到 `INTERACTION_CREATE` 事件后，需要在规定时间内调用 [PUT /interactions/{interaction_id}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/interactions_interaction_id.put.html) 响应，否则会超时。

**响应超时时间**：指令回调类场景为 3 秒。建议收到事件后尽快响应，避免因超时导致用户侧无反馈。

<a id="page-188"></a>

### 消息类型

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/type/overview.html

通过 `msg_type` 指定消息格式，不同的类型对应不同的内容字段和收发能力。

#### 发送：msg_type

发送消息时通过 `msg_type` 指定格式：

| msg_type | 类型 | 内容字段 | 说明 |
| --- | --- | --- | --- |
| 0 | 文本 | content | 纯文本消息 |
| 2 | Markdown | markdown | 支持 Markdown 语法，详见 Markdown 消息 |
| 6 | 输入中状态 | input_notify | 单聊 / 群聊可用，展示机器人正在输入 |
| 7 | 富媒体 | media | 图片/视频/语音/文件，需先上传获取 file_info |
| 8 | 图文卡片 | card | Type=tuwen，需填写 title / description / url / pic_url |

#### 接收：message_type

收到用户消息时，事件体中的 `message_type` 表示消息内容类型：

| message_type | 含义 | 说明 |
| --- | --- | --- |
| 0 | 普通文本 | content 字段携带文本内容 |
| 3 | 结构化卡片 | ark_data 字段携带卡片数据 |
| 103 | 引用消息 | msg_elements 字段携带嵌套内容 |

> 图片、视频、语音、文件等附加内容通过 `attachments` 字段携带（`content_type` 区分具体类型），不通过 `message_type` 单独表示。

#### 各场景支持情况

| 类型 | 单聊 | 群聊 | 频道 |
| --- | --- | --- | --- |
| 文本 | 收发 ✅ | 收发 ✅ | 收发 ✅ |
| Markdown | 发 ✅ / 收 ❌ | 收发 ✅ | 发 ✅ / 收 ❌ |
| 图片 | 收发 ✅ | 收发 ✅ | 收发 ✅ |
| 视频 | 收发 ✅ | 收发 ✅ | 收发 ✅ |
| 语音 | 收发 ✅ | 收发 ✅ | 收发 ✅ |
| 文件 | 收发 ✅ | 收发 ✅ | ❌ |
| 结构化卡片 | 发 ❌ / 收 ✅ | 发 ❌ / 收 ✅ | 发 ❌ / 收 ❌ |
| 图文卡片 | 发 ✅ / 收 ❌ | 发 ✅ / 收 ❌ | ❌ |
| 输入中状态 | 发 ✅ / 收 ❌ | 发 ✅ / 收 ❌ | ❌ |
| Embed | ❌ | ❌ | 发 ✅ / 收 ❌ |
| 表情表态 | ❌ | ❌ | 收发 ✅ |
| 引用消息 | 收 ✅ | 收 ✅ | 收 ✅ |

>   * 发送侧 msg_type 取值为 0/2/6/7/8（见上方表格）；3 为接收侧 ARK 结构化卡片，不用于发送
>   * 富媒体上传流程见 [富媒体使用说明](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/rich-media.html)
>   * 表情表态仅频道支持，详见 [表情表态](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/trans/emoji.html)
>

<a id="page-178"></a>

### 素材管理

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/material-management.html

开发者可将 Markdown 消息所需的图片预先上传到平台，获得 `qqbot-media://` 引用后写入 Markdown 消息，无需依赖网络资源。图片在有效期内可反复引用，发送时由平台自动转存。

#### 使用流程

1. `POST /v2/media-images/prepare` 申请上传，获得预签名 URL
2. `PUT <presigned_url>` 使用返回的预签名 URL 直传图片二进制
3. `POST /v2/media-images/complete` 完成上传，获得图片引用与 `image_id`
4. 在 Markdown 中引用：`![说明 #宽px #高px](qqbot-media://image/v1/<token>)`

#### 限制说明

| 项目 | 限制 |
| --- | --- |
| 单张图片大小 | 不超过 10MB |
| 支持格式 | png / jpeg / gif / webp |
| 文件名与 Content-Type | 扩展名需与 Content-Type 一致 |
| 单机器人数量上限 | 100 张（可通过删除接口释放） |
| 图片有效期 | 滑动过期：自最后一次被消息引用起 90 天内未使用则失效 |
| 上传任务有效期 | 4 小时（prepare 返回的 upload_id 超过 4 小时失效，需重新申请） |
| 预签名 URL 有效期 | 以 prepare 响应的 expires_in 为准 |

#### 申请图片上传

`POST /v2/media-images/prepare`

##### 请求参数

| 属性 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| file_name | string | 是 | 文件名（含扩展名，如 kline.png） |
| file_size | uint64 | 是 | 文件大小（字节） |
| content_type | string | 是 | 图片 MIME 类型：image/png / image/jpeg / image/gif / image/webp |
| md5 | string | 是 | 文件内容 MD5（32 位十六进制） |
| sha1 | string | 是 | 文件内容 SHA1（40 位十六进制） |

##### 返回参数

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| upload_id | string | 上传任务 ID，4 小时内有效 |
| presigned_url | string | 预签名上传 URL，用 HTTP PUT 直传图片二进制 |
| expires_in | uint32 | 预签名 URL 有效期（秒），过期后需重新申请 |

##### 示例

请求

```json
{
  "file_name": "kline.png",
  "file_size": 40156,
  "content_type": "image/png",
  "md5": "e10adc3949ba59abbe56e057f20f883e",
  "sha1": "d5c5d9b5b3d5d9e0a1b2c3d4e5f60718293a4b5c"
}
```

响应

```json
{
  "upload_id": "upload_1792051409302628435_772218",
  "presigned_url": "https://xxx.cos.ap-guangzhou.myqcloud.com/robot_upload/...",
  "expires_in": 3600
}
```

上传图片：使用返回的 `presigned_url`，以 HTTP PUT 直传图片二进制。请求头中的 Content-Type 必须与 prepare 时声明的 `content_type` 完全一致，否则 COS 会拒绝（403）。COS 返回响应头中的 ETag 即文件 MD5（去掉引号），供下一步使用：

```bash
curl -X PUT --data-binary @kline.png \
  -H "Content-Type: image/png" \
  "https://<presigned_url>"
```

#### 完成图片上传

`POST /v2/media-images/complete`

##### 请求参数

| 属性 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| upload_id | string | 是 | prepare 返回的上传任务 ID |
| md5 | string | 是 | 上传返回的 ETag（文件 MD5，32 位十六进制）。服务端会与 COS 对象实际 ETag 比对，不一致返回 40035003 |

##### 返回参数

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| image_id | string | 图片 ID，用于查询与删除 |
| url | string | Markdown 引用链接： qqbot-media://image/v1/&lt;token&gt; |
| ttl | uint32 | 滑动有效期窗口（秒）。每次发送消息引用该图片后自动顺延；90 天（7776000 秒）内未被引用则失效 |
| preview_url | string | 临时预览链接（外网 COS 预签名，短时效），仅供预览与发送前自查，请勿持久化存储 |

##### 示例

请求

```json
{
  "upload_id": "upload_1792051409302628435_772218",
  "md5": "e10adc3949ba59abbe56e057f20f883e"
}
```

响应

```json
{
  "image_id": "102083127_3f9a1c4b7d2e8065",
  "url": "qqbot-media://image/v1/6awbXUyjS27ckbHEMVNHr_ot0jW19fq...",
  "ttl": 7776000,
  "preview_url": "https://xxx.cos.ap-guangzhou.myqcloud.com/robot_upload/...?..."
}
```

在 Markdown 消息中引用（与公网图片语法一致，宽高可选）：

```json
{
  "msg_type": 2,
  "markdown": {
    "content": "![分时K线 #800px #400px](qqbot-media://image/v1/6awbXUyjS27ckbHEMVNHr_ot0jW19fq...)"
  }
}
```

#### 查询有效图片

`GET /v2/media-images?cursor={next_cursor}`

查询当前机器人的有效图片列表，按上传时间倒序。首页不传 `cursor`，翻页使用上一页返回的 `next_cursor`，为空表示已到末页。

##### 返回参数

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| images | Array | 图片列表 |
| images[].image_id | string | 图片 ID |
| images[].url | string | Markdown 引用链接 |
| images[].file_name | string | 上传时的文件名 |
| images[].preview_url | string | 临时预览链接（外网 COS 预签名，短时效），请勿持久化存储 |
| images[].created_at | int64 | 上传时间（Unix 秒） |
| images[].expires_at | int64 | 过期时间（Unix 秒），每次被引用后自动顺延 |
| next_cursor | string | 下一页游标，为空表示末页 |
| total | uint64 | 当前有效图片总数（与数量上限同一口径） |

##### 示例

响应

```json
{
  "images": [
    {
      "image_id": "102083127_3f9a1c4b7d2e8065",
      "url": "qqbot-media://image/v1/6awbXUyjS27ckbHEMVNHr_ot0jW19fq...",
      "file_name": "kline.png",
      "preview_url": "https://xxx.cos.ap-guangzhou.myqcloud.com/robot_upload/...?...",
      "created_at": 1792051409,
      "expires_at": 1792656210
    }
  ],
  "next_cursor": "",
  "total": 1
}
```

#### 删除图片

`DELETE /v2/media-images/{image_id}/delete`

删除指定图片，释放数量配额。删除后：

* 图片从查询列表消失，`total` 相应减少
* 引用链接立即失效，不能再被新消息引用
* 已发送消息不受影响（发送时平台已转存图片副本）

删除不存在的 `image_id` 返回 40035008。

##### 示例

```bash
curl -X DELETE "https://api.bot.qq.com/v2/media-images/102083127_3f9a1c4b7d2e8065/delete" \
  -H "Authorization: QQBot <access_token>"
```

响应：空 JSON 对象。

#### 错误码

| 错误码 | 说明 |
| --- | --- |
| 40035001 | 图片格式不支持（扩展名与 Content-Type 需为 png/jpeg/gif/webp 且一致） |
| 40035002 | 图片超过大小上限（默认 10MB） |
| 40035003 | 上传任务不存在、已过期（超过 4 小时）或不属于当前机器人 |
| 40035006 | 服务端内部错误（COS 处理、链接生成等失败），可稍后重试 |
| 40035007 | 图片数量超过上限（100 张），删除部分图片后重试 |
| 40035008 | 图片不存在或已被删除 |
| 40035009 | 图片已过期或已被删除，引用链接不再可用 |
| 40035010 | 引用链接无效，或不属于当前机器人 |

通用鉴权、请求头、基础 URL 等说明参见 [接口使用说明](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/api-use.html)。

#### 注意事项

1. 引用链接不要篡改：`qqbot-media://` 链接与机器人绑定，其他机器人无法引用（会返回 40035010）。
2. 时效：图片采用滑动过期，每次消息成功引用后有效期顺延至 90 天；连续 90 天未被引用则链接失效（40035009）。可提前用查询接口的 `expires_at` 确认剩余有效期。
3. 与公网图片并存：同一 Markdown 中 `qqbot-media://` 引用与普通公网图片 URL 可以混用。
4. 数量管理：单机器人默认上限 100 张，超限时 prepare/complete 返回 40035007；建议定期删除不再使用的图片。
5. 内容校验：服务端只校验文件名扩展名与 `content_type` 是否匹配，不校验文件实际内容。若上传内容并非声明的图片格式，complete 可能成功，但在发送消息时会因格式检查失败。请确保上传的确实是合法图片。
6. sha1 用途：prepare 需要提供文件 SHA1 用于上传任务登记与幂等识别，服务端在 complete 阶段以 md5 与 COS 对象实际 ETag 比对为准。

<a id="page-179"></a>

### 消息对象(Message)

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/template/model.html

#### Message

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 消息 id |
| channel_id | string | 子频道 id |
| guild_id | string | 频道 id |
| content | string | 消息内容 |
| timestamp | ISO8601 timestamp | 消息创建时间 |
| edited_timestamp | ISO8601 timestamp | 消息编辑时间 |
| mention_everyone | bool | 是否是@全员消息 |
| author | User 对象 | 消息创建者 |
| attachments | MessageAttachment 对象数组 | 附件 |
| embeds | MessageEmbed 对象数组 | embed |
| mentions | User 对象数组 | 消息中@的人 |
| member | Member 对象 | 消息创建者的member信息 |
| ark | MessageArk ark消息对象 | ark消息 |
| seq | int | 用于消息间的排序，seq 在同一子频道中按从先到后的顺序递增，不同的子频道之间消息无法排序。(目前只在消息事件中有值， 2022年8月1日 后续废弃) |
| seq_in_channel | string | 子频道消息 seq，用于消息间的排序，seq 在同一子频道中按从先到后的顺序递增，不同的子频道之间消息无法排序 |
| message_reference | MessageReference 对象 | 引用消息对象 |

#### MessageEmbed

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| title | string | 标题 |
| prompt | string | 消息弹窗内容 |
| thumbnail | MessageEmbedThumbnail 对象 | 缩略图 |
| fields | MessageEmbedField 对象数组 | embed 字段数据 |

#### MessageEmbedThumbnail

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| url | string | 图片地址 |

#### MessageEmbedField

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| name | string | 字段名 |

#### MessageAttachment

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| url | string | 下载地址 |

#### MessageArk

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| template_id | int | ark模板id（需要先申请） |
| kv | MessageAkrKv arkkv数组 | kv值列表 |

#### MessageArkKv

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| key | string | key |
| value | string | value |
| obj | MessageArkObj arkobj类型的数组 | ark obj类型的列表 |

#### MessageArkObj

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| obj_kv | MessageArkObjKv objkv类型的数组 | ark objkv列表 |

#### MessageArkObjKv

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| key | string | key |
| value | string | value |

#### MessageReference

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| message_id | string | 需要引用回复的消息 id |
| ignore_get_message_error | bool | 是否忽略获取引用消息详情错误，默认否 |

#### MessageMarkdown

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| template_id | int | markdown 模板 id |
| params | MessageMarkdownParams | markdown 模板模板参数 |
| content | string | 原生 markdown 内容,与 template_id 和 params 参数互斥,参数都传值将报错。 |

#### MessageMarkdownParams

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| key | string | markdown 模版 key |
| values | string 类型的数组 | markdown 模版 key 对应的 values，列表长度大小为 1 代表单 value 值，长度大于1则为列表类型的参数  values 传参数 |

#### MessageDelete

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| message | Message 对象 | 被删除的消息内容 |
| op_user | User 对象 | 执行删除操作的用户 |

#### MessageAudited

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| audit_id | string | 消息审核 id |
| message_id | string | 消息 id，只有审核通过事件才会有值 |
| guild_id | string | 频道 id |
| channel_id | string | 子频道 id |
| audit_time | ISO8601 timestamp | 消息审核时间 |
| create_time | ISO8601 timestamp | 消息创建时间 |
| seq_in_channel | string | 子频道消息 seq，用于消息间的排序，seq 在同一子频道中按从先到后的顺序递增，不同的子频道之间消息无法排序 |

<a id="page-181"></a>

### 表情表态

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/trans/emoji.html

说明

目前表情表态仅支持在频道内使用

#### 机器人发表表情表态

##### 接口

```http
PUT /channels/{channel_id}/messages/{message_id}/reactions/{type}/{id}
```

##### 功能描述

对消息 `message_id` 进行表情表态

##### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| channel_id | string | 子频道ID |
| message_id | string | 消息ID |
| type | int | 表情类型，参考 EmojiType |
| id | string | 表情ID，参考 Emoji 列表 |

##### 返回

成功返回 HTTP 状态码 `204`。

##### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

##### 示例

请求数据包

```http
PUT /channels/1013531/messages/08c095b7ba8ed4abd7e00110cbd83f3841489aa2bd9006/reactions/1/203
```

#### 删除机器人发表的表情表态

##### 接口

```http
DELETE /channels/{channel_id}/messages/{message_id}/reactions/{type}/{id}
```

##### 功能描述

删除自己对消息 `message_id` 的表情表态

##### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| channel_id | string | 子频道ID |
| message_id | string | 消息ID |
| type | int | 表情类型，参考 EmojiType |
| id | string | 表情ID，参考 Emoji 列表 |

##### 返回

成功返回 HTTP 状态码 `204`。

##### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

##### 示例

请求数据包

```http
DELETE /channels/1013531/messages/08c095b7ba8ed4abd7e00110cbd83f3841489aa2bd9006/reactions/1/203
```

#### 获取消息表情表态的用户列表

##### 接口

```http
GET /channels/{channel_id}/messages/{message_id}/reactions/{type}/{id}?cookie={cookie}&limit={limit}
```

##### 功能描述

拉取对消息 `message_id` 指定表情表态的用户列表

##### Path 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| channel_id | string | 子频道ID |
| message_id | string | 消息ID |
| type | int | 表情类型，参考 EmojiType |
| id | string | 表情ID，参考 Emoji 列表 |

##### Query 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| cookie | string | 上次请求返回的cookie，第一次请求无需填写 |
| limit | int | 每次拉取数量，默认20，最多50，只在第一次请求时设置 |

##### 返回

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| users | array | 用户对象，参考 User，会返回 id, username, avatar |
| cookie | string | 分页参数，用于拉取下一页 |
| is_end | bool | 是否已拉取完成到最后一页，true代表完成 |

##### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

##### 示例

请求数据包

```http
GET /channels/1013531/messages/08c095b7ba8ed4abd7e00110cbd83f3841489aa2bd9006/reactions/1/203?cookie=&limit=20
```

返回数据包

```json
{
    "users": [
        {
            "id": "1158788878435714165",
            "username": "频道机器人",
            "avatar": "http://thirdqq.qlogo.cn/g?b=oidb&k=T2qBkyqicopYXA5mn0lBkqA&s=0&t=1635736336"
        }
    ],
    "cookie":"1_2",
    "is_end": false
}
```

#### 事件

##### 用户发表

* **基本概况**

用户对消息进行表情表态时，触发事件通知。

###### MESSAGE_REACTION_ADD (intents GUILD_MESSAGE_REACTIONS)

###### 发送时机

* 用户对消息进行表情表态时

###### MESSAGE_REACTION_REMOVE (intents GUILD_MESSAGE_REACTIONS)

###### 发送时机

* 用户对消息进行取消表情表态时

###### 内容

内容为 [MessageReaction](https://bot.q.qq.com/wiki/develop/api-v2/openapi/reaction/model.html#MessageReaction) 对象

###### 示例

```json
{
  "user_id": "1111222233333",
  "emoji": {
    "id": "277",
    "type": 1
  },
  "channel_id": "12345",
  "guild_id": "11110011112222",
  "target": {
    "id": "2",
    "type": 0
  }
}
```

<a id="page-180"></a>

### 消息按钮

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/trans/msg-btn.html

说明

在 markdown 消息的基础上，支持消息最底部挂载按钮。

#### 发送方式

【申请使用】按钮模版，按钮模版暂时不支持使用变量填充。

```json
{
    "keyboard": {
        "id": "123" // 申请模版后获得
    }
}
```

【内邀开通】自定义按钮

```json
{
    "keyboard": {
        "content": {
            "rows": [
                {"buttons": [{button}, {button}, {button}, {button}, {button}]},
                {"buttons": [{button}, {button}, {button}, {button}, {button}]},
                {"buttons": [{button}, {button}, {button}, {button}, {button}]},
                {"buttons": [{button}, {button}, {button}, {button}, {button}]},
                {"buttons": [{button}, {button}, {button}, {button}, {button}]},
            ] // 自定义按钮内容，最多可以发送5行按钮，每一行最多5个按钮。
        }
    }
}
```

#### 数据结构与协议

消息发送接口 keyboard 字段值是一个 Json Object {}，rows 数组的每个元素表示每一行按钮

每个 button 是一个 Json Object，具体字段如下：

| 属性 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| id | string | 否 | 按钮ID：在一个keyboard消息内设置唯一 |
| render_data.label | string | 是 | 按钮上的文字 |
| render_data.visited_label | string | 是 | 点击后按钮的上文字 |
| render_data.style | int | 是 | 按钮样式：0 灰色线框，1 蓝色线框 |
| action.type | int | 是 | 设置 0 跳转按钮：http 或 小程序 客户端识别 scheme，设置 1 回调按钮：回调后台接口, data 传给后台，设置 2 指令按钮：自动在输入框插入 @bot data |
| action.permission.type | int | 是 | 0 指定用户可操作，1 仅管理者可操作，2 所有人可操作，3 指定身份组可操作（仅频道可用） |
| action.permission.specify_user_ids | array | 否 | 有权限的用户 id 的列表 |
| action.permission.specify_role_ids | array | 否 | 有权限的身份组 id 的列表（仅频道可用） |
| action.data | string | 是 | 操作相关的数据 |
| action.reply | bool | 否 | 指令按钮可用，指令是否带引用回复本消息，默认 false。支持版本 8983 |
| action.enter | bool | 否 | 指令按钮可用，点击按钮后直接自动发送 data，默认 false。支持版本 8983 |
| action.anchor | int | 否 | 本字段仅在指令按钮下有效，设置后后会忽略 action.enter 配置。 设置为 1 时，点击按钮自动唤起启手Q选图器，其他值暂无效果。 （仅支持手机端版本 8983+ 的单聊场景，桌面端不支持） |
| action.click_limit | int | 否 | 【已弃用】可操作点击的次数，默认不限 |
| action.at_bot_show_channel_list | bool | 否 | 【已弃用】指令按钮可用，弹出子频道选择器，默认 false |
| action.unsupport_tips | string | 是 | 客户端不支持本action的时候，弹出的toast文案 |

示例

```json
{
  "rows": [
    {
      "buttons": [
        {
          "id": "1",
          "render_data": {
            "label": "⬅️上一页",
            "visited_label": "⬅️上一页"
          },
          "action": {
            "type": 1,
            "permission": {
              "type": 1,
              "specify_role_ids": [
                "1",
                "2",
                "3"
              ]
            },
            "click_limit": 10,
            "unsupport_tips": "兼容文本",
            "data": "data",
            "at_bot_show_channel_list": true
          }
        },
        {
          "id": "2",
          "render_data": {
            "label": "➡️下一页",
            "visited_label": "➡️下一页"
          },
          "action": {
            "type": 1,
            "permission": {
              "type": 1,
              "specify_role_ids": [
                "1",
                "2",
                "3"
              ]
            },
            "click_limit": 10,
            "unsupport_tips": "兼容文本",
            "data": "data",
            "at_bot_show_channel_list": true
          }
        }
      ]
    },
    {
      "buttons": [
        {
          "id": "3",
          "render_data": {
            "label": "📅 打卡（5）",
            "visited_label": "📅 打卡（5）"
          },
          "action": {
            "type": 1,
            "permission": {
              "type": 1,
              "specify_role_ids": [
                "1",
                "2",
                "3"
              ]
            },
            "click_limit": 10,
            "unsupport_tips": "兼容文本",
            "data": "data",
            "at_bot_show_channel_list": true
          }
        }
      ]
    }
  ]
}
```

#### 相关事件与接口

用户点击回调按钮会触发 `INTERACTION_CREATE` 事件，机器人收到事件后需调用 `PUT /interactions/{interaction_id}` 进行回应，否则客户端会一直处于 loading 状态直到超时。

* 事件详情：[INTERACTION_CREATE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/interaction_create.html)
* 回应接口：[PUT /interactions/{interaction_id}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/interactions_interaction_id.put.html)

<a id="page-185"></a>

### 文本交互

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/trans/text-chain.html

说明

QQBot 提供文本消息的交互能力，当开发者使用指定的格式发送消息，用户即可在消息体上进行点击交互操作，例如@某人，跳转链接等。

#### 使用 @ 能力

嵌入文本使用格式：

* @用户：`<qqbot-at-user id="" />`
* @全部成员：`<qqbot-at-everyone />`

协议：`<@userid>`、`@everyone` 即将弃用，请使用上述最新格式。

##### 群聊

| 能力 | 嵌入文本使用格式 | 客户端展示 | 支持的消息类型 | 使用条件与限制 |
| --- | --- | --- | --- | --- |
| @用户 | &lt;qqbot-at-user id="" /&gt; | @用户 标签 | markdown 消息 | id 填被 @ 群成员的 member_openid |
| @全部成员 | &lt;qqbot-at-everyone /&gt; | @全部成员 标签 | 文本消息、markdown 消息 | 机器人需为该群 管理员，且 每个群每天仅可发送 1 次 （自然日） |

##### 文字子频道

| 能力 | 嵌入文本使用格式 | 客户端展示 | 支持的消息类型 | 使用条件与限制 |
| --- | --- | --- | --- | --- |
| @用户 | &lt;qqbot-at-user id="" /&gt; | @用户 标签 | 文本消息、图文消息、markdown 消息 | id 填被 @ 用户的 user_openid |
| @全部成员 | &lt;qqbot-at-everyone /&gt; | @全部成员 标签 | 文本消息、图文消息、markdown 消息 | 机器人需拥有发送 @全部成员 消息的权限 |

#### 指令操作

目前仅在 markdown 支持。

**1\. 回车指令格式（点击后，文本直接发送）**

嵌入文本使用格式：

`<qqbot-cmd-enter text="xxx" />`

客户端展示为： /回车指令 用户可点击的标签，群聊和文字子频道不支持该能力。

* `text` 用户点击后直接发送的文本，参数必填，最大限制 100 字符，传值时需要 urlencode。

**2\. 参数指令格式（点击后，文本插入输入框，用户自行编辑发送）**

嵌入文本使用格式：

`<qqbot-cmd-input text="xxx" show="xxx" reference="false" />`

客户端展示为： /参数指令 用户可点击的标签

* `text` 用户点击后插入输入框的文本，参数必填，最大限制 100 字符，传值时需要 urlencode。
* `show` 用户在消息内看到的文本，参数选填，默认取 text 值，最大限制 100 字符，传值时需要 urlencode。
* `reference` 插入输入框时是否带消息原文回复引用，参数选填，默认为 `false`，填入 `true` 时则带引用回复到输入框中。

#### 跳转子频道

仅频道可用。

嵌入文本使用格式：`<#channel_id>`

客户端展示为： #XXX文字子频道 标签，点击可以跳转至子频道，仅支持当前频道内的子频道。

#### 表情

仅频道可用，解析为系统表情。 具体表情id参考 [Emoji 列表](https://bot.q.qq.com/wiki/develop/api-v2/openapi/emoji/model.html#Emoji 列表)。

嵌入文本使用格式：`<emoji:id>`

* 仅支持 `type = 1` 的系统表情。
* `type = 2` 的 emoji 表情直接按字符串填写即可。

<a id="page-184"></a>

### 结构化卡片消息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/type/ark.html

说明

达到准入条件的开发者，向平台运营申请后获得权限。

#### 发送方式

选择合适的 结构化卡片消息（ARK） 模板，将模板变量以 key-value 对填充后发送。每个模板定义了自己的变量（`#XXX#`），变量类型可以是字符串、数组、URL 等。

##### 数据结构

消息发送接口中 `ark` 字段的结构：

| 属性 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| template_id | int | 是 | 模板 ID，可选 23 / 24 / 37 |
| kv | kv 数组 | 是 | [{key: "#变量#", value: "填充值"}]，模板变量与填充值的映射 |

当变量类型为数组时，kv 元素使用 `obj` 嵌套数组结构：

```json
{
  "key": "#LIST#",
  "obj": [
    {
      "obj_kv": [
        { "key": "desc", "value": "文本" },
        { "key": "link", "value": "https://..." }
      ]
    }
  ]
}
```

##### 请求示例

```json
{
  "ark": {
    "template_id": 23,
    "kv": [
      { "key": "#DESC#", "value": "机器人订阅消息" },
      { "key": "#PROMPT#", "value": "XX机器人" },
      { "key": "#TITLE#", "value": "XX机器人消息" },
      { "key": "#META_URL#", "value": "http://domain.com/" },
      {
        "key": "#META_LIST#",
        "obj": [
          {
            "obj_kv": [
              { "key": "name", "value": "aaa" },
              { "key": "age", "value": "3" }
            ]
          },
          {
            "obj_kv": [
              { "key": "name", "value": "bbb" },
              { "key": "age", "value": "4" }
            ]
          }
        ]
      }
    ]
  }
}
```

#### 模板 23 — 链接+文本列表

![23](https://qq-ai.cdn-go.cn/web/bot-docs/-/v1.46.0/assets/img/23.dcdba41f.png)

模板 id = 23。

##### 模板格式

```json
{
  "app": "com.tencent.channel.robot",
  "view": "albumAddPic",
  "ver": "0.0.0.1",
  "desc": "#DESC#",
  "prompt": "[QQ小程序]#PROMPT#",
  "meta": {
    "detail": {
      "list": "#LIST#"
    }
  }
}
```

##### 字段说明

| 变量 | 类型 | 描述 |
| --- | --- | --- |
| #DESC# | string | 描述 |
| #PROMPT# | string | 提示消息 |
| #LIST# | array | 文本列表，每个元素为 {desc, link} |

**#LIST# 元素结构**：

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| desc | string | 文本内容 |
| link | string | 跳转链接（需提前报备），不填则仅显示文本 |

##### 请求示例

```json
{
  "ark": {
    "template_id": 23,
    "kv": [
      { "key": "#DESC#", "value": "descaaaaaa" },
      { "key": "#PROMPT#", "value": "promptaaaa" },
      {
        "key": "#LIST#",
        "obj": [
          { "obj_kv": [{ "key": "desc", "value": "需求标题：UI问题解决" }] },
          { "obj_kv": [{ "key": "desc", "value": "当前状态\"体验中\"点击下列动作直接扭转状态到：" }] },
          {
            "obj_kv": [
              { "key": "desc", "value": "已评审" },
              { "key": "link", "value": "https://qun.qq.com" }
            ]
          },
          {
            "obj_kv": [
              { "key": "desc", "value": "已排期" },
              { "key": "link", "value": "https://qun.qq.com" }
            ]
          },
          {
            "obj_kv": [
              { "key": "desc", "value": "开发中" },
              { "key": "link", "value": "https://qun.qq.com" }
            ]
          },
          {
            "obj_kv": [
              { "key": "desc", "value": "增量测试中" },
              { "key": "link", "value": "https://qun.qq.com" }
            ]
          },
          { "obj_kv": [{ "key": "desc", "value": "请关注" }] }
        ]
      }
    ]
  }
}
```

#### 模板 24 — 文本+缩略图

![24](https://qq-ai.cdn-go.cn/web/bot-docs/-/v1.46.0/assets/img/24.4656049a.png)

模板 id = 24。

##### 模板格式

```json
{
  "app": "com.tencent.channelrobot.smallpic",
  "view": "albumAddPic",
  "ver": "0.0.0.1",
  "desc": "#DESC#",
  "prompt": "[QQ小程序]#PROMPT#",
  "meta": {
    "detail": {
      "title": "#TITLE#",
      "desc": "#METADESC#",
      "img": "#IMG#",
      "link": "#LINK#",
      "subTitle": "#SUBTITLE#"
    }
  }
}
```

##### 字段说明

| 变量 | 类型 | 描述 |
| --- | --- | --- |
| #DESC# | string | 描述 |
| #PROMPT# | string | 提示文本 |
| #TITLE# | string | 标题 |
| #METADESC# | string | 详情描述 |
| #IMG# | string | 图片链接 |
| #LINK# | string | 跳转链接 |
| #SUBTITLE# | string | 来源 |

##### 请求示例

```json
{
  "ark": {
    "template_id": 24,
    "kv": [
      { "key": "#DESC#", "value": "..." },
      { "key": "#PROMPT#", "value": "通知信息" },
      { "key": "#TITLE#", "value": "标题" },
      { "key": "#METADESC#", "value": "Meta描述" },
      { "key": "#IMG#", "value": "https://pub.idqqimg.com/pc/misc/files/20190820/2f4e70ae3355ece23d161cf5334d4fc1jzjfmtep.png" },
      { "key": "#LINK#", "value": "https://qq.com" },
      { "key": "#SUBTITLE#", "value": "子标题" }
    ]
  }
}
```

#### 模板 37 — 大图

![37](https://qq-ai.cdn-go.cn/web/bot-docs/-/v1.46.0/assets/img/37.2955062b.png)

模板 id = 37。

##### 模板格式

```json
{
  "app": "com.tencent.imagetextbot",
  "view": "index",
  "ver": "1.0.0.11",
  "prompt": "#PROMPT#",
  "meta": {
    "robot": {
      "title": "#METATITLE#",
      "subtitle": "#METASUBTITLE#",
      "cover": "#METACOVER#",
      "jump_url": "#METAURL#"
    }
  }
}
```

##### 字段说明

| 变量 | 类型 | 描述 |
| --- | --- | --- |
| #PROMPT# | string | 提示消息 |
| #METATITLE# | string | 标题 |
| #METASUBTITLE# | string | 子标题 |
| #METACOVER# | string | 大图，尺寸 975×540 |
| #METAURL# | string | 跳转链接 |

##### 请求示例

```json
{
  "ark": {
    "template_id": 37,
    "kv": [
      { "key": "#PROMPT#", "value": "通知提醒" },
      { "key": "#METATITLE#", "value": "标题" },
      { "key": "#METASUBTITLE#", "value": "子标题" },
      { "key": "#METACOVER#", "value": "https://vfiles.gtimg.cn/vupload/20211029/bf0ed01635493790634.jpg" },
      { "key": "#METAURL#", "value": "https://qq.com" }
    ]
  }
}
```

<a id="page-186"></a>

### Embed 消息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/type/embed.html

|  | 单聊 | 群聊 | 文字子频道 | 频道私信 |
| --- | --- | --- | --- | --- |
| 机器人接收 | - | - | - | - |
| 机器人发送 | 不支持 | 不支持 | 支持 | 支持 |

#### 样式

![embed](https://qq-ai.cdn-go.cn/web/bot-docs/-/v1.46.0/assets/img/message-embed.18d8bc6d.jpg)

#### 数据结构与协议

##### Content-Type

```http
application/json
```

##### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| embed | MessageEmbed | embed 消息详情 |

* 其中 embed.thumbnail 为选填，没有缩略图的可以不填。
* embed.fields.name 为文本。

##### 返回

返回[Message](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/template/model.html#message)对象。

##### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

##### 示例

请求数据包

```json
{
  "embed": {
    "title": "标题",
    "prompt": "消息通知",
    "thumbnail": {
      "url": "xxxxxx"
    },
    "fields": [
      {
        "name": "当前等级：黄金"
      },
      {
        "name": "之前等级：白银"
      },
      {
        "name": "😁继续努力"
      }
    ]
  }
}
```

返回包

```json
{
  "id": "xxxxxx",
  "channel_id": "xxxxxx",
  "guild_id": "xxxxxx",
  "timestamp": "2021-12-07T15:24:54+08:00",
  "tts": false,
  "mention_everyone": false,
  "author": {
    "id": "xxxxxx",
    "username": "abc",
    "avatar": "",
    "bot": true
  },
  "embeds": [
    {
      "title": "标题",
      "prompt": "xxxx",
      "description": "",
      "thumbnail": {
        "url": "xxxxxx"
      },
      "fields": [
        {
          "name": "当前等级：黄金"
        },
        {
          "name": "之前等级：白银"
        },
        {
          "name": "😁继续努力"
        }
      ]
    }
  ],
  "pinned": false,
  "type": 0,
  "flags": 0
}
```

<a id="page-189"></a>

### Markdown 消息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/type/markdown.html

2026/04/23 能力更新说明

单聊场景、群聊场景自定义 Markdown 消息能力已开放到所有机器人均可使用，无需单独申请 Markdown 模版，频道场景目前需要内邀开通。

#### 支持格式

##### 标题

```text
# 一号标题
## 二号标题
正文
```

##### 文字样式

```text
**加粗**
__下划线加粗__
_斜体_
*星号斜体*
***加粗斜体***
~~删除线~~
```

##### 链接

```text
欢迎来到：[🔗腾讯网](https://www.qq.com)
文档可以访问<https://doc.qq.com>
```

##### 图片

对于 markdown 消息内的图片资源，请使用可在公网访问的资源 url，开放平台会下载转存该资源。

```text
![text #208px #320px](https://resource5-1255303497.cos.ap-guangzhou.myqcloud.com/abcmouse_word_watch/markdown/building.png)
```

图片上传

若图片没有可公网访问的 URL，可以先将图片上传到平台，获取 `qqbot-media://` 引用后在 Markdown 中直接引用，无需依赖网络资源，详见 [素材管理](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/material-management.html)（消息类型 > 素材管理）。

##### 有序列表

```text
# 有序列表
1. 新人降落桃源岛的欢迎仪式
2. 阳光准则助力建设有温度的频道
3. 岛民分享吹水纳凉
```

##### 无序列表

```text
# 无序列表
- 新人降落桃源岛的欢迎仪式
- 阳光准则助力建设有温度的频道
- 岛民分享吹水纳凉
```

##### 列表嵌套

```text
# 有序列表标题
1. 嵌套一层
    - 列表前是普通文本，则需要在列表前用空行隔开，否则无法识别
    - 如果是段落标签比如标题，则无需用空行隔开
2. 嵌套二层
    1. 我是有序列表，二级列表前面需要空4个空格
    2. 无序列表和有序列表可以相互嵌套，但是不建议无限制嵌套。
```

##### 块引用

```text
> 青青子衿，悠悠我心，但为君故，沉吟至今
> 四月维夏，六月徂暑。先祖匪人，胡宁忍予
> 秋日凄凄，百卉具腓。乱离瘼矣，爰其适归？
诗经《小雅》
```

##### 水平分割线

```text
这是段落1
***
这是段落2
```

##### 换多行

```text
第一行

第二行

\u200B
\u200B
第三行
```

#### 发送方式

自定义 markdown 消息使用示例：

```json
{
  "markdown": {
    "content": "# 标题 \n## 简介很开心 \n内容[🔗腾讯](https://www.qq.com)"
  }
}
```

markdown 模版消息的使用示例：

```text
// 模版例子

#{{.title}}

![img#618px #249px]({{.image}})

*{{.para1}}
*{{.para2}}

## {{.desc}}

{{.content}}[{{.link_introduction}}]({{.link}})

// 发送case
{
	"markdown": {
		"custom_template_id": "101993071_1658748972",
		"params": [{
				"key": "title",
				"values": ["标题"]
			},
			{
				"key": "image",
				"values": [
					"https://resource5-1255303497.cos.ap-guangzhou.myqcloud.com/abcmouse_word_watch/other/mkd_img.png"
				]
			},
			{
				"key": "para1",
				"values": ["段落1"]
			},
			{
				"key": "para2",
				"values": ["段落2"]
			},
			{
				"key": "desc",
				"values": ["简介"]
			},
			{
				"key": "content",
				"values": ["在这个子频道非常开心"]
			},
			{
				"key": "link_introduction",
				"values": ["链接介绍"]
			},
			{
				"key": "link",
				"values": ["https://www.qq.com"]
			}
		]
	}
}
```

#### 数据结构与协议

消息发送 markdown 字段值是一个 json object，具体字段如下：

| 属性 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| content | string | 否 | 自定义 markdown 文本内容 |
| custom_template_id | string | 否 | markdown 模版id，申请模版后获得 |
| params | Array | 否 | {key: xxx, values: xxx}，模版内变量与填充值的kv映射 |

<a id="sec-4"></a>

## 五、群聊管理与群消息

<a id="page-171"></a>

### 群组模块

> 该页面为分组/索引页，无独立正文内容。

原链接：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/group/

<a id="page-175"></a>

### 群管理

> 该页面为分组/索引页，无独立正文内容。

原链接：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/group/manage/

<a id="sec-5"></a>

## 六、频道（子频道）接口

<a id="page-101"></a>

### 频道模块（server-inter/channel/）

> 该页面为分组/索引页，无独立正文内容。

原链接：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/

<a id="page-102"></a>

### 频道模块（server-inter/channel/api_permissions/）

> 该页面为分组/索引页，无独立正文内容。

原链接：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/api_permissions/

<a id="page-108"></a>

### 频道模块（server-inter/channel/content/）

> 该页面为分组/索引页，无独立正文内容。

原链接：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/

<a id="page-138"></a>

### 频道模块（server-inter/channel/manage/）

> 该页面为分组/索引页，无独立正文内容。

原链接：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/manage/

<a id="page-142"></a>

### 频道模块（server-inter/channel/miniapp/）

> 该页面为分组/索引页，无独立正文内容。

原链接：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/miniapp/

<a id="page-145"></a>

### 频道模块（server-inter/channel/role-group/）

> 该页面为分组/索引页，无独立正文内容。

原链接：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/

<a id="page-158"></a>

### 频道模块（server-inter/channel/role/）

> 该页面为分组/索引页，无独立正文内容。

原链接：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/

<a id="page-166"></a>

### 频道模块（server-inter/channel/speak/）

> 该页面为分组/索引页，无独立正文内容。

原链接：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/speak/

<a id="page-103"></a>

### 获取机器人在频道可用权限列表

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/api_permissions/get_guild_api_permission.html

#### 接口

```http
GET /guilds/{guild_id}/api_permission
```

#### 功能描述

用于获取机器人在频道 `guild_id` 内可以使用的权限列表。

#### Content-Type

```http
application/json
```

#### 返回

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| apis | APIPermission 对象数组 | 机器人可用权限列表 |

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

响应数据包

```json
{
  "apis": [
    {
      "path": "/guilds/{guild_id}/members/{user_id}",
      "method": "GET",
      "desc": "获取当前频道成员信息",
      "auth_status": 0
    },
    {
      "path": "/channels/{channel_id}/messages",
      "method": "POST",
      "desc": "创建消息",
      "auth_status": 1
    }
  ]
}
```

<a id="page-105"></a>

### 接口权限对象

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/api_permissions/model.html

#### 接口权限对象 (APIPermission)

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| path | string | API 接口名，例如 /guilds/{guild_id}/members/{user_id} |
| method | string | 请求方法，例如 GET |
| desc | string | API 接口名称，例如 获取频道信 |
| auth_status | int | 授权状态，auth_stats 为 1 时已授权 |

#### 接口权限需求对象（APIPermissionDemand）

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| guild_id | string | 申请接口权限的频道 id |
| channel_id | string | 接口权限需求授权链接发送的子频道 id |
| api_identify | APIPermissionDemandIdentify | 权限接口唯一标识 |
| title | string | 接口权限链接中的接口权限描述信息 |
| desc | string | 接口权限链接中的机器人可使用功能的描述信息 |

#### 接口权限需求标识对象（APIPermissionDemandIdentify）

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| path | string | API 接口名，例如 /guilds/{guild_id}/members/{user_id} |
| method | string | 请求方法，例如 GET |

<a id="page-104"></a>

### 发送机器人在频道接口权限的授权链接

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/api_permissions/post_api_permission_demand.html

#### 接口

```http
POST /guilds/{guild_id}/api_permission/demand
```

#### 功能描述

用于创建 API 接口权限授权链接，该链接指向`guild_id`对应的频道。

* 每天只能在一个频道内发 `3` 条（默认值）频道权限授权链接。

#### 示例图

![创建频道API接口权限授权](https://qq-ai.cdn-go.cn/web/bot-docs/-/v1.46.0/assets/img/post_api_permission_demand.0e7274cb.png)

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| channel_id | string | 授权链接发送的子频道 id |
| api_identify | APIPermissionDemandIdentify 对象 | api 权限需求标识对象 |
| desc | string | 机器人申请对应的 API 接口权限后可以使用功能的描述 |

#### 返回

返回[APIPermissionDemand](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/api_permissions/model.html#APIPermissionDemand) 对象。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```json
{
  "channel_id": "123456",
  "api_identify": {
    "path": "/guilds/{guild_id}",
    "method": "GET"
  },
  "desc": "显示频道信息"
}
```

响应数据包

```json
{
  "guild_id": "xxxxxx",
  "channel_id": "123456",
  "api_identify": {
    "path": "/guilds/{guild_id}",
    "method": "GET"
  },
  "title": "王者机器人申请授权频道信息接口权限",
  "desc": "申请权限后才能正常使用机器人显示频道信息功能"
}
```

<a id="page-107"></a>

### 删除子频道公告（2022年3月15日后废弃）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/announces/delete_channel_announces.html

#### 接口

```http
DELETE /channels/{channel_id}/announces/{message_id}
```

#### 功能描述

用于删除子频道 `channel_id` 下指定 `message_id` 的子频道公告（）。

* **此接口在 APP`v8.8.65` 后不保证完全兼容并且2022年3月15日后会废弃，如需此功能请使用 [删除精华消息](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/pins/delete_pins_message.html)**
* `message_id` 有值时，会校验 `message_id` 合法性，若不校验校验 `message_id`，请将 `message_id` 设置为 `all`。

#### Content-Type

```http
application/json
```

#### 返回

成功返回 HTTP 状态码 `204`。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```text
DELETE /channels/123456/announces/112233
```

<a id="page-106"></a>

### 删除频道公告【已下线】

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/announces/delete_guild_announces.html

注意

该接口已下线，以下接口说明仅作历史资料保留，不再适用于当前的接入与调用。

#### 接口

```http
DELETE /guilds/{guild_id}/announces/{message_id}
```

#### 功能描述

用于删除频道 `guild_id` 下指定 `message_id` 的全局公告。

* `message_id` 有值时，会校验 `message_id` 合法性，若不校验校验 `message_id`，请将 `message_id` 设置为 `all`。

#### Content-Type

```http
application/json
```

#### 返回

成功返回 HTTP 状态码 `204`。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```text
DELETE /guilds/123456/announces/112233
```

<a id="page-109"></a>

### 公告对象(Announces)

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/announces/model.html

#### Announces

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| guild_id | string | 频道 id |
| channel_id | string | 子频道 id |
| message_id | string | 消息 id |
| announces_type | uint32 | 公告类别 0:成员公告 1:欢迎公告，默认成员公告 |
| recommend_channels | RecommendChannel 数组 | 推荐子频道详情列表 |

#### RecommendChannel

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| channel_id | string | 子频道 id |
| introduce | string | 推荐语 |

<a id="page-113"></a>

### 创建子频道公告（2022年3月15日后废弃）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/announces/post_channel_announces.html

#### 接口

```http
POST /channels/{channel_id}/announces
```

#### 功能描述

用于将子频道 `channel_id` 内的某条消息设置为子频道公告。

* **此接口在 APP`v8.8.65` 后不保证完全兼容并且2022年3月15日后会废弃，如需此功能请使用 [添加精华消息](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/pins/put_pins_message.html)**

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| message_id | string | 消息 id |

#### 返回

返回[Announces](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/announces/model.html#Announces) 对象。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```json
{
  "message_id": "xxxxxx"
}
```

响应数据包

```json
{
  "guild_id": "xxxxxx",
  "channel_id": "xxxxxx",
  "message_id": "xxxxxx"
}
```

<a id="page-110"></a>

### 创建频道公告【已下线】

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/announces/post_guild_announces.html

注意

该接口已下线，以下接口说明仅作历史资料保留，不再适用于当前的接入与调用。

#### 接口

```http
POST /guilds/{guild_id}/announces
```

#### 功能描述

用于创建频道全局公告，公告类型分为 **消息类型的频道公告** 和 **推荐子频道类型的频道公告**。

* 当请求参数 `message_id` 有值时，优先创建消息类型的频道公告， 消息类型的频道公告只能创建成员公告类型的频道公告。
* 创建推荐子频道类型的频道全局公告请将 `message_id` 设置为空，并设置对应的 `announces_type` 和 `recommend_channels` 请求参数，会一次全部替换推荐子频道公司。
* 推荐子频道和消息类型全局公告不能同时存在，会互相顶替设置。
* 同频道内推荐子频道最多只能创建 `3` 条。
* 只有子频道权限为全体成员可见才可设置为推荐子频道。
* 删除推荐子频道类型的频道公告请使用 [删除频道公告](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/announces/delete_guild_announces.html),并将 `message_id` 设置为 `all`。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| message_id | string | 选填，消息 id，message_id 有值则优选将某条消息设置为成员公告 |
| channel_id | string | 选填，子频道 id，message_id 有值则为必填。 |
| announces_type | uint32 | 选填，公告类别 0:成员公告，1:欢迎公告，默认为成员公告 |
| recommend_channels | RecommendChannel 数组 | 选填，推荐子频道列表，会一次全部替换推荐子频道列表 |

#### 返回

返回[Announces](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/announces/model.html#Announces) 对象。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

创建频道公告请求数据包

```json
{
  "channel_id": "123456",
  "message_id": "xxxxxx"
}
```

创建频道公告响应数据包

```json
{
  "guild_id": "xxxxxx",
  "channel_id": "123456",
  "message_id": "xxxxxx",
  "announces_type": 0,
  "recommend_channels":[]
}
```

创建推荐子频道类型的频道公告请求数据包

```json
{
 "announces_type": 1,
 "recommend_channels": [{
  "channel_id": "xxxx",
  "introduce": "推荐语"
 }, {
  "channel_id": "xxxx",
  "introduce": "推荐语"
 }]
}
```

创建推荐子频道类型的频道公告响应数据包

```json
{
	"guild_id": "xxxxxx",
	"channel_id": "xxxxx",
    "message_id": "",
	"announces_type": 1,
	"recommend_channels": [{
		"channel_id": "xxxx",
		"introduce": "推荐语"
	}, {
		"channel_id": "xxxx",
		"introduce": "推荐语"
	}]
}
```

<a id="page-112"></a>

### 音频控制

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/audio/audio_control.html

#### 接口

```http
POST /channels/{channel_id}/audio
```

#### 功能描述

用于控制子频道 `channel_id` 下的音频。

* 音频接口：仅限**音频类机器人** 才能使用，后续会根据机器人类型自动开通接口权限，现如需调用，需联系平台申请权限。

#### Content-Type

```http
application/json
```

#### 参数

参照 [AudioControl](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/audio/model.html#audiocontrol)。

#### 返回

成功返回空对象。

```json
{}
```

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```json
{
  "audio_url": "http:/xxxxx.mp3",
  "text": "xxx",
  "status": 0
}
```

响应数据包

```json
{}
```

<a id="page-111"></a>

### 机器人下麦

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/audio/delete_mic.html

#### 接口

```http
DELETE /channels/{channel_id}/mic
```

#### 功能描述

机器人在 `channel_id` 对应的语音子频道下麦。

音频接口：仅限音频类机器人才能使用，后续会根据机器人类型自动开通接口权限，现如需调用，需联系平台申请权限。

#### Content-Type

```http
application/json
```

#### 参数

url参数：channel_id

#### 返回

成功返回空对象。

```json
{}
```

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```json
{}
```

响应数据包

```json
{}
```

<a id="page-114"></a>

### 语音对象

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/audio/model.html

#### AudioControl

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| audio_url | string | 音频数据的url status为0时传 |
| text | string | 状态文本（比如：简单爱-周杰伦），可选，status为0时传，其他操作不传 |
| status | STATUS | 播放状态，参考 STATUS |

#### STATUS

| 字段名 | 值 | 描述 |
| --- | --- | --- |
| START | 0 | 开始播放操作 |
| PAUSE | 1 | 暂停播放操作 |
| RESUME | 2 | 继续播放操作 |
| STOP | 3 | 停止播放操作 |

#### AudioAction

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| guild_id | string | 频道id |
| channel_id | string | 子频道id |
| audio_url | string | 音频数据的url status为0时传 |
| text | string | 状态文本（比如：简单爱-周杰伦），可选，status为0时传，其他操作不传 |

<a id="page-115"></a>

### 机器人上麦

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/audio/put_mic.html

#### 接口

```http
PUT /channels/{channel_id}/mic
```

#### 功能描述

机器人在 `channel_id` 对应的语音子频道上麦。

音频接口：仅限音频类机器人才能使用，后续会根据机器人类型自动开通接口权限，现如需调用，需联系平台申请权限。

#### Content-Type

```http
application/json
```

#### 参数

url参数：channel_id

#### 返回

成功返回空对象。

```json
{}
```

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```json
{}
```

响应数据包

```json
{}
```

<a id="page-116"></a>

### 删除帖子

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/delete_thread.html

#### 接口

```http
DELETE /channels/{channel_id}/threads/{thread_id}
```

#### 功能描述

* 该接口用于删除指定子频道下的某个帖子。

注意

* 公域机器人暂不支持申请，仅私域机器人可用，选择私域机器人后默认开通。
* 注意: 开通后需要先将机器人从频道移除，然后重新添加，方可生效。

#### Content-Type

```http
application/json
```

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 返回

HTTP 状态码 `204`

<a id="page-120"></a>

### 论坛事件对象(ForumEvent)

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/forum.html

#### FORUM_EVENT（intents FORUM_EVENT）

#### 发送时机

* 用户在话题子频道内发帖、评论、回复评论时产生该事件

#### 主题事件

* FORUM_THREAD_CREATE
* FORUM_THREAD_UPDATE
* FORUM_THREAD_DELETE

事件内容为 [Thread](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/model.html#Thread) 对象

#### 示例

```json
{
  "guild_id": 47129941624960822,
  "channel_id": 1661124,
  "author_id": 144115218182563108,
  "thread_info": {
    "thread_id": "B_7c02cb615f8904001441152181825631080X60",
    "title": [{
      "type": 1,
      "text_info": {
        "text": "Test"
      }
    }],
    "content": [{
      "type": 1,
      "text_info": {
        "text": "tencent "
      }
    }, {
      "type": 5,
      "channel_info": {
        "channel_id": 1505272,
        "channel_name": "#隐私子频道"
      }
    }, {
      "type": 1,
      "text_info": {
        "text": " "
      }
    }, {
      "type": 3,
      "url_info": {
        "url": "https://apple.com",
        "display_text": "Apple"
      }
    }, {
      "type": 1,
      "text_info": {
        "text": ""
      }
    }],
    "date_time": "2021-12-30T15:17:34+08:00"
  }
}
```

#### 帖子事件

* FORUM_POST_CREATE
* FORUM_POST_DELETE

事件内容为 [Post](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/model.html#Post) 对象

#### 示例

```json
{
  "guild_id": "47129941624960822",
  "channel_id": "1661124",
  "author_id": "144115218182563108",
  "post_info": {
    "thread_id": "B_6d02bb61e45b0d001441152181867088220X60",
    "post_id": "c_1500cb611f950a001441152181825631080X60",
    "content": [{
      "type": 1,
      "text_info": {
        "text": "test"
      }
    }, {
      "type": 4,
      "emoji_info": {
        "id": 109,
        "type": "1"
      }
    }, {
      "type": 1,
      "text_info": {
        "text": "111"
      }
    }, {
      "type": 4,
      "emoji_info": {
        "id": 13,
        "type": "1"
      }
    }],
    "date_time": "2021-12-30T15:17:34+08:00"
  }
}
```

#### 回复事件

* FORUM_REPLY_CREATE
* FORUM_REPLY_DELETE

事件内容为 [Reply](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/model.html#Reply) 对象

#### 示例

```json
{
  "guild_id": 47129941624960822,
  "channel_id": 1661124,
  "author_id": 144115218182563108,
  "reply_info": {
    "thread_id": "B_8914b26116bb03001441152181867088220X60",
    "post_id": "c_39bab261d2b907001441152181867088220X60",
    "reply_id": "r_e701cb6128dc0b001441152181825631080X60",
    "content": [{
      "type": 1,
      "text_info": {
        "text": "Apple"
      }
    }],
    "date_time": "2021-12-30T15:17:34+08:00"
  }
}
```

#### 帖子审核事件

* FORUM_PUBLISH_AUDIT_RESULT

事件内容为 [AuditResult](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/model.html#AuditResult) 对象

```json
{
  "guild_id": 47129941624960822,
  "channel_id": 1661124,
  "author_id": 144115218182563108,
  "type": 1,
  "result":0,
  "err_msg": "",
  "thread_id": "B_8914b26116bb03001441152181867088220X60",
  "post_id": "c_39bab261d2b907001441152181867088220X60",
  "reply_id": "r_e701cb6128dc0b001441152181825631080X60"
}
```

<a id="page-117"></a>

### 获取帖子详情

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/get_thread.html

#### 接口

```http
GET /channels/{channel_id}/threads/{thread_id}
```

#### 功能描述

* 该接口用于获取子频道下的帖子详情。

注意

* 公域机器人暂不支持申请，仅私域机器人可用，选择私域机器人后默认开通。
* 注意: 开通后需要先将机器人从频道移除，然后重新添加，方可生效。

#### Content-Type

```http
application/json
```

#### 返回

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| thread | ThreadInfo | 帖子详情对象（返回值里面的content字段，可参照 RichText 结构） |

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

```json
{
  "thread":{
    "guild_id":"75827011639035987",
    "channel_id":"2324603",
    "author_id":"144115218680332809",
    "thread_info":{
      "thread_id":"B_79051362477c03001441152186803328090X60-1645413753",
      "title":"帖子标题",
      "content":"{\"paragraphs\":[{\"elems\":[{\"text\":{\"text\":\"发送消息 | QQ机器人文档\"},\"type\":1}],\"props\":{}},{\"elems\":[{\"text\":{\"text\":\"• 主动消息：发送消息时，未填充msg_id 字段的消息。\"},\"type\":1}],\"props\":{}}]}",
      "date_time":"2022-02-21T11:22:33+08:00"
    }
  }
}
```

<a id="page-118"></a>

### 获取帖子列表

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/get_threads_list.html

#### 接口

```http
GET /channels/{channel_id}/threads
```

#### 功能描述

* 该接口用于获取子频道下的帖子列表。

注意

* 公域机器人暂不支持申请，仅私域机器人可用，选择私域机器人后默认开通。
* 注意: 开通后需要先将机器人从频道移除，然后重新添加，方可生效。

#### Content-Type

```http
application/json
```

#### 返回

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| threads | Thread | 帖子列表对象（返回值里面的content字段，可参照 RichText 结构） |
| is_finish | uint32 | 是否拉取完毕(0:否；1:是) |

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

```json
{
  "threads": [{
    "guild_id": "75827011639035987",
    "channel_id": "2324603",
    "author_id": "144115218680332809",
    "thread_info": {
      "thread_id": "B_59101362700301001441152186803328090X60-1645416537",
      "title": "帖子标题1",
      "content": "{\"paragraphs\":[{\"elems\":[{\"text\":{\"text\":\"发送消息 | QQ机器人文档\"},\"type\":1}],\"props\":{}},{\"elems\":[{\"text\":{\"text\":\"• 主动消息：发送消息时，未填充msg_id 字段的消息。\"},\"type\":1}],\"props\":{}}]}",
      "date_time": "2022-02-21T12:08:57+08:00"
    }
  },
    {
      "guild_id": "75827011639035987",
      "channel_id": "2324603",
      "author_id": "144115218680332809",
      "thread_info": {
        "thread_id": "B_79051362477c03001441152186803328090X60-1645413753",
        "title": "帖子标题2",
        "content": "{\"paragraphs\":[{\"elems\":[{\"text\":{\"text\":\"发送消息 | QQ机器人文档\"},\"type\":1}],\"props\":{}},{\"elems\":[{\"text\":{\"text\":\"• 主动消息：发送消息时，未填充msg_id 字段的消息。\"},\"type\":1}],\"props\":{}}]}",
        "date_time": "2022-02-21T11:22:33+08:00"
      }
    }
  ],
  "is_finish": 1
}
```

<a id="page-119"></a>

### 论坛对象(forum)

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/model.html

#### Thread

* 话题频道内发表的主帖称为主题
* 该事件在话题频道内新发表主题或删除时生产事件中包含该对象

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| guild_id | string | 频道ID |
| channel_id | string | 子频道ID |
| author_id | string | 作者ID |
| thread_info | object | ThreadInfo 主帖内容 |

##### ThreadInfo

* 帖子事件包含的主帖内容相关信息

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| thread_id | string | 主帖ID |
| title | string | 帖子标题 |
| content | string | 帖子内容 |
| date_time | ISO8601 timestamp | 发表时间 |

#### Post

* 话题频道内对主题的评论称为帖子
* 话题频道内对帖子主题评论或删除时生产事件中包含该对象

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| guild_id | string | 频道ID |
| channel_id | string | 子频道ID |
| author_id | string | 作者ID |
| post_info | object | PostInfo 帖子内容 |

##### PostInfo

* 帖子事件包含的帖子内容信息

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| thread_id | string | 主题ID |
| post_id | string | 帖子ID |
| content | string | 帖子内容 |
| date_time | string | 评论时间 |

#### Reply

* 话题频道对帖子回复或删除时生产该事件中包含该对象
* 话题频道内对帖子的评论称为回复

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| guild_id | string | 频道ID |
| channel_id | string | 子频道ID |
| author_id | string | 作者ID |
| reply_info | object | ReplyInfo 回复内容 |

##### ReplyInfo

* 回复事件包含的回复内容信息

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| thread_id | string | 主题ID |
| post_id | string | 帖子ID |
| reply_id | string | 回复ID |
| content | string | 回复内容 |
| date_time | string | 回复时间 |

##### AuditResult

* 论坛帖子审核结果事件

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| guild_id | string | 频道ID |
| channel_id | string | 子频道ID |
| author_id | string | 作者ID |
| thread_id | string | 主题ID |
| post_id | string | 帖子ID |
| reply_id | string | 回复ID |
| type | uint32 | AuditType 审核的类型 |
| result | uint32 | 审核结果. 0:成功 1:失败 |
| err_msg | string | result不为0时错误信息 |

##### AuditType

* 审核的类型

| 字段名 | 值 | 描述 |
| --- | --- | --- |
| PUBLISH_THREAD | 1 | 帖子 |
| PUBLISH_POST | 2 | 评论 |
| PUBLISH_REPLY | 3 | 回复 |

##### RichObject

* 富文本内容

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| type | int | RichType 富文本类型 |
| text_info | object | TextInfo 文本 |
| at_info | object | AtInfo @ 内容 |
| url_info | object | URLInfo 链接 |
| emoji_info | object | EmojiInfo 表情 |
| channel_info | object | ChannelInfo 提到的子频道 |

###### RichType

* 富文本类型

| 字段名 | 值 | 描述 |
| --- | --- | --- |
| TEXT | 1 | 普通文本 |
| AT | 2 | at信息 |
| URL | 3 | url信息 |
| EMOJI | 4 | 表情 |
| CHANNEL | 5 | #子频道 |
| VIDEO | 10 | 视频 |
| IMAGE | 11 | 图片 |

###### TextInfo

* 富文本 - 普通文本

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| text | string | 普通文本 |

###### AtInfo

* 富文本 - @内容

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| type | AtType | at类型 |
| user_info | AtUserInfo | 用户 |
| role_info | AtRoleInfo | 角色组信息 |
| guild_info | AtGuildInfo | 频道信息 |

###### AtType

* @的类型

| 字段名 | 值 | 描述 |
| --- | --- | --- |
| AT_EXPLICIT_USER | 1 | at特定人 |
| AT_ROLE_GROUP | 2 | at角色组所有人 |
| AT_GUILD | 3 | at频道所有人 |

###### AtUserInfo

* @用户信息

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 身份组ID |
| nick | string | 用户昵称 |

###### AtRoleInfo

* @身份组信息

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| role_id | uint64 | 身份组ID |
| name | string | 身份组名称 |
| color | uint32 | 颜色值 |

###### AtGuildInfo

* @频道信息

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| guild_id | string | 频道ID |
| guild_name | string | 频道名称 |

###### URLInfo

* 富文本 - 链接信息

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| url | string | 链接地址 |
| display_text | string | 链接显示文本 |

###### EmojiInfo

* 富文本 - Emoji信息

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 表情id |
| type | string | 表情类型 |
| name | string | 名称 |
| url | string | 链接 |

###### ChannelInfo

* 富文本 - 子频道信息

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| channel_id | uint64 | 子频道id |
| channel_name | string | 子频道名称 |

##### RichText

* 富文本内容

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| paragraphs | Paragraph | 段落，一段落一行，段落内无元素的为空行 |

##### Paragraph

* 富文本 - 段落结构

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| elems | Elem | 元素列表 |
| props | ParagraphProps | 段落属性 |

##### Elem

* 富文本 - 元素列表结构

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| text | TextElem | 文本元素 |
| image | ImageElem | 图片元素 |
| video | VideoElem | 视频元素 |
| url | URLElem | URL元素 |
| type | ElemType | 元素类型 |

###### ElemType

* 元素类型

| 字段名 | 值 | 描述 |
| --- | --- | --- |
| ELEM_TYPE_TEXT | 1 | 文本 |
| ELEM_TYPE_IMAGE | 2 | 图片 |
| ELEM_TYPE_VIDEO | 3 | 视频 |
| ELEM_TYPE_URL | 4 | URL |

##### TextElem

* 富文本 - 文本属性

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| text | string | 正文 |
| props | TextProps | 文本属性 |

##### TextProps

* 富文本 - 文本段落属性

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| font_bold | bool | 加粗 |
| italic | bool | 斜体 |
| underline | bool | 下划线 |

##### ImageElem

* 富文本 - 图片属性

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| third_url | string | 第三方图片链接 |
| width_percent | double | 宽度比例（缩放比，在屏幕里显示的比例） |

##### PlatImage

* 富文本 - 平台图片属性

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| url | string | 架平图片链接 |
| width | uint32 | 图片宽度 |
| height | uint32 | 图片高度 |
| image_id | string | 图片ID |

##### VideoElem

* 富文本 - 视频属性

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| third_url | string | 第三方视频文件链接 |

##### PlatVideo

* 富文本 - 平台视频属性

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| url | string | 架平图片链接 |
| width | uint32 | 图片宽度 |
| height | uint32 | 图片高度 |
| video_id | string | 视频ID |
| duration | uint32 | 视频时长 |
| cover | PlatImage | 视频封面图属性 |

##### URLElem

* 富文本 - URL属性

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| url | string | URL链接 |
| desc | string | URL描述 |

##### ParagraphProps

* 富文本 - 段落属性

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| alignment | int32 | 段落对齐方向属性，数值可以参考 Alignment |

###### Alignment

* 段落对齐方向属性

| 字段名 | 值 | 描述 |
| --- | --- | --- |
| ALIGNMENT_LEFT | 0 | 左对齐 |
| ALIGNMENT_MIDDLE | 1 | 居中 |
| ALIGNMENT_RIGHT | 2 | 右对齐 |

<a id="page-121"></a>

### 开放论坛事件对象(OpenForumEvent)

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/open_forum.html

#### OEPN_FORUM_EVENT（intents OPEN_FORUM_EVENT）

**发送时机**

* 用户在话题子频道内发帖、评论、回复评论时产生该事件

#### 主题事件

* OPEN_FORUM_THREAD_CREATE
* OPEN_FORUM_THREAD_UPDATE
* OPEN_FORUM_THREAD_DELETE

##### 示例

```json
{
  "guild_id": "47129941624960822",
  "channel_id": "1661124",
  "author_id": "144115218182563108",
}
```

#### 帖子事件

* OPEN_FORUM_POST_CREATE
* OPEN_FORUM_POST_DELETE

##### 示例

```json
{
  "guild_id": "47129941624960822",
  "channel_id": "1661124",
  "author_id": "144115218182563108",
}
```

#### 回复事件

* OPEN_FORUM_REPLY_CREATE
* OPEN_FORUM_REPLY_DELETE

##### 示例

```json
{
  "guild_id": "47129941624960822",
  "channel_id": "1661124",
  "author_id": "144115218182563108",
}
```

<a id="page-124"></a>

### 发表帖子

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/put_thread.html

#### 接口

```http
PUT /channels/{channel_id}/threads
```

#### 功能描述

* 创建成功后，返回创建成功的任务ID。

注意

* 公域机器人暂不支持申请，仅私域机器人可用，选择私域机器人后默认开通。
* 注意: 开通后需要先将机器人从频道移除，然后重新添加，方可生效。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| title | string | 帖子标题 |
| content | string | 帖子内容 |
| format | uint32 | 帖子文本格式 |

##### Format

* 帖子文本格式

| 字段名 | 值 | 描述 |
| --- | --- | --- |
| FORMAT_TEXT | 1 | 普通文本 |
| FORMAT_HTML | 2 | HTML |
| FORMAT_MARKDOWN | 3 | Markdown |
| FORMAT_JSON | 4 | JSON（content参数可参照 RichText 结构） |

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 返回

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| task_id | string | 帖子任务ID |
| create_time | string | 发帖时间戳，单位：秒 |

#### 示例

请求数据包

```json
{
    "title": "title",
    "content": "<html lang=\"en-US\"><body><a href=\"https://bot.q.qq.com/wiki\" title=\"QQ机器人文档Title\">QQ机器人文档</a>\n<ul><li>主动消息：发送消息时，未填msg_id字段的消息。</li><li>被动消息：发送消息时，填充了msg_id字段的消息。</li></ul></body></html>",
    "format": 2
}
```

响应数据包

```json
{
    "task_id": "1645413752912602306",
    "create_time": "1645503180"
}
```

<a id="page-123"></a>

### 删除精华消息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/pins/delete_pins_message.html

#### 接口

```http
DELETE /channels/{channel_id}/pins/{message_id}
```

#### 功能描述

用于删除子频道 `channel_id` 下指定 `message_id` 的精华消息。

* 删除子频道内全部精华消息，请将 `message_id` 设置为 `all`。

#### Content-Type

```http
application/json
```

#### 返回

成功返回 HTTP 状态码 `204`。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```text
DELETE /channels/123456/pins/112233
```

<a id="page-122"></a>

### 获取精华消息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/pins/get_pins_message.html

#### 接口

```http
GET /channels/{channel_id}/pins
```

#### 功能描述

用于获取子频道 `channel_id` 内的精华消息。

#### Content-Type

```http
application/json
```

#### 返回

返回 [PinsMessage](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/pins/model.html#PinsMessage) 对象。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

响应数据包

```json
{
  "guild_id": "xxxxxx",
  "channel_id": "xxxxxx",
  "message_ids": ["xxxxx"]
}
```

<a id="page-126"></a>

### 精华消息对象(PinsMessage)

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/pins/model.html

#### PinsMessage

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| guild_id | string | 频道 id |
| channel_id | string | 子频道 id |
| message_ids | string 数组 | 子频道内精华消息 id 数组 |

<a id="page-125"></a>

### 添加精华消息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/pins/put_pins_message.html

#### 接口

```http
PUT /channels/{channel_id}/pins/{message_id}
```

#### 功能描述

用于添加子频道 `channel_id` 内的精华消息。

* 精华消息在一个子频道内最多只能创建 `20` 条。
* 只有可见的消息才能被设置为精华消息。
* 接口返回对象中 `message_ids` 为当前请求后子频道内所有精华消息 `message_id` 数组。

#### Content-Type

```http
application/json
```

#### 返回

返回 [PinsMessage](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/pins/model.html#PinsMessage) 对象。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```text
PUT /channels/123456/pins/112233
```

响应数据包

```json
{
  "guild_id": "xxxxxx",
  "channel_id": "xxxxxx",
  "message_ids": ["xxxxx"]
}
```

<a id="page-127"></a>

### 删除日程【已下线】

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/schedule/delete_schedule.html

注意

该接口已下线（官方变更记录 20261223），以下接口说明仅作历史资料保留，不再适用于当前的接入与调用。

#### 接口

```http
DELETE /channels/{channel_id}/schedules/{schedule_id}
```

#### 功能描述

用于删除日程子频道 `channel_id` 下 `schedule_id` 指定的日程。

* 要求操作人具有`管理频道`的权限，如果是机器人，则需要将机器人设置为管理员。

#### Content-Type

```http
application/json
```

#### 返回

成功返回 HTTP 状态码 `204`。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```shell
DELETE /channels/123456/schedules/112233
```

<a id="page-129"></a>

### 获取日程详情【已下线】

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/schedule/get_schedule.html

注意

该接口已下线（官方变更记录 20261223），以下接口说明仅作历史资料保留，不再适用于当前的接入与调用。

#### 接口

```http
GET /channels/{channel_id}/schedules/{schedule_id}
```

#### 功能描述

获取日程子频道 `channel_id` 下 `schedule_id` 指定的的日程的详情。

#### Content-Type

```http
application/json
```

#### 返回

返回 [Schedule](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/schedule/model.html#schedule) 对象。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```shell
GET /channels/123455/schedules/112233
```

响应数据包

```json
{
  "id": "112233",
  "name": "上王者",
  "start_timestamp": "1642076400000",
  "end_timestamp": "1642083600000",
  "creator": {
    "user": {
      "id": "xxxxxx",
      "username": "xxxxxx",
      "bot": true
    },
    "nick": "",
    "joined_at": "2022-01-11T10:24:13+08:00"
  },
  "jump_channel_id": "0",
  "remind_type": "0"
}
```

<a id="page-130"></a>

### 获取频道日程列表【已下线】

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/schedule/get_schedules.html

注意

该接口已下线（官方变更记录 20261223），以下接口说明仅作历史资料保留，不再适用于当前的接入与调用。

#### 接口

```http
GET /channels/{channel_id}/schedules
```

#### 功能描述

用于获取`channel_id`指定的子频道中当天的日程列表。

* 若带了参数 `since`，则返回结束时间在 `since` 之后的日程列表；若未带参数 `since`，则默认返回当天的日程列表。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| since | uint64 | 起始时间戳( ms ) |

#### 返回

返回 [Schedule](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/schedule/model.html#schedule) 对象数组。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```json
{
  "since": 1642076400000
}
```

响应数据包

```json
[
  {
    "id": "xxxxxx",
    "name": "上王者",
    "start_timestamp": "1642076400000",
    "end_timestamp": "1642083600000",
    "creator": {
      "user": {
        "id": "xxxxxx",
        "username": "xxxxxx",
        "bot": true
      },
      "nick": "",
      "joined_at": "2022-01-11T10:24:13+08:00"
    },
    "jump_channel_id": "0",
    "remind_type": "0"
  }
]
```

<a id="page-128"></a>

### 日程对象(Schedule)

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/schedule/model.html

用于描述一个日程。

#### Schedule

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 日程 id |
| name | string | 日程名称 |
| description | string | 日程描述 |
| start_timestamp | string | 日程开始时间戳(ms) |
| end_timestamp | string | 日程结束时间戳(ms) |
| creator | Member | 创建者 |
| jump_channel_id | string | 日程开始时跳转到的子频道 id |
| remind_type | string | 日程提醒类型，取值参考 RemindType |

#### RemindType

| 提醒类型 id | 描述 |
| --- | --- |
| 0 | 不提醒 |
| 1 | 开始时提醒 |
| 2 | 开始前 5 分钟提醒 |
| 3 | 开始前 15 分钟提醒 |
| 4 | 开始前 30 分钟提醒 |
| 5 | 开始前 60 分钟提醒 |

<a id="page-132"></a>

### 修改日程【已下线】

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/schedule/patch_schedule.html

注意

该接口已下线（官方变更记录 20261223），以下接口说明仅作历史资料保留，不再适用于当前的接入与调用。

#### 接口

```http
PATCH /channels/{channel_id}/schedules/{schedule_id}
```

#### 功能描述

用于修改日程子频道 `channel_id` 下 `schedule_id` 指定的日程的详情。

* 要求操作人具有`管理频道`的权限，如果是机器人，则需要将机器人设置为管理员。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| schedule | Schedule | 日程对象，不需要带 id |

#### 返回

返回 [Schedule](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/schedule/model.html#schedule) 对象。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```json
{
  "schedule": {
    "name": "今晚八点上王者",
    "start_timestamp": "1642076453000",
    "end_timestamp": "1642083653000",
    "jump_channel_id": "0",
    "remind_type": "0"
  }
}
```

响应数据包

```json
{
  "id": "xxxxxx",
  "name": "今晚八点上王者",
  "start_timestamp": "1642076453000",
  "end_timestamp": "1642083653000",
  "creator": {
    "user": {
      "id": "xxxxxx",
      "username": "xxxxxx",
      "bot": true
    },
    "nick": "",
    "joined_at": "2022-01-13T11:02:21+08:00"
  },
  "jump_channel_id": "0",
  "remind_type": "0"
}
```

<a id="page-131"></a>

### 创建日程【已下线】

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/schedule/post_schedule.html

注意

该接口已下线（官方变更记录 20261223），以下接口说明仅作历史资料保留，不再适用于当前的接入与调用。

#### 接口

```http
POST /channels/{channel_id}/schedules
```

#### 功能描述

用于在 `channel_id` 指定的`日程子频道`下创建一个日程。

* 要求操作人具有`管理频道`的权限，如果是机器人，则需要将机器人设置为管理员。
* 创建成功后，返回创建成功的日程对象。
* 创建操作频次限制
  * 单个管理员每天限`10`次。
  * 单个频道每天`100`次。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| schedule | Schedule | 日程对象，不需要带 id |

#### 返回

返回[Schedule](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/schedule/model.html#schedule) 对象。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```json
{
  "schedule": {
    "name": "上王者",
    "start_timestamp": "1642076453000",
    "end_timestamp": "1642083653000",
    "jump_channel_id": "0",
    "remind_type": "0"
  }
}
```

响应数据包

```json
{
  "id": "xxxxxx",
  "name": "上王者",
  "start_timestamp": "1642076400000",
  "end_timestamp": "1642083600000",
  "creator": {
    "user": {
      "id": "xxxxxx",
      "username": "xxxxxx",
      "bot": true
    },
    "nick": "",
    "joined_at": "2022-01-11T10:24:13+08:00"
  },
  "jump_channel_id": "0",
  "remind_type": "0"
}
```

<a id="page-133"></a>

### 子频道对象(Channel)

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/manage/channel/model.html

子频道对象中所涉及的 ID 类数据，都仅在机器人场景流通，与真实的 ID 无关。请不要理解为真实的 ID

#### Channel

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 子频道 id |
| guild_id | string | 频道 id |
| name | string | 子频道名 |
| type | int | 子频道类型 ChannelType |
| sub_type | int | 子频道子类型 ChannelSubType |
| position | int | 排序值，具体请参考 有关 position 的说明 |
| parent_id | string | 所属分组 id，仅对子频道有效，对 子频道分组（ChannelType=4） 无效 |
| owner_id | string | 创建人 id |
| private_type | int | 子频道私密类型 PrivateType |
| speak_permission | int | 子频道发言权限 SpeakPermission |
| application_id | string | 用于标识应用子频道应用类型，仅应用子频道时会使用该字段，具体定义请参考 应用子频道的应用类型 |
| permissions | string | 用户拥有的子频道权限 Permissions |

##### 有关 position 的说明

* postiton 从 1 开始
* 当子频道类型为 `子频道分组（ChannelType=4）`时，由于 `position 1` 被`未分组`占用，所以 position 只能从 2 开始
* 如果不传默认追加到分组下最后一个
* 如果填写一个已经存在的值，那么会插入在原来的元素之前
* 如果填写一个较大值，与不填是相同的表现，同时存储的值会根据真实的 position 进行重新计算，并不会直接使用传入的值

#### ChannelType

| 值 | 描述 |
| --- | --- |
| 0 | 文字子频道 |
| 1 | 保留，不可用 |
| 2 | 语音子频道 |
| 3 | 保留，不可用 |
| 4 | 子频道分组 |
| 10005 | 直播子频道 |
| 10006 | 应用子频道 |
| 10007 | 论坛子频道 |

注：由于QQ频道还在持续的迭代中，经常会有新的子频道类型增加，文档更新不一定及时，开发者识别 `ChannelType` 时，请注意相关的未知 ID 的处理。

#### ChannelSubType

目前只有`文字子频道`具有 `ChannelSubType` 二级分类，同时二级分类也可能会不断增加，开发者也需要注意对未知 ID 的处理。

| 值 | 描述 |
| --- | --- |
| 0 | 闲聊 |
| 1 | 公告 |
| 2 | 攻略 |
| 3 | 开黑 |

#### PrivateType

| 值 | 描述 |
| --- | --- |
| 0 | 公开频道 |
| 1 | 群主管理员可见 |
| 2 | 群主管理员+指定成员，可使用 修改子频道权限接口 指定成员 |

#### SpeakPermission

| 值 | 描述 |
| --- | --- |
| 0 | 无效类型 |
| 1 | 所有人 |
| 2 | 群主管理员+指定成员，可使用 修改子频道权限接口 指定成员 |

#### 应用子频道的应用类型

以下列表用于说明应用子频道的`application_id`含义。

| 值 | 描述 |
| --- | --- |
| 1000000 | 王者开黑大厅 |
| 1000001 | 互动小游戏 |
| 1000010 | 腾讯投票 |
| 1000051 | 飞车开黑大厅 |
| 1000050 | 日程提醒 |
| 1000070 | CoDM 开黑大厅 |
| 1010000 | 和平精英开黑大厅 |

注：由于QQ频道还在持续的迭代中，应用子频道的 `application_id` 还会持续新增，后续会不定期补充到文档中。

<a id="page-135"></a>

### 频道对象(Guild)

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/manage/guild/model.html

频道对象中所涉及的 ID 类数据，都仅在机器人场景流通，与真实的 ID 无关。请不要理解为真实的 ID

#### Guild

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 频道ID |
| name | string | 频道名称 |
| icon | string | 频道头像地址 |
| owner_id | string | 创建人用户ID |
| owner | bool | 当前人是否是创建人 |
| member_count | int | 成员数 |
| max_members | int | 最大成员数 |
| description | string | 描述 |
| joined_at | string | 加入时间 |

<a id="page-136"></a>

### 用户对象(User)（server-inter/channel/manage/user/model.html）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/manage/user/model.html

用户对象中所涉及的 ID 类数据，都仅在机器人场景流通，与真实的 ID 无关。请不要理解为真实的 ID

#### User

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 用户 id |
| username | string | 用户名 |
| avatar | string | 用户头像地址 |
| bot | bool | 是否是机器人 |
| union_openid | string | 特殊关联应用的 openid，需要特殊申请并配置后才会返回。如需申请，请联系平台运营人员。 |
| union_user_account | string | 机器人关联的互联应用的用户信息，与union_openid关联的应用是同一个。如需申请，请联系平台运营人员。 |

#### 提示

`union_openid` 与 `union_user_account` 只有在单独拉取 member 信息的时候才会提供，在其他的事件中所携带的 user 对象，均无这两个字段的内容。

<a id="page-134"></a>

### 频道私信

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/dms.html

机器人可与同一频道内的成员建立私信会话，通过私信接口收发消息。

#### 创建私信会话

##### 接口

```http
POST /users/@me/dms
```

##### 功能描述

用于机器人和在同一个频道内的成员创建私信会话。

* 机器人和用户存在共同频道才能创建私信会话。
* 创建成功后，返回创建成功的频道 `id`，子频道 `id` 和创建时间。

##### Content-Type

```http
application/json
```

##### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| recipient_id | string | 接收者 id |
| source_guild_id | string | 源频道 id |

##### 返回

返回DMS对象。

##### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

##### 示例

请求数据包

```json
{
  "recipient_id": "123456",
  "source_guild_id": "112233"
}
```

响应数据包

```json
{
  "guild_id": "xxxxxx",
  "channel_id": "xxxxxx",
  "create_time": "1642545606"
}
```

#### 发送私信

##### 接口

```http
POST /dms/{guild_id}/messages
```

##### 功能描述

用于发送私信消息，前提是已经创建了私信会话。

* 私信的 `guild_id` 在创建私信会话时以及[私信消息事件](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/event.html#direct_message_create)中获取。
* 私信场景下，每个机器人每天可以对一个用户发 `2` 条主动消息。
* 私信场景下，每个机器人每天累计可以发 `200` 条主动消息。
* 私信场景下，被动消息没有条数限制。

##### Content-Type

```http
application/json
```

##### 参数

和[发送子频道消息](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/send.html)参数一致。

##### 返回

和[发送子频道消息](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/send.html)返回一致。

##### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

##### 示例

参见[发送子频道消息](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/send.html#json-格式示例)示例。

#### 撤回私信

##### 接口

```http
DELETE /dms/{guild_id}/messages/{message_id}?hidetip=false
```

##### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| hidetip | bool | 选填，是否隐藏提示小灰条，true 为隐藏，false 为显示。默认为false |

##### 功能描述

用于撤回私信频道 `guild_id` 中 `message_id` 指定的私信消息。只能用于撤回机器人自己发送的私信。

注意

* 公域机器人暂不支持申请，仅私域机器人可用，选择私域机器人后默认开通。
* 注意: 开通后需要先将机器人从频道移除，然后重新添加，方可生效。

##### Content-Type

```http
application/json
```

##### 返回

成功返回 HTTP 状态码 `200`。

##### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

##### 示例

请求数据包

```http
DELETE /dms/123456/messages/112233
```

#### DMS 对象

##### DMS

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| guild_id | string | 私信会话关联的频道 id |
| channel_id | string | 私信会话关联的子频道 id |
| create_time | string | 创建私信会话时间戳 |

<a id="page-137"></a>

### 频道消息事件

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/event.html

#### AT_MESSAGE_CREATE（intents PUBLIC_GUILD_MESSAGES）

##### 发送时机

* 用户发送消息，@当前机器人或回复机器人消息时
* 为保障消息投递的速度，消息顺序我们虽然会尽量有序，但是并不保证是严格有序的，如开发者对消息顺序有严格有序的需求，可以自行缓冲消息事件之后，基于 Message.seq 进行排序

##### 内容

内容为 [Message](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/template/model.html#message) 对象

##### 示例

```json
{
  "author": {
    "avatar": "http://thirdqq.qlogo.cn/0",
    "bot": false,
    "id": "1234",
    "username": "abc"
  },
  "channel_id": "100010",
  "content": "ndnnd",
  "guild_id": "18700000000001",
  "id": "0812345677890abcdef",
  "member": {
    "joined_at": "2021-04-12T16:34:42+08:00",
    "roles": ["1"]
  },
  "timestamp": "2021-05-20T15:14:58+08:00",
  "seq": 101
}
```

#### MESSAGE_CREATE（intents PUBLIC_GUILD_MESSAGES，私域）

##### 发送时机

* 用户在文字子频道内发送的所有聊天消息（私域）
* 为保障消息投递的速度，消息顺序我们虽然会尽量有序，但是并不保证是严格有序的，如开发者对消息顺序有严格有序的需求，可以自行缓冲消息事件之后，基于 Message.seq 进行排序

##### 内容

内容为 [Message](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/template/model.html#message) 对象

##### 示例

```json
{
  "author": {
    "avatar": "http://thirdqq.qlogo.cn/0",
    "bot": false,
    "id": "1234",
    "username": "abc"
  },
  "channel_id": "100010",
  "content": "ndnnd",
  "guild_id": "18700000000001",
  "id": "0812345677890abcdef",
  "member": {
    "joined_at": "2021-04-12T16:34:42+08:00",
    "roles": ["1"]
  },
  "timestamp": "2021-05-20T15:14:58+08:00",
  "seq": 101
}
```

#### DIRECT_MESSAGE_CREATE（intents DIRECT_MESSAGE）

##### 发送时机

* 用户通过私信发消息给机器人时
* 由于私信场景无法设置沙箱频道，目前私信事件不支持沙箱环境，开发者可以通过用户 id 白名单的方式来调试私信

##### 内容

内容为 [Message](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/template/model.html#message) 对象

##### 示例

```json
{
    "author": {
        "avatar": "http://thirdqq.qlogo.cn/0",
        "bot": false,
        "id": "1234",
        "username": "abc"
    },
    "channel_id": "100010",
    "content": "ndnnd",
    "guild_id": "18700000000001",
    "id": "0812345677890abcdef",
    "member": {
        "joined_at": "2021-04-12T16:34:42+08:00",
        "roles": [
            "1"
        ]
    },
    "timestamp": "2021-05-20T15:14:58+08:00"
}
```

#### 消息审核事件

##### MESSAGE_AUDIT_PASS（intents MESSAGE_AUDIT）

###### 发送时机

* 消息审核通过

###### 内容

[MessageAudited](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/template/model.html#messageaudited)

##### MESSAGE_AUDIT_REJECT（intents MESSAGE_AUDIT）

###### 发送时机

* 消息审核不通过

###### 内容

[MessageAudited](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/template/model.html#messageaudited)

###### 示例

```json
{
  "audit_id": "5f60b782-d134-4628-93b8-9baa4b182f48",
  "audit_time": "2022-01-04T18:05:42+08:00",
  "channel_id": "1699792",
  "create_time": "2022-01-04T18:05:42+08:00",
  "guild_id": "46646271634786417",
  "message_id": "10d0df671a1231343431313532313831383136323933383420801e280030a0cbc4013848404148f6b7d08e0650b1acf8fa05"
}
```

<a id="page-139"></a>

### 内嵌格式

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/format.html

##### 功能描述

利用 `content` 字段发送内嵌格式的消息。

* 内嵌格式仅在 `content` 中会生效，在 `Ark` 和 `Embed` 中不生效。
* 为了区分是文本还是内嵌格式，消息抄送和发送会对消息内容进行相关的转义，参考 转义内容

##### 支持的格式

| 类型 | 结构 | 描述 | 示例 |
| --- | --- | --- | --- |
| @用户 | &lt;@user_id&gt; 或者 &lt;@!user_id&gt; | 解析为 @用户 标签 | &lt;@1234000000001&gt; |
| @所有人 | @everyone | 解析为 @所有人 标签，需要机器人拥有发送 @所有人 消息的权限 | @everyone |
| #子频道 | &lt;#channel_id&gt; | 解析为 #子频道 标签，点击可以跳转至子频道，仅支持当前频道内的子频道 | &lt;#12345&gt; |
| 表情 | &lt;emoji:id&gt; | 解析为系统表情，具体表情id参考 Emoji 列表，仅支持type=1的系统表情，type=2的emoji表情直接按字符串填写即可 | &lt;emoji:4&gt; 解析为得意情 |

##### 转义内容

* 消息抄送会将源字符转为转义后内容然后抄送给机器人
* 发消息会将转义后字符转为源字符后抄再发

| 源字符 | 转义后 |
| --- | --- |
| &amp; | &amp;amp; |
| &lt; | &amp;lt; |
| &gt; | &amp;gt; |

##### 示例

请求数据包

```json
{
    "content":"<@!1234>hello world"
}
```

响应数据包

```json
{
  "id": "xxxxxx",
  "channel_id": "xxxxxx",
  "guild_id": "xxxxxx",
  "content": "<@!1234>hello world",
  "timestamp": "2021-05-13T14:45:45+08:00",
  "tts": false,
  "mention_everyone": false,
  "author": {
    "id": "xxxxxx",
    "username": "abc",
    "avatar": "",
    "bot": true
  },
  "embeds": [{}],
  "pinned": false,
  "type": 0,
  "flags": 0
}
```

<a id="page-144"></a>

### 撤回子频道消息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/recall.html

##### 接口

```http
DELETE /channels/{channel_id}/messages/{message_id}?hidetip=false
```

##### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| hidetip | bool | 选填，是否隐藏提示小灰条，true 为隐藏，false 为显示。默认为false |

##### 功能描述

用于撤回子频道 `channel_id` 下的消息 `message_id`

* 管理员可以撤回普通成员的消息。
* 频道主可以撤回所有人的消息。

注意

* 公域机器人暂不支持申请，仅私域机器人可用，选择私域机器人后默认开通。
* 注意: 开通后需要先将机器人从频道移除，然后重新添加，方可生效。

##### Content-Type

```http
application/json
```

##### 返回

成功返回 HTTP 状态码 `200`。

##### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

##### 示例

请求数据包

```http
DELETE /channels/123456/messages/112233
```

<a id="page-140"></a>

### 发送子频道消息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/send.html

##### 接口

`POST /channels/{channel_id}/messages`

##### 功能描述

用于向 `channel_id` 指定的子频道发送消息。

* 要求操作人在该子频道具有`发送消息`的权限。
* 主动消息在频道主或管理设置了情况下，按设置的数量进行限频。在未设置的情况遵循如下限制:
  * 主动推送消息，默认每天往每个子频道可推送的消息数是 `20` 条，超过会被限制。
  * 主动推送消息在每个频道中，每天可以往 `2` 个子频道推送消息。超过后会被限制。
* 不论主动消息还是被动消息，在一个子频道中，每 `1s` 只能发送 `5` 条消息。
* 被动回复消息有效期为 `5` 分钟。超时会报错。
* **发送消息接口要求机器人接口需要连接到 websocket 上保持在线状态**
* 有关主动消息审核，可以通过 [Intents](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/event-emit.html#事件订阅Intents) 中审核事件 MESSAGE_AUDIT 返回 [MessageAudited](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/template/model.html#messageaudited) 对象获取结果。

##### Content-Type

* 请求支持 `application/json` 和 `multipart/form-data` 两种。对于类型为 `multipart/form-data` 的请求，当字段类型为对象或数组时需要将字段序列化为 JSON 字符串后进行调用，可参考下文的示例。
* 回包统一使用 `application/json`

##### 通用参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| content | string | 选填，消息内容，文本内容，支持 内嵌格式 |
| embed | MessageEmbed | 选填，embed 消息，一种特殊的 ark，详情参考 Embed消息 |
| ark | MessageArk ark消息对象 | 选填，ark 消息 |
| message_reference | MessageReference 引用消息对象 | 选填，引用消息 |
| image | string | 选填，图片url地址，平台会转存该图片，用于下发图片消息 |
| msg_id | string | 选填，要回复的消息id( Message .id), 在 AT_MESSAGE_CREATE 事件中获取。 |
| event_id | string | 选填，要回复的事件id, 在各事件对象中获取。 |
| markdown | MessageMarkdown markdown 消息对象 | 选填，markdown 消息 |

##### `multipart/form-data` 专有参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| file_image | file | 图片文件。form-data 支持直接通过文件上传的方式发送图片。 |

**content, embed, ark, image/file_image, markdown 至少需要有一个字段，否则无法下发消息。**

###### 主动消息与被动消息

* 主动消息：发送消息时，未填充 `msg_id/event_id` 字段的消息。
* 被动消息：发送消息时，填充了 `msg_id/event_id` 字段的消息。`msg_id` 和 `event_id` 两个字段任意填一个即为被动消息。接口使用此 `msg_id/event_id` 拉取用户的消息或事件，同时判断用户消息或事件的发送时间，如果超过被动消息回复时效，将会不允许发送该消息。
* 目前支持被动回复的事件类型有: GUILD_MEMBER_ADD GUILD_MEMBER_UPDATE GUILD_MEMBER_REMOVE MESSAGE_REACTION_ADD MESSAGE_REACTION_REMOVE FORUM_THREAD_CREATE FORUM_THREAD_UPDATE FORUM_THREAD_DELETE FORUM_POST_CREATE FORUM_POST_DELETE FORUM_REPLY_CREATE FORUM_REPLY_DELETE

##### 返回

返回[Message](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/template/model.html#message) 对象。

##### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

其中推送、回复消息的 `code` 错误码 `304023`、`304024` 会在 响应数据包 `data` 中返回 [MessageAudit](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/data/model.html) 审核消息的信息，结构如下:

```json
{
  "code": 304023,
  "message": "push message is waiting for audit now",
  "data": {
    "message_audit": {
      "audit_id": "ab9bd72f-19e8-4394-b09e-66caca0d64e4"
    }
  }
}
```

##### JSON 格式示例

请求数据包

```json
{
  "content": "<@!1234>hello world",
  "msg_id": "xxxxxx"
}
```

响应数据包

```json
{
  "id": "xxxxxx",
  "channel_id": "xxxxxx",
  "guild_id": "xxxxxx",
  "content": "<@!1234>hello world",
  "timestamp": "2021-05-13T14:45:45+08:00",
  "tts": false,
  "mention_everyone": false,
  "author": {
    "id": "xxxxxx",
    "username": "abc",
    "avatar": "",
    "bot": true
  },
  "embeds": [{}],
  "pinned": false,
  "type": 0,
  "flags": 0
}
```

##### form-data 格式示例

请求数据包

| 字段名 | 值 |
| --- | --- |
| content | &lt;@!1234&gt;hello world |
| ark | {"ark":{"template_id":1,"kv":[{"key":"#DESC#","value":"机器人订阅消息"}]}} |

```json
{
  "id": "xxxxxx",
  "channel_id": "xxxxxx",
  "guild_id": "xxxxxx",
  "content": "<@!1234>hello world",
  "timestamp": "2021-05-13T14:45:45+08:00",
  "tts": false,
  "mention_everyone": false,
  "author": {
    "id": "xxxxxx",
    "username": "abc",
    "avatar": "",
    "bot": true
  },
  "embeds": [{}],
  "pinned": false,
  "type": 0,
  "flags": 0
}
```

<a id="page-141"></a>

### 获取频道和当前人信息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/miniapp/interface.html

适用场景：

1.机器人服务打开小程序后（机器人服务需在机器人开发者端-服务配置）

2.机器人发出的`ark` 打开小程序后（`ark`模版的跳转`link`可以带上对应的参数）

#### 从 extendData 中获取频道ID

##### 机器人服务打开小程序

开发者在开发者平台配置服务功能的时候，在 `extData` 支持使用占位符来获取`频道ID`，`子频道ID`。

如：`guildID=$OPENGUILDID$&channelID=$CHANNELID$`

平台会在频道中打开机器人面板的时候，对占位符进行替换。开发者可以在 `onLaunch` 的时候从 `options.extendData` 中获取数据。

##### 机器人发出的ark打开小程序

由于机器人发送消息到频道的时候，是知道 `$OPENGUILDID$` 和 `$CHANNELID$` 的，所以可以在发送消息的时候将对应参数的值直接带到小程序地址上用于打开的时候调用小程序接口

#### 获取频道信息与当前人身份

`qq.getGuildInfo(Object object)`

##### 调用参数 Object object

| 属性 | 类型 | 默认值 | 必填 | 说明 | 最低版本 |
| --- | --- | --- | --- | --- | --- |
| open_guild_id | string |  | 是 | 频道在机器人场景的 Guild id | 1.40.0 |
| channel_id | string |  | 否 | 子频道Id | 1.40.0 |
| success | function |  | 否 | 接口调用成功的回调函数 | 1.40.0 |
| fail | function |  | 否 | 接口调用失败的回调函数 | 1.40.0 |
| complete | function |  | 否 | 接口调用结束的回调函数（调用成功、失败都会执行） | 1.40.0 |

`open_guild_id` 从小程序的 `extendData` 上获取，即开发者在机器人平台配置小程序服务时候提示到的 `$OPENGUILDID$`

##### Object.success 回调函数参数 Object res

###### 解密前

res 得到的是加密之后的数据，需要开发者解密，解密方案参考: [开放数据校验与解密 (opens new window)](https://q.qq.com/wiki/develop/game/frame/open-ability/signature.html)

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| encryptedData | string | 加密之后的数据，需要解密 |
| iv | string | 对称解密算法初始向量(base64) |
| signature | string | 签名(base64) |

##### encryptedData 解密后的数据

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| guild_name | string | 频道名称 |
| member_role | number | 当前成员角色 0成员/1管理员/2频道主 |
| channel_info | Object | 子频道信息，只在请求上有channel_id的时候才会返回 |
| member_userid | string | 当前用户在机器人场景的 User id |
| member_nick | string | 当前用户在频道内的昵称 |
| open_guild_id | string | Guild id |

##### Object channel_info 子频道信息

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| channel_name | string | 子频道名称 |
| channel_type | number | 子频道类型 |
| is_accessible | number | 是否可以访问该子频道，0不可访问、1可访问 |

<a id="page-143"></a>

### 开放数据域加密

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/miniapp/opendata.html

#### 背景

由于小程序没有用于跟平台接口进行后台鉴权使用的用户票据。 所以开发者在小程序前端鉴权会后，如果还需要将鉴权结果传递给自己的后台，做后台鉴权，这个时候在后台中需要机遇 session key 针对 rawData 进行签名验证来保证数据没有被篡改过。

#### 开放数据加密-参考文档

https://q.qq.com/wiki/develop/game/frame/open-ability/signature.html

<a id="page-149"></a>

### 获取子频道用户权限

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/channel_permissions/get_channel_permissions.html

#### 接口

```http
GET /channels/{channel_id}/members/{user_id}/permissions
```

#### 功能描述

用于获取 子频道`channel_id` 下用户 `user_id` 的权限。

* 获取子频道用户权限。
* 要求操作人具有管理子频道的权限，如果是机器人，则需要将机器人设置为管理员。

#### Content-Type

```http
application/json
```

#### 返回

返回 [ChannelPermissions](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/channel_permissions/model.html#channelpermissions) 对象。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```shell
GET /channels/123456/members/112233/permissions
```

响应数据包

```json
{
  "channel_id": "123456",
  "user_id": "112233",
  "permissions": "4"
}
```

<a id="page-146"></a>

### 获取子频道身份组权限

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/channel_permissions/get_channel_roles_permissions.html

#### 接口

```http
GET /channels/{channel_id}/roles/{role_id}/permissions
```

#### 功能描述

用于获取子频道 `channel_id` 下身份组 `role_id` 的权限。

* 要求操作人具有管理子频道的权限，如果是机器人，则需要将机器人设置为管理员。

#### Content-Type

```http
application/json
```

#### 返回

返回 [ChannelPermissions](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/channel_permissions/model.html#channelpermissions) 对象。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```shell
GET /channels/123456/roles/112233/permissions
```

响应数据包

```json
{
  "channel_id": "123456",
  "role_id": "112233",
  "permissions": "5"
}
```

<a id="page-147"></a>

### 子频道权限对象(ChannelPermissions)

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/channel_permissions/model.html

#### ChannelPermissions

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| channel_id | string | 子频道 id |
| user_id/role_id | string | 用户 id 或 身份组 id，只会返回其中之一 |
| permissions | string | 用户拥有的子频道权限 |

#### Permissions

权限是QQ频道管理频道成员的一种方式，管理员可以对不同的人、不同的子频道设置特定的权限。用户的权限包括**个人权限** 和**身份组权限** 两部分，最终生效是取两种权限的并集。

权限使用位图表示，传递时序列化为十进制数值字符串。如权限值为`0x6FFF`，会被序列化为十进制`"28671"`。

| 权限 | 值 | 描述 |
| --- | --- | --- |
| 可查看子频道 | 0x0000000001 (1 &lt;&lt; 0) | 支持 指定成员 可见类型，支持 身份组 可见类型 |
| 可管理子频道 | 0x0000000002 (1 &lt;&lt; 1) | 创建者、管理员、子频道管理员都具有此权限 |
| 可发言子频道 | 0x0000000004 (1 &lt;&lt; 2) | 支持 指定成员 发言类型，支持 身份组 发言类型 |

<a id="page-148"></a>

### 修改子频道用户权限

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/channel_permissions/put_channel_permissions.html

#### 接口

```http
PUT /channels/{channel_id}/members/{user_id}/permissions
```

#### 功能描述

用于修改子频道 `channel_id` 下用户 `user_id` 的权限。

* 要求操作人具有`管理子频道`的权限，如果是机器人，则需要将机器人设置为管理员。
* 参数包括`add`和`remove`两个字段，分别表示授予的权限以及删除的权限。要授予用户权限即把`add`对应位置 1，删除用户权限即把`remove`对应位置 1。当两个字段同一位都为 1，表现为删除权限。
* 本接口不支持修改`可管理子频道`权限。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| add | string | 字符串形式的位图表示赋予用户的权限 |
| remove | string | 字符串形式的位图表示删除用户的权限 |

#### 返回

成功返回 HTTP 状态码 `204`。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```json
{
  "add": "1",
  "remove": "4"
}
```

<a id="page-150"></a>

### 修改子频道身份组权限

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/channel_permissions/put_channel_roles_permissions.html

#### 接口

```http
PUT /channels/{channel_id}/roles/{role_id}/permissions
```

#### 功能描述

用于修改子频道 channel_id 下身份组 role_id 的权限。

* 要求操作人具有`管理子频道`的权限，如果是机器人，则需要将机器人设置为管理员。
* 参数包括`add`和`remove`两个字段，分别表示授予的权限以及删除的权限。要授予身份组权限即把`add`对应位置 1，删除身份组权限即把`remove`对应位置 1。当两个字段同一位都为 1，表现为删除权限。
* 本接口不支持修改`可管理子频道`权限。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| add | string | 字符串形式的位图表示赋予用户的权限 |
| remove | string | 字符串形式的位图表示删除用户的权限 |

#### 返回

成功返回 HTTP 状态码 `204`。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```json
{
  "add": "1",
  "remove": "4"
}
```

<a id="page-153"></a>

### 删除频道身份组成员

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/delete_guild_member_role.html

#### 接口

```http
DELETE /guilds/{guild_id}/members/{user_id}/roles/{role_id}
```

#### 功能描述

用于将 用户 `user_id` 从 频道 `guild_id` 的 `role_id` 身份组中移除。

* 需要使用的 `token` 对应的用户具备删除身份组成员权限。如果是机器人，要求被添加为管理员。
* 如果要删除的身份组 `ID` 是`5-子频道管理员`，需要增加 channel 对象来指定具体是哪个子频道。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| channel | Channel 对象 | 接收一个只填充了子频道 id 字段的对象 |

#### 返回

成功返回 HTTP 状态码 `204`。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```shell
DELETE /guilds/123456/members/112233/roles/445566
```

<a id="page-155"></a>

### 删除频道身份组

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/delete_guild_role.html

#### 接口

```http
DELETE /guilds/{guild_id}/roles/{role_id}
```

#### 功能描述

用于删除频道`guild_id`下 `role_id` 对应的身份组。

* 需要使用的 `token` 对应的用户具备删除身份组权限。如果是机器人，要求被添加为管理员。

#### Content-Type

```http
application/json
```

#### 返回

成功返回 HTTP 状态码 `204`。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```shell
DELETE /guilds/123456/roles/112233
```

<a id="page-151"></a>

### 获取频道身份组列表

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/get_guild_roles.html

#### 接口

```http
GET /guilds/{guild_id}/roles
```

#### 功能描述

用于获取 `guild_id`指定的频道下的身份组列表。

#### Content-Type

```http
application/json
```

#### 返回

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| guild_id | string | 频道 ID |
| roles | Role 对象数组 | 一组频道身份组对象 |
| role_num_limit | string | 默认分组上限 |

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```shell
GET /guilds/123456/roles
```

响应数据包

```json
{
  "guild_id": "123456",
  "roles": [
    {
      "id": "4",
      "name": "创建者",
      "color": 4294927682,
      "hoist": 1,
      "number": 1,
      "member_limit": 1
    },
    {
      "id": "2",
      "name": "管理员",
      "color": 4280276644,
      "hoist": 1,
      "number": 5,
      "member_limit": 50
    }
  ],
  "role_num_limit": "30"
}
```

<a id="page-152"></a>

### 修改频道身份组

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/patch_guild_role.html

#### 接口

```http
PATCH /guilds/{guild_id}/roles/{role_id}
```

#### 功能描述

用于修改频道 `guild_id` 下 `role_id` 指定的身份组。

* 需要使用的 `token` 对应的用户具备修改身份组权限。如果是机器人，要求被添加为管理员。
* 接口会修改传入的字段，不传入的默认不会修改，至少要传入一个参数。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| name | string | 名称(非必填) |
| color | uint32 | ARGB 的 HEX 十六进制颜色值转换后的十进制数值(非必填) |
| hoist | int32 | 在成员列表中单独展示: 0-否, 1-是(非必填) |

#### 返回

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| guild_id | string | 频道 ID |
| role_id | string | 身份组 ID |
| role | Role 对象 | 修改后的频道身份组对象 |

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```json
{
  "name": "test",
  "color": 99999,
  "hoist": "1"
}
```

响应数据包

```json
{
  "guild_id": "3489223429684602178",
  "role_id": "10177739",
  "role": {
    "id": "10177739",
    "name": "test",
    "color": 99999,
    "hoist": 1,
    "number": 1,
    "member_limit": 2000
  }
}
```

<a id="page-156"></a>

### 创建频道身份组

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/post_guild_role.html

#### 接口

```http
POST /guilds/{guild_id}/roles
```

#### 功能描述

用于在`guild_id` 指定的频道下创建一个身份组。

* 需要使用的 `token` 对应的用户具备创建身份组权限。如果是机器人，要求被添加为管理员。
* 参数为非必填，但至少需要传其中之一，默认为空或 `0`。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| name | string | 名称(非必填) |
| color | uint32 | ARGB 的 HEX 十六进制颜色值转换后的十进制数值(非必填) |
| hoist | int32 | 在成员列表中单独展示: 0-否, 1-是(非必填) |

#### 返回

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| role_id | string | 身份组 ID |
| role | Role 对象 | 所创建的频道身份组对象 |

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```json
{
  "name": "test",
  "color": 99999,
  "hoist": "1"
}
```

响应数据包

```json
{
  "role_id": "10177739",
  "role": {
    "id": "10177739",
    "name": "test",
    "color": 99999,
    "hoist": 1,
    "number": 0,
    "member_limit": 2000
  }
}
```

<a id="page-154"></a>

### 创建频道身份组成员

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/put_guild_member_role.html

#### 接口

```http
PUT /guilds/{guild_id}/members/{user_id}/roles/{role_id}
```

#### 功能描述

用于将频道`guild_id`下的用户 `user_id` 添加到身份组 `role_id`。

* 需要使用的 `token` 对应的用户具备增加身份组成员权限。如果是机器人，要求被添加为管理员。
* 如果要增加的身份组 `ID` 是`5-子频道管理员`，需要增加 `channel` 对象来指定具体是哪个子频道。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| channel | Channel 对象 | 接收一个只填充了子频道 id 字段的对象 |

#### 返回

成功返回 HTTP 状态码 `204`。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```json
{
	"channel": {
		"id": "1744939"
	}
}
```

<a id="page-157"></a>

### 音视频/直播子频道成员进出事件

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/audio_or_live_channel_member.html

#### AUDIO_OR_LIVE_CHANNEL_MEMBER_ENTER

##### 发送时机

* 用户进入音视频/直播子频道时

##### 示例

```json
{
  "guild_id": "47129941624960822",
  "channel_id": "1661124",
  "channel_type": 2, // 2-音视频子频道 5-直播子频道
  "user_id": "144115218182563108"
}
```

#### AUDIO_OR_LIVE_CHANNEL_MEMBER_EXIT

##### 发送时机

* 用户离开音视频/直播子频道时

##### 示例

```json
{
  "guild_id": "47129941624960822",
  "channel_id": "1661124",
  "channel_type": 2, // 2-音视频子频道 5-直播子频道
  "user_id": "144115218182563108"
}
```

<a id="page-159"></a>

### 获取子频道在线成员数

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/get_online_nums.html

#### 接口

```http
GET /channels/{channel_id}/online_nums
```

#### 功能描述

用于查询音视频/直播子频道 `channel_id` 的在线成员数。

#### Content-Type

```http
application/json
```

#### 返回

成功返回空对象。

```json
{
  "online_nums": 1
}
```

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```http
GET /channels/123456/online_nums
```

响应数据包

```json
{
  "online_nums": 1
}
```

<a id="page-161"></a>

### 频道成员事件

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/guild_member.html

#### 内容

在 [MemberWithGuildID](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/member/model.html#MemberWithGuildID) 基础上，增加 `op_user_id` 代表操作人。

注：此事件由于开发较早，尚有一些字段未标准化处理，如 `joined_at`, `roles` 请开发者适配的时候注意。晚些时候我们也会将这些字段标准化处理。

#### GUILD_MEMBER_ADD

##### 发送时机

* 新用户加入频道

##### 示例

```json
{
    "guild_id": "200000000",
    "joined_at": "2021-10-21T11:20:18+08:00",
    "nick": "",
    "op_user_id": "100000000",
    "roles": [
      "1"
    ],
    "user": {
      "avatar": "http://thirdqq.qlogo.cn/g?b=oidb&k=IU4JJatZtNXCVrf44eshNg&s=0&t=1638261405",
      "bot": true,
      "id": "8834102668809967837",
      "username": "b站机器人"
    }
}
```

#### GUILD_MEMBER_UPDATE

##### 发送时机

* 用户的频道属性发生变化，如频道昵称，或者身份组

##### 示例

```json
{
  "guild_id": "200000000",
  "joined_at": "2021-10-21T11:20:18+08:00",
  "nick": "",
  "op_user_id": "8834102668809967837",
  "roles": ["2"],
  "user": {
   "avatar": "http://thirdqq.qlogo.cn/g?b=oidb&k=IU4JJatZtNXCVrf44eshNg&s=0&t=1638261405",
   "bot": true,
   "id": "8834102668809967837",
   "username": "b站机器人"
  }
}
```

#### GUILD_MEMBER_REMOVE

##### 发送时机

* 用户离开频道

##### 示例

```json
{
    "guild_id": "200000000",
    "joined_at": "2021-10-21T11:20:18+08:00",
    "nick": "",
    "op_user_id": "100000000",
    "roles": [
      "1"
    ],
    "user": {
      "avatar": "http://thirdqq.qlogo.cn/g?b=oidb&k=IU4JJatZtNXCVrf44eshNg&s=0&t=1638261405",
      "bot": true,
      "id": "8834102668809967837",
      "username": "b站机器人"
    }
}
```

<a id="page-162"></a>

### 删除频道成员（server-inter/channel/role/member/delete_member.html）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/member/delete_member.html

#### 接口

```http
DELETE /guilds/{guild_id}/members/{user_id}
```

#### 功能描述

用于删除 `guild_id` 指定的频道下的成员 `user_id`。

* 需要使用的 `token` 对应的用户具备踢人权限。如果是机器人，要求被添加为管理员。
* 操作成功后，会触发**频道成员删除事件**。
* 无法移除身份为管理员的成员

注意

* 公域机器人暂不支持申请，仅私域机器人可用，选择私域机器人后默认开通。
* 注意: 开通后需要先将机器人从频道移除，然后重新添加，方可生效。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| add_blacklist | bool | 删除成员的同时，将该用户添加到频道黑名单中 |
| delete_history_msg_days | int | 删除成员的同时，撤回该成员的消息，可以指定撤回消息的时间范围 |

注：消息撤回时间范围仅支持固定的天数：`3`，`7`，`15`，`30`。 特殊的时间范围：`-1: 撤回全部消息`。默认值为`0`不撤回任何消息。

#### 返回

成功返回 HTTP 状态码 `204`。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```shell
DELETE /guilds/123456/members/112233
{
    "add_blacklist": true,
    "delete_history_msg_days": -1
}
```

<a id="page-160"></a>

### 获取频道成员详情

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/member/get_member.html

#### 接口

```http
GET /guilds/{guild_id}/members/{user_id}
```

#### 功能描述

用于获取 `guild_id` 指定的频道中 `user_id` 对应成员的详细信息。

#### Content-Type

```http
application/json
```

#### 返回

返回[Member](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/member/model.html#member) 成员对象。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```shell
GET /guilds/123456/members/112233
```

响应数据包

```json
{
  "user": {
    "id": "2823701233424295228",
    "username": "xxx",
    "avatar": "https://qqchannel-profile-1251316161.file.myqcloud.com/xxxxxxx",
    "bot": false,
    "union_openid": "",
    "union_user_account": ""
  },
  "nick": "",
  "roles": [
    "1"
  ],
  "joined_at": "2021-12-05T14:08:29+08:00"
}
```

<a id="page-169"></a>

### 获取频道成员列表（server-inter/channel/role/member/get_members.html）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/member/get_members.html

#### 接口

```http
GET /guilds/{guild_id}/members
```

#### 功能描述

用于获取 `guild_id` 指定的频道中所有成员的详情列表，支持分页。

注意

* 公域机器人暂不支持申请，仅私域机器人可用，选择私域机器人后默认开通。
* 注意: 开通后需要先将机器人从频道移除，然后重新添加，方可生效。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| after | string | 上一次回包中最后一个 member 的 user id， 如果是第一次请求填 0，默认为 0 |
| limit | uint32 | 分页大小，1-400，默认是 1。成员较多的频道尽量使用较大的 limit 值，以减少请求数 |

#### 返回

返回 [Member](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/member/model.html#member) 对象数组。

#### 有关返回结果的说明

1. 在每次翻页的过程中，可能会返回上一次请求已经返回过的`member`信息，需要调用方自己根据`user id`来进行去重。

2. 每次返回的`member`数量与`limit`不一定完全相等。翻页请使用最后一个`member`的`user id`作为下一次请求的after参数，直到回包为空，拉取结束。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求

```shell
GET /guilds/123456/members?limit=2
```

响应数据包

```json
[
  {
    "user": {
      "id": "xxxxxx",
      "username": "xxxx",
      "avatar": "xxxxxx",
      "bot": false,
      "public_flags": 0,
      "system": false,
      "union_openid": "xxxxxx",
      "union_user_account": ""
    },
    "nick": "",
    "roles": ["1"],
    "joined_at": "2021-12-09T15:53:41+08:00",
    "deaf": false,
    "mute": false,
    "pending": false
  },
  {
    "user": {
      "id": "xxxxxx",
      "username": "秦时明月",
      "avatar": "xxxxxx",
      "bot": false,
      "public_flags": 0,
      "system": false,
      "union_openid": "xxxxxx",
      "union_user_account": ""
    },
    "nick": "",
    "roles": ["4"],
    "joined_at": "2021-12-02T15:19:00+08:00",
    "deaf": false,
    "mute": false,
    "pending": false
  }
]
```

<a id="page-163"></a>

### 获取频道身份组成员列表

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/member/get_role_members.html

#### 接口

```http
GET /guilds/{guild_id}/roles/{role_id}/members
```

#### 功能描述

用于获取 `guild_id` 频道中指定`role_id`身份组下所有成员的详情列表，支持分页。

注意

* 公域机器人暂不支持申请，仅私域机器人可用，选择私域机器人后默认开通。
* 注意: 开通后需要先将机器人从频道移除，然后重新添加，方可生效。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| start_index | string | 将上一次回包中 next 填入， 如果是第一次请求填 0，默认为 0 |
| limit | uint32 | 分页大小，1-400，默认是 1。成员较多的频道尽量使用较大的 limit 值，以减少请求数 |

#### 返回

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| data | Member 对象数组 | 一组用户信息对象 |
| next | string | 下一次请求的分页标识 |

#### 有关返回结果的说明

每次返回的member数量与limit不一定完全相等。特定管理身份组下的成员可能存在一次性返回全部的情况

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求

```http
GET /guilds/123456/roles/4/members?limit=2
```

响应数据包

```json
{
  "data": [
    {
      "user": {
        "id": "xxx",
        "username": "xxx",
        "avatar": "xxx",
        "bot": false
      },
      "nick": "xxx",
      "joined_at": "2021-11-03T20:41:36+08:00"
    }
  ],
  "next": "0"
}
```

<a id="page-164"></a>

### 成员对象(Member)（server-inter/channel/role/member/model.html）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/member/model.html

#### Member

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| user | User | 用户的频道基础信息，只有成员相关接口中会填充此信息 |
| nick | string | 用户的昵称 |
| roles | string 数组 | 用户在频道内的身份组ID, 默认值可参考 DefaultRoles |
| joined_at | ISO8601 timestamp | 用户加入频道的时间 |

#### MemberWithGuildID

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| guild_id | string | 频道id |
| user | User | 用户的频道基础信息 |
| nick | string | 用户的昵称 |
| roles | string 数组 | 用户在频道内的身份 |
| joined_at | ISO8601 timestamp | 用户加入频道的时间 |

<a id="page-165"></a>

### 频道身份组对象(Role)

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/member/role_model.html

#### Role

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 身份组ID |
| name | string | 名称 |
| color | uint32 | ARGB的HEX十六进制颜色值转换后的十进制数值 |
| hoist | uint32 | 是否在成员列表中单独展示: 0-否, 1-是 |
| number | uint32 | 人数 |
| member_limit | uint32 | 成员上限 |

#### DefaultRoleIDs(系统默认生成下列身份组ID)

| 身份组ID默认值 | 描述 |
| --- | --- |
| 1 | 全体成员 |
| 2 | 管理员 |
| 4 | 群主/创建者 |
| 5 | 子频道管理员 |

<a id="page-168"></a>

### 频道指定成员禁言

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/speak/patch_guild_member_mute.html

#### 接口

```http
PATCH /guilds/{guild_id}/members/{user_id}/mute
```

#### 功能描述

用于禁言频道 `guild_id` 下的成员 `user_id`。

* 需要使用的 `token` 对应的用户具备管理员权限。如果是机器人，要求被添加为管理员。

该接口同样可用于解除禁言，具体使用见解除指定成员禁言。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| mute_end_timestamp | string | 禁言到期时间戳，绝对时间戳，单位：秒（与 mute_seconds 字段同时赋值的话，以该字段为准） |
| mute_seconds | string | 禁言多少秒（两个字段二选一，默认以 mute_end_timestamp 为准） |

##### 解除禁言

该接口同样支持**解除指定成员禁言**，将`mute_end_timestamp`或`mute_seconds`传值为字符串`'0'`即可。

#### 返回

成功返回 HTTP 状态码 `204`。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```json
{
  "mute_end_timestamp": "1641916800",
  "mute_seconds": "120"
}
```

<a id="page-167"></a>

### 频道全员禁言

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/speak/patch_guild_mute.html

#### 接口

```http
PATCH /guilds/{guild_id}/mute
```

#### 功能描述

用于将频道的全体成员（非管理员）禁言。

* 需要使用的 `token` 对应的用户具备管理员权限。如果是机器人，要求被添加为管理员。

该接口同样可用于解除禁言，具体使用见解除全员禁言。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| mute_end_timestamp | string | 禁言到期时间戳，绝对时间戳，单位：秒（与 mute_seconds 字段同时赋值的话，以该字段为准） |
| mute_seconds | string | 禁言多少秒（两个字段二选一，默认以 mute_end_timestamp 为准） |

##### 解除禁言

该接口同样支持**解除全员禁言**，将`mute_end_timestamp`或`mute_seconds`传值为字符串`'0'`即可。

#### 返回

成功返回 HTTP 状态码 `204`。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```json
{
  "mute_end_timestamp": "1641916800",
  "mute_seconds": "120"
}
```

<a id="page-170"></a>

### 频道批量成员禁言

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/speak/patch_guild_mute_multi_member.html

#### 接口

```http
PATCH /guilds/{guild_id}/mute
```

#### 功能描述

用于将频道的指定批量成员（非管理员）禁言。

* 需要使用的 `token` 对应的用户具备管理员权限。如果是机器人，要求被添加为管理员。

该接口同样可用于批量解除禁言，具体使用见批量解除禁言。

#### Content-Type

```http
application/json
```

#### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| mute_end_timestamp | string | 禁言到期时间戳，绝对时间戳，单位：秒（与 mute_seconds 字段同时赋值的话，以该字段为准） |
| mute_seconds | string | 禁言多少秒（两个字段二选一，默认以 mute_end_timestamp 为准） |
| user_ids | string列表 | 禁言成员的user_id列表，即 User 的id |

##### 批量解除禁言

该接口同样支持**批量解除禁言**，将`mute_end_timestamp`或`mute_seconds`传值为字符串`'0'`即可，及需要批量解除禁言的成员的`user_id` 列表`user_ids`。

#### 返回

成功返回 HTTP 状态码 `200`，并返回设置成功的成员`user_ids`。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```json
{
  "mute_end_timestamp": "1641916800",
  "mute_seconds": "120",
  "user_ids": ["1201318637970874066","1201318637970874067"]
}
```

响应数据包

```json
{
  "user_ids": ["1201318637970874066"]
}
```

<a id="page-172"></a>

### 获取频道消息频率的设置详情

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/speak/setting/message_setting.html

#### 接口

```http
GET /guilds/{guild_id}/message/setting
```

#### 功能描述

用于获取机器人在频道 `guild_id` 内的消息频率设置。

#### Content-Type

```http
application/json
```

#### 返回

返回[MessageSetting](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/speak/setting/model.html#MessageSetting) 对象。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

响应数据包

```json
{
  "disable_create_dm": true,
  "disable_push_msg": false,
  "channel_ids": [
    "1146313",
    "2651849",
    "2651149"
  ],
  "channel_push_max_num": 12
}
```

<a id="page-173"></a>

### 频道消息频率设置对象 (MessageSetting)

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/speak/setting/model.html

#### MessageSetting

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| disable_create_dm | string | 是否允许创建私信 |
| disable_push_msg | string | 是否允许发主动消息 |
| channel_ids | string 数组 | 子频道 id 数组 |
| channel_push_max_num | uint32 | 每个子频道允许主动推送消息最大消息条数 |

<a id="sec-6"></a>

## 七、菜单与面板

<a id="page-174"></a>

### 自定义菜单与指令面板

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/menu-panel/

机器人可在单聊场景下配置**自定义菜单**，在单聊、群聊、文字子频道、频道私信场景下配置**指令面板**，帮助用户更便捷地发现和使用机器人能力。

| 自定义菜单 | 指令面板 |
| --- | --- |
|  |  |

#### 自定义菜单

自定义菜单展示在机器人单聊窗口底部，支持开关、发送消息、链接跳转、含子菜单的折叠项等按钮类型，设置后对所有用户生效。

相关接口：

* [查询全局自定义菜单](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_menu.get.html)
* [修改全局自定义菜单](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_menu.put.html)

#### 指令面板

指令面板以面板形式展示指令或链接，支持按 c2c（单聊）、group（群聊）、channel（文字子频道）、dm（频道私信）场景生效，并可指定用户/群生效。

相关接口：

* [查询指令面板列表](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels.get.html)
* [创建指令面板](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels.post.html)
* [查询指令面板详情](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels_panel_id.get.html)
* [修改指令面板](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels_panel_id.put.html)
* [删除指令面板](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels_panel_id.delete.html)
* [修改指令面板关联对象](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels_panel_id_target.put.html)

<a id="sec-7"></a>

## 八、用户接口

<a id="page-187"></a>

### 用户模块

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/user/

说明

开放平台支持的功能设置的配置项：

* 添加好友后的破冰消息文案；
* 主动消息变更后自动推送给用户的消息文案；

<a id="page-190"></a>

### 用户管理

> 该页面为分组/索引页，无独立正文内容。

原链接：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/user/manage/

<a id="page-191"></a>

### 事件

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/server-inter/user/manage/event.html

#### 用户添加机器人

* **基本概况**

| 基本 |  |
| --- | --- |
| intents | 1&lt;&lt;25 |
| 事件类型 | FRIEND_ADD |
| 触发场景 | 用户添加机器人为'好友'到消息列表 |
| 权限要求 | 暂无 |
| 推送方式 | Websocket |

* **事件字段**

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| timestamp | int | 添加时间戳 |
| openid | string | 用户 openid |
| scene | int | 加好友场景值，详见定义 |
| scene_param | string | 开发者自定义的回调数据（callback_data） |

* **场景值说明**

| scene 场景值 | 说明 |
| --- | --- |
| 1000 | 缺省默认值 |
| 1001 | 网络搜索（全部tab） |
| 1002 | 网络搜索（机器人tab） |
| 1003 | 群场景 |
| 1004 | 空间场景 |
| 2001 | 站内分享资料页 |
| 2002 | 站外分享资料页 |
| 2003 | 开发者生成的分享链接（站内） |
| 2004 | 开发者生成的分享链接（站外） |

* **事件示例**

```json
{
  "openid": "E4F4AEA33253A2797FB897C50B81D7ED",
  "timestamp": 1699240365,
  "scene": 1000,
  "scene_param": ""
}
```

#### 用户删除机器人

* **基本概况**

| 基本 |  |
| --- | --- |
| intents | 1&lt;&lt;25 |
| 事件类型 | FRIEND_DEL |
| 触发场景 | 用户删除机器人'好友' |
| 权限要求 | 暂无 |
| 推送方式 | Websocket |

* **事件字段**

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| timestamp | int | 删除时间戳 |
| openid | string | 用户openid |

* **事件示例**

```json
{
	"openid": "E4F4AEA33253A2797FB897C50B81D7ED",
	"timestamp": 1699240328
}
```

#### 拒绝机器人主动消息

* **基本概况**

| 基本 |  |
| --- | --- |
| intents | 1&lt;&lt;25 |
| 事件类型 | C2C_MSG_REJECT |
| 触发场景 | 用户在机器人资料卡手动关闭"主动消息"推送 |
| 权限要求 | 暂无 |
| 推送方式 | Websocket |

* **事件字段**

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| timestamp | int | 操作时间戳 |
| openid | string | 用户 openid |

* **事件示例**

```json
{
	"openid": "E4F4AEA33253A2797FB897C50B81D7ED",
	"timestamp": 1699240599
}
```

#### 允许机器人主动消息

* **基本概况**

| 基本 |  |
| --- | --- |
| intents | 1&lt;&lt;25 |
| 事件类型 | C2C_MSG_RECEIVE |
| 触发场景 | 用户在机器人资料卡手动开启"主动消息"推送开关 |
| 权限要求 | 暂无 |
| 推送方式 | Websocket |

* **事件字段**

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| timestamp | int | 操作时间戳 |
| openid | string | 用户 openid |

* **事件示例**

```json
{
	"openid": "E4F4AEA33253A2797FB897C50B81D7ED",
	"timestamp": 1699240617
}
```

<a id="sec-8"></a>

## 九、开放接口 V2（自动生成接口文档）

<a id="page-0"></a>

### 接口文档索引

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/

#### 接口

##### 消息/单聊消息

* [DELETE /v2/users/{user_openid}/messages/{message_id}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_messages_message_id.delete.html) — 撤回单聊消息
* [POST /v2/users/{user_openid}/messages](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_messages.post.html) — 发送单聊消息
* [POST /v2/users/{user_openid}/stream_messages](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_stream_messages.post.html) — 流式发送单聊消息

##### 消息/群消息

* [DELETE /v2/groups/{group_openid}/messages/{message_id}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages_message_id.delete.html) — 撤回群聊消息
* [POST /v2/groups/{group_openid}/messages](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages.post.html) — 发送群聊消息

##### 消息/富媒体

* [POST /v2/groups/{group_openid}/files](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_files.post.html) — 群聊富媒体上传
* [POST /v2/users/{user_openid}/files](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_files.post.html) — 单聊富媒体上传
* [POST /v2/groups/{group_id}/upload_part_finish](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_id_upload_part_finish.post.html) — 群聊分片上传完成
* [POST /v2/users/{user_id}/upload_part_finish](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_id_upload_part_finish.post.html) — 单聊分片上传完成
* [POST /v2/groups/{group_id}/upload_prepare](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_id_upload_prepare.post.html) — 群聊富媒体预上传
* [POST /v2/users/{user_id}/upload_prepare](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_id_upload_prepare.post.html) — 单聊富媒体预上传

##### 互动/自定义菜单

* [GET /v2/menu](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_menu.get.html) — 查询全局自定义菜单
* [PUT /v2/menu](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_menu.put.html) — 修改全局自定义菜单

##### 互动/指令面板

* [GET /v2/panels](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels.get.html) — 查询指令面板列表
* [POST /v2/panels](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels.post.html) — 创建指令面板
* [PUT /v2/panels/{panel_id}/target](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels_panel_id_target.put.html) — 修改指令面板关联对象
* [GET /v2/panels/{panel_id}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels_panel_id.get.html) — 查询指令面板详情
* [PUT /v2/panels/{panel_id}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels_panel_id.put.html) — 修改指令面板
* [DELETE /v2/panels/{panel_id}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels_panel_id.delete.html) — 删除指令面板

##### 互动/互动回调

* [PUT /interactions/{interaction_id}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/interactions_interaction_id.put.html) — 互动事件响应

##### QQ频道/频道管理

* [GET /guilds/{guild_id}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/guilds_guild_id.get.html) — 获取频道详情
* [GET /channels/{channel_id}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/channels_channel_id.get.html) — 获取子频道详情
* [PATCH /channels/{channel_id}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/channels_channel_id.patch.html) — 修改子频道
* [DELETE /channels/{channel_id}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/channels_channel_id.delete.html) — 删除子频道
* [GET /guilds/{guild_id}/channels](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/guilds_guild_id_channels.get.html) — 获取子频道列表
* [POST /guilds/{guild_id}/channels](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/guilds_guild_id_channels.post.html) — 创建子频道

##### 用户/机器人

* [GET /users/@me](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/users_me.get.html) — 获取机器人详情
* [GET /users/@me/guilds](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/users_me_guilds.get.html) — 获取机器人频道列表
* [GET /v2/users/{user_openid}/info](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_info.get.html) — 获取用户基本信息

##### 用户/网关

* [GET /gateway](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/gateway.get.html) — 获取通用 WSS 接入点

##### 用户/机器人管理

* [POST /v2/generate_url_link](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_generate_url_link.post.html) — 生成分享链接

##### QQ群/群信息

* [GET /v2/groups/{group_openid}/info](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_info.get.html) — 获取群基本信息
* [GET /v2/groups/{group_openid}/announces](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_announces.get.html) — 查询群公告列表
* [GET /v2/groups/{group_openid}/bot_state](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_bot_state.get.html) — 获取机器人群内状态

##### QQ群/群成员

* [GET /v2/groups/{group_openid}/members](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_members.get.html) — 获取群成员列表
* [GET /v2/groups/{group_openid}/members/{member_openid}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_members_member_openid.get.html) — 获取群成员信息
* [POST /v2/groups/{group_openid}/batch_remove_members](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_batch_remove_members.post.html) — 群成员批量移除

##### QQ群/入群申请

* [GET /v2/groups/{group_openid}/join_request_list](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_join_request_list.get.html) — 入群申请列表拉取
* [POST /v2/groups/{group_openid}/approval_join_request/{member_openid}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_approval_join_request_member_openid.post.html) — 入群申请审批
* [POST /v2/groups/join_approval_strategy](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy.post.html) — 创建入群自动审批策略
* [PATCH /v2/groups/join_approval_strategy/{strategy_id}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy_strategy_id.patch.html) — 修改入群自动审批策略
* [POST /v2/groups/join_approval_strategy/{strategy_id}/execute](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy_strategy_id_execute.post.html) — 执行入群自动审批策略
* [POST /v2/groups/join_approval_strategy/{strategy_id}/whitelist_users](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy_strategy_id_whitelist_users.post.html) — 修改入群自动审批策略的白名单号码
* [GET /v2/groups/join_approval_strategy](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy.get.html) — 查询入群自动审批策略列表
* [DELETE /v2/groups/join_approval_strategy/{strategy_id}](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy_strategy_id.delete.html) — 删除入群自动审批策略

##### QQ群/群黑名单

* [GET /v2/groups/{group_openid}/member_blacklist](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_member_blacklist.get.html) — 群黑名单查询
* [POST /v2/groups/{group_openid}/member_blacklist](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_member_blacklist.post.html) — 群黑名单操作

##### QQ群/群禁言

* [GET /v2/groups/{group_openid}/restrict_chat_setting](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_restrict_chat_setting.get.html) — 查询群禁言状态
* [POST /v2/groups/{group_openid}/restrict_chat_setting](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_restrict_chat_setting.post.html) — 设置群成员禁言

#### 事件

##### 通用/互动

* [INTERACTION_CREATE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/interaction_create.html) — 互动事件

##### 通用/订阅消息

* [SUBSCRIBE_MESSAGE_STATUS](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/subscribe_message_status.html) — 订阅消息授权状态变更

##### 好友/好友关系

* [FRIEND_ADD](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/friend_add.html) — 用户添加好友
* [FRIEND_DEL](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/friend_del.html) — 用户删除好友

##### 消息/单聊消息

* [C2C_MESSAGE_CREATE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/c2c_message_create.html) — 单聊消息事件

##### 好友/消息接收开关

* [C2C_MSG_RECEIVE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/c2c_msg_receive.html) — 单聊消息接收开启
* [C2C_MSG_REJECT](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/c2c_msg_reject.html) — 单聊消息接收关闭

##### QQ群/机器人

* [GROUP_ADD_ROBOT](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_add_robot.html) — 机器人加入群聊
* [GROUP_DEL_ROBOT](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_del_robot.html) — 机器人退出群聊
* [GROUP_BOT_PROACTIVE_MSG_CHANGE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_bot_proactive_msg_change.html) — 机器人主动消息开关变更
* [GROUP_BOT_RECV_SCOPE_CHANGE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_bot_recv_scope_change.html) — 机器人接收消息范围变更
* [GROUP_BOT_PERMISSION_CHANGE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_bot_permission_change.html) — 机器人管理员权限变更
* [GROUP_JOIN_REQUEST](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_join_request.html) — 用户申请加群事件

##### QQ群/消息接收开关

* [GROUP_MSG_RECEIVE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_msg_receive.html) — 群聊消息接收开启【已下线】
* [GROUP_MSG_REJECT](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_msg_reject.html) — 群聊消息接收关闭【已下线】

##### 消息/群聊消息

* [GROUP_AT_MESSAGE_CREATE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_at_message_create.html) — 群@机器人消息
* [GROUP_MESSAGE_CREATE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_message_create.html) — 群消息（全量模式）

##### QQ群/群成员

* [GROUP_MEMBER_ADD](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_member_add.html) — 群成员加入
* [GROUP_MEMBER_REMOVE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_member_remove.html) — 群成员退出
* [GROUP_MEMBER_ROLE_CHANGE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_member_role_change.html) — 群成员角色变更

##### QQ频道/频道管理

* [GUILD_CREATE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/guild_create.html) — 频道创建
* [GUILD_UPDATE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/guild_update.html) — 频道更新
* [GUILD_DELETE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/guild_delete.html) — 频道解散
* [CHANNEL_CREATE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/channel_create.html) — 子频道创建
* [CHANNEL_UPDATE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/channel_update.html) — 子频道更新
* [CHANNEL_DELETE](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/channel_delete.html) — 子频道删除

<a id="page-3"></a>

### 删除子频道

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/channels_channel_id.delete.html

删除子频道。需要管理员权限。成功返回 HTTP 200。

需要管理员权限。私域接口，删除成功后会触发 CHANNEL_DELETE 事件。子频道删除后无法恢复。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /channels/{channel_id} |
| HTTP Method | DELETE |
| 接口频率限制 | 50 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| channel_id | string | 是 |  |

##### 请求示例

**示例1**

```text
DELETE /channels/123456
```

#### 响应

无

#### 响应示例

**示例1**

```json
{}
```

<a id="page-2"></a>

### 获取子频道详情

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/channels_channel_id.get.html

获取指定子频道的基本信息。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /channels/{channel_id} |
| HTTP Method | GET |
| 接口频率限制 | 50 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| channel_id | string | 是 |  |

##### 请求示例

**示例1**

```text
GET /channels/123456
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 子频道 ID |
| guild_id | string | 所属频道 ID |
| name | string | 子频道名 |
| type | integer | 子频道类型: 0=文字, 2=语音, 4=分组, 10005=直播, 10006=应用, 10007=论坛 |
| sub_type | integer | 子频道子类型（文字子频道）: 0=闲聊, 1=公告, 2=攻略, 3=开黑 |
| position | integer | 排序值，从 1 开始 |
| parent_id | string | 所属分组 ID（仅子频道有效） |
| owner_id | string | 创建人 ID |
| private_type | integer | 子频道私密类型: 0=公开, 1=群主管理员可见, 2=群主管理员+指定成员 |
| speak_permission | integer | 子频道发言权限: 0=无效, 1=所有人, 2=群主管理员+指定成员 |
| application_id | string | 应用子频道标识 |
| permissions | string | 用户拥有的子频道权限 |

#### 响应示例

**示例1**

```json
{
  "id": "123456",
  "guild_id": "123456789012345678",
  "name": "文字交流区",
  "type": 0,
  "sub_type": 0,
  "position": 1,
  "parent_id": "0",
  "owner_id": "123456789012345678",
  "private_type": 0,
  "speak_permission": 1,
  "permissions": "0"
}
```

<a id="page-4"></a>

### 修改子频道

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/channels_channel_id.patch.html

修改子频道信息。需要管理员权限。

需要管理员权限。私域接口，只需传入要修改的字段，修改成功后会触发 CHANNEL_UPDATE 事件。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /channels/{channel_id} |
| HTTP Method | PATCH |
| 接口频率限制 | 50 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| channel_id | string | 是 |  |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| name | string | 否 | 子频道名 |
| position | integer | 否 | 排序 |
| parent_id | string | 否 | 分组 ID |
| private_type | integer | 否 | 私密类型 |
| speak_permission | integer | 否 | 发言权限 |

##### 请求示例

**修改子频道名称和排序**

```text
PATCH /channels/123456
{
  "name": "公告区（已改名）",
  "position": 5,
  "parent_id": "0"
}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 子频道 ID |
| guild_id | string | 所属频道 ID |
| name | string | 子频道名 |
| type | integer | 子频道类型: 0=文字, 2=语音, 4=分组, 10005=直播, 10006=应用, 10007=论坛 |
| sub_type | integer | 子频道子类型（文字子频道）: 0=闲聊, 1=公告, 2=攻略, 3=开黑 |
| position | integer | 排序值，从 1 开始 |
| parent_id | string | 所属分组 ID（仅子频道有效） |
| owner_id | string | 创建人 ID |
| private_type | integer | 子频道私密类型: 0=公开, 1=群主管理员可见, 2=群主管理员+指定成员 |
| speak_permission | integer | 子频道发言权限: 0=无效, 1=所有人, 2=群主管理员+指定成员 |
| application_id | string | 应用子频道标识 |
| permissions | string | 用户拥有的子频道权限 |

#### 响应示例

**示例1**

```json
{
  "id": "123456",
  "guild_id": "123456789012345678",
  "name": "公告区（已改名）",
  "type": 0,
  "sub_type": 0,
  "position": 5,
  "parent_id": "0",
  "owner_id": "123456789012345678",
  "private_type": 0,
  "speak_permission": 1
}
```

<a id="page-5"></a>

### 获取通用 WSS 接入点（autogen/api/gateway.get.html）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/gateway.get.html

获取 WSS 接入地址，通过该地址可建立 WebSocket 长连接。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /gateway |
| HTTP Method | GET |
| 接口频率限制 | 2 QPM / 10 QPM burst |

##### 请求示例

**获取通用WSS接入点**

```text
GET /gateway
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| url | string | WebSocket 连接地址 |

#### 响应示例

**获取WSS网关地址成功**

```json
{
  "url": "wss://qqbot-api.example.com/websocket"
}
```

<a id="page-7"></a>

### 获取频道详情

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/guilds_guild_id.get.html

获取指定频道的基本信息。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /guilds/{guild_id} |
| HTTP Method | GET |
| 接口频率限制 | 50 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| guild_id | string | 是 |  |

##### 请求示例

**示例1**

```text
GET /guilds/123456789012345678
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 频道 ID |
| name | string | 频道名称 |
| icon | string | 频道头像 URL |
| owner_id | string | 创建者用户 ID |
| owner | boolean | 当前机器人是否为创建者 |
| member_count | integer | 成员数 |
| max_members | integer | 最大成员数 |
| description | string | 频道描述 |
| joined_at | string | 加入时间，ISO8601 格式 |

#### 响应示例

**示例1**

```json
{
  "id": "123456789012345678",
  "name": "技术交流频道",
  "icon": "https://thirdqq.qlogo.cn/0",
  "owner_id": "123456789012345678",
  "owner": false,
  "member_count": 100,
  "max_members": 1000,
  "description": "专注于技术分享与交流的频道",
  "joined_at": "2026-01-01T00:00:00+08:00"
}
```

<a id="page-6"></a>

### 获取子频道列表

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/guilds_guild_id_channels.get.html

获取指定频道下的子频道列表。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /guilds/{guild_id}/channels |
| HTTP Method | GET |
| 接口频率限制 | 50 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| guild_id | string | 是 |  |

##### 请求示例

**示例1**

```text
GET /guilds/123456789012345678/channels
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| channels | [] Channel |  |

**Channel**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 子频道 ID |
| guild_id | string | 所属频道 ID |
| name | string | 子频道名 |
| type | integer | 子频道类型: 0=文字, 2=语音, 4=分组, 10005=直播, 10006=应用, 10007=论坛 |
| sub_type | integer | 子频道子类型（文字子频道）: 0=闲聊, 1=公告, 2=攻略, 3=开黑 |
| position | integer | 排序值，从 1 开始 |
| parent_id | string | 所属分组 ID（仅子频道有效） |
| owner_id | string | 创建人 ID |
| private_type | integer | 子频道私密类型: 0=公开, 1=群主管理员可见, 2=群主管理员+指定成员 |
| speak_permission | integer | 子频道发言权限: 0=无效, 1=所有人, 2=群主管理员+指定成员 |
| application_id | string | 应用子频道标识 |
| permissions | string | 用户拥有的子频道权限 |

#### 响应示例

**示例1**

```json
[
  {
    "id": "123456",
    "guild_id": "123456789012345678",
    "name": "文字交流区",
    "type": 0,
    "sub_type": 0,
    "position": 1,
    "parent_id": "0",
    "owner_id": "123456789012345678",
    "private_type": 0,
    "speak_permission": 1
  },
  {
    "id": "123457",
    "guild_id": "123456789012345678",
    "name": "语音聊天室",
    "type": 2,
    "sub_type": 0,
    "position": 2,
    "parent_id": "0",
    "owner_id": "123456789012345678",
    "private_type": 0,
    "speak_permission": 1
  }
]
```

<a id="page-8"></a>

### 创建子频道

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/guilds_guild_id_channels.post.html

在指定频道下创建子频道。需要管理员权限。

需要管理员权限。私域接口，创建成功后会触发 CHANNEL_CREATE 事件。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /guilds/{guild_id}/channels |
| HTTP Method | POST |
| 接口频率限制 | 50 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| guild_id | string | 是 |  |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| name | string | 否 | 子频道名称 |
| type | integer | 否 | 子频道类型 |
| sub_type | integer | 否 | 子频道子类型 |
| position | integer | 否 | 排序值（分组类型必须 &gt;= 2） |
| parent_id | string | 否 | 所属分组 ID |
| private_type | integer | 否 | 私密类型 |
| private_user_ids | []string | 否 | 私密成员 ID 列表 |
| speak_permission | integer | 否 | 发言权限 |
| application_id | string | 否 | 应用子频道 AppID |

##### 请求示例

**创建文字子频道**

```text
POST /guilds/123456789012345678/channels
{
  "name": "公告区",
  "type": 0,
  "sub_type": 1,
  "position": 3,
  "parent_id": "0",
  "private_type": 0,
  "speak_permission": 1
}
```

**创建语音子频道**

```text
POST /guilds/123456789012345678/channels
{
  "name": "开黑房",
  "type": 2,
  "sub_type": 3,
  "position": 4,
  "parent_id": "0"
}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 子频道 ID |
| guild_id | string | 所属频道 ID |
| name | string | 子频道名 |
| type | integer | 子频道类型: 0=文字, 2=语音, 4=分组, 10005=直播, 10006=应用, 10007=论坛 |
| sub_type | integer | 子频道子类型（文字子频道）: 0=闲聊, 1=公告, 2=攻略, 3=开黑 |
| position | integer | 排序值，从 1 开始 |
| parent_id | string | 所属分组 ID（仅子频道有效） |
| owner_id | string | 创建人 ID |
| private_type | integer | 子频道私密类型: 0=公开, 1=群主管理员可见, 2=群主管理员+指定成员 |
| speak_permission | integer | 子频道发言权限: 0=无效, 1=所有人, 2=群主管理员+指定成员 |
| application_id | string | 应用子频道标识 |
| permissions | string | 用户拥有的子频道权限 |

#### 响应示例

**示例1**

```json
{
  "id": "123458",
  "guild_id": "123456789012345678",
  "name": "公告区",
  "type": 0,
  "sub_type": 1,
  "position": 3,
  "parent_id": "0",
  "owner_id": "123456789012345678",
  "private_type": 0,
  "speak_permission": 1
}
```

<a id="page-9"></a>

### 互动事件响应

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/interactions_interaction_id.put.html

收到 INTERACTION_CREATE 事件后需调用此接口回应，告知 QQ 后台事件已收到。 否则客户端会一直处于 loading 状态直到超时。

仅 type=11（消息按钮）和 type=12（快捷菜单）的互动事件需要调用此接口回应，其他类型无需回应（调用也不会报错）。需在事件触发的有效时间内回应，超时后 interaction_id 失效。同一 interaction_id 只能回应一次。code=0 时，对于 type=14（清空会话），后台会下发会话已清空小灰条提示用户。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /interactions/{interaction_id} |
| HTTP Method | PUT |
| 接口频率限制 | 50 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| interaction_id | string | 是 | 互动事件 ID，从 INTERACTION_CREATE 事件的 d.id 字段获取，注意该 ID 不带“INTERACTION_CREATE:”前缀 |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| code | integer | 否 | 回调结果。0=成功, 1=操作失败, 2=操作频繁, 3=重复操作, 4=没有权限, 5=仅管理员操作 |

##### 请求示例

**互动事件响应**

```text
PUT /interactions/a1b2c3d4-e5f6-7890-abcd-ef1234567890
{
  "code": 0
}
```

#### 响应

无

#### 响应示例

**成功**

```json
{}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 630001 | param invalid | 请检查请求参数是否正确 |
| 630002 | get appid failed | 请检查 Authorization Header 是否正确 |
| 630003 | appid invalid | AppID 与 interaction_id 不匹配，请确认使用正确的 Bot Token |
| 630004 | set interaction data failed | 请稍后重试 |
| 630005 | get interaction data failed | 请稍后重试 |
| 630006 | get header appid failed | 请检查请求 Header |
| 630007 | data too large | 请减小请求体大小 |
| 630008 | interaction preprocess failed | 请检查请求参数 |

<a id="page-10"></a>

### 获取机器人详情

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/users_me.get.html

获取当前用户（机器人）的详情信息。

* union_openid 和 union_user_account 需特殊申请并配置后才会返回
* 这两个字段仅在单独拉取 member 信息时提供

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /users/@me |
| HTTP Method | GET |
| 接口频率限制 | 50 QPS |

##### 请求示例

**获取当前用户信息**

```text
GET /users/@me
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 用户 ID |
| username | string | 用户名 |
| avatar | string | 头像 URL |
| bot | boolean | 是否为机器人 |
| union_openid | string | 跨应用统一用户 OpenID（需特殊申请） |
| union_user_account | string | 跨应用统一用户账号（需特殊申请） |

#### 响应示例

**获取当前用户信息成功**

```json
{
  "id": "5777414462219517083",
  "username": "阳光小助手",
  "avatar": "https://thirdqq.qlogo.cn/g?b=oidb&k=AbCdEfGhIjKlMnOpQrStUv&kti=xyzABC&s=0&t=1781676795",
  "bot": true,
  "union_openid": "9F2E872045CCCC5948BEAF5B5FCCDF22",
  "union_user_account": "",
  "share_url": "https://qun.qq.com/qunpro/robot/qunshare?robot_uin=3889007780&robot_appid=102083127&biz_type=0",
  "welcome_msg": "欢迎加入我们的群聊"
}
```

<a id="page-11"></a>

### 获取机器人频道列表

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/users_me_guilds.get.html

获取当前用户（机器人）所加入的频道列表，支持分页。 Bot Token 获取机器人数据，Bearer Token 获取用户数据。

* limit 默认 100，最大 100

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /users/@me/guilds |
| HTTP Method | GET |
| 接口频率限制 | 50 QPS |

##### 查询参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| before | string | 否 | 读取此 guild_id 之前的数据。设置时先反序再分页 |
| after | string | 否 | 读取此 guild_id 之后的数据。与 before 同时设置时 after 无效 |
| limit | integer | 否 | 每次拉取条数，默认 100，最大 100 |

##### 请求示例

**获取当前用户频道列表**

```text
GET /users/@me/guilds?limit=20
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| guilds | [] GuildInfo |  |

**GuildInfo**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 频道 ID |
| name | string | 频道名称 |
| icon | string | 频道头像 URL |
| owner_id | string | 频道创建者 ID |
| owner | boolean | 当前用户是否为频道创建者 |
| joined_at | string | 加入时间，ISO8601 格式 |
| member_count | integer | 频道成员数 |
| max_members | integer | 频道成员上限 |
| description | string | 频道简介 |

#### 响应示例

**获取机器人加入的频道列表成功**

```json
[
  {
    "id": "2452178231489345741",
    "name": "读书分享会",
    "icon": "https://groupprohead.gtimg.cn/11259151665662004/40?t=1667468494556",
    "owner_id": "17481532452010052342",
    "owner": false,
    "joined_at": "2025-01-09T15:17:23+08:00",
    "member_count": 6,
    "max_members": 5000000,
    "description": "一起读书，共同成长"
  },
  {
    "id": "16038617105584902418",
    "name": "英语学习角",
    "icon": "https://groupprohead.gtimg.cn/76199361644746202/40?t=1655214551877",
    "owner_id": "12015059872407927338",
    "owner": false,
    "joined_at": "2026-05-12T20:39:33+08:00",
    "member_count": 35,
    "max_members": 5000000,
    "description": "分享英语学习资源，欢迎爱学习的伙伴来交流"
  },
  {
    "id": "9160663460093593400",
    "name": "早起打卡群",
    "icon": "https://groupprohead.gtimg.cn/89330271757059034/40?t=1781084183385",
    "owner_id": "1570904394246748593",
    "owner": true,
    "joined_at": "2026-05-15T10:57:07+08:00",
    "member_count": 13,
    "max_members": 10000,
    "description": "每天早起打卡，养成好习惯"
  }
]
```

<a id="page-194"></a>

### 获取用户基本信息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_info.get.html

获取指定 openid 的用户信息。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/users/{user_openid}/info |
| HTTP Method | GET |
| 接口频率限制 | 10 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| user_openid | string | 是 | |

##### 请求示例

**GET /v2/users/CADF012424CB537DDBC9950A90732538/info**

```text
GET /v2/users/CADF012424CB537DDBC9950A90732538/info
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| union_openid | string | 跨应用关联用户openid，当绑定了3方应用时有效 |
| username | string | 用户名 |
| avatar | string | 用户头像原图 |
| allow_proactive_msg | boolean | 是否接收主动推送。true: 接受主动推送 |

> 本机注解：展示/存储用户头像时优先按 `https://q.qlogo.cn/qqapp/{AppID}/{user_openid}/640` 拼接，接口返回的 `avatar` 仅作兜底。

#### 响应示例

**用户没有开启主动消息返回**

```json
{
  "username": "笑😊心❤️",
  "allow_proactive_msg": false,
  "avatar": "https://thirdqq.qlogo.cn/bqqthird?key=AwviarjcoNVXmyUAEwW0xtGErhFibuWOzWYdUST20wEvz18MYo293c78BvRFt2s5Is&kti=avZwqQAAAAI&s=640"
}
```

**用户开启了主动消息返回**

```json
{
  "username": "笑😊心❤️",
  "allow_proactive_msg": true,
  "avatar": "https://thirdqq.qlogo.cn/bqqthird?key=AwviarjcoNVXmyUAEwW0xtGErhFibuWOzWYdUST20wEvz18MYo293c78BvRFt2s5Is&kti=avZwqQAAAAI&s=640"
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 40184001 | 无好友关系 | 用户与机器人无好友关系，无法查询/发送消息 |

<a id="page-12"></a>

### 生成分享链接

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_generate_url_link.post.html

生成机器人分享链接，用于邀请用户添加机器人为好友。

生成带自定义参数的机器人分享链接，用于邀请用户添加机器人为好友。用户通过该链接添加机器人时，callback_data 参数会透传给开发者。callback_data 最长 32 字符。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/generate_url_link |
| HTTP Method | POST |
| 接口频率限制 | 50 QPS |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| callback_data | string | 否 | 回传给机器人后台的数据 |

##### 请求示例

**生成分享链接**

```text
POST /v2/generate_url_link
{
  "callback_data": "custom_data_123"
}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| data | Data |  |

**Data**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| url | string | 生成的分享链接 |

#### 响应示例

**生成分享链接成功**

```json
{
  "data": {
    "url": "https://qun.qq.com/qunpro/robot/qunshare?robot_appid=1234567890&robot_uin=12345678&data=xxx"
  }
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 10001 | 请求参数异常 | 请检查请求参数是否正确 |
| 10002 | 请求头异常 | 请检查请求头是否正确 |
| 10003 | 查询机器人信息异常 | 请确认机器人是否存在 |
| 10044 | 从协议头获取uin失败 | 请检查 Authorization Header 是否正确 |
| 11004 | 生成分享ARK失败 | 请稍后重试 |

<a id="page-13"></a>

### 群聊分片上传完成

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_id_upload_part_finish.post.html

通知服务端某个分片已上传完成。需在每片 PUT 成功后调用。全部分片完成后，用 upload_id 作为 MediaUpload 的 upload_id 字段调一次上传接口完成合并

分片上传第二步。每个分片 PUT 到预签名 URL 成功后调用，通知服务端该分片已上传完成。 全部分片完成后，携带 upload_id 调用 /v2/groups/{group_openid}/files 完成合并。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_id}/upload_part_finish |
| HTTP Method | POST |
| 接口频率限制 | 10 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_id | string | 是 | 群 OpenID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| upload_id | string | 否 | 上传任务 ID，来自预上传响应 |
| part_index | integer | 否 | 分片序号，对应 UploadPart.index |
| block_size | string | 否 | 该分块的实际大小（字节） |
| md5 | string | 否 | 该分片的 MD5 校验值 |

##### 请求示例

**通知分片 0 上传完成**

```text
POST /v2/groups/B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5/upload_part_finish
{
  "upload_id": "upload_a1b2c3d4e5f6",
  "part_index": 0,
  "block_size": "10485760",
  "md5": "c4d8c5f3a2b1e0f9a8b7c6d5e4f3a2b1"
}
```

#### 响应

无

#### 响应示例

**分片完成确认**

```json
{}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 850018 | 群被禁言或者机器人被禁言 | 请检查机器人是否被禁言 |
| 850019 | 不支持的文件格式 | 请检查 file_type 是否正确 |
| 850026 | 下载原始文件失败 | 请检查 URL 是否可访问或重试 |
| 850031 | 上传文件超过大小限制 | 请减小文件大小 |
| 850027 | 发送数据超时 | 请稍后重试 |
| 10000 | 不支持的操作 | 请检查请求参数 |
| 40093001 | 文件上传失败，请重试 | 分片转存 BDH 通道异常，请重试 |
| 40093002 | 超过今天发送文件容量上限 | 请明天再试或减少文件大小 |

<a id="page-14"></a>

### 群聊富媒体预上传

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_id_upload_prepare.post.html

大文件分片上传前的准备工作。返回 upload_id、分片预签名 URL 和上传配置。 后续将文件按 block_size 分片，逐片 PUT 到预签名 URL，每片完成后调用分片完成接口。

大文件分片上传第一步。传入文件大小、MD5/SHA1 校验值，服务端返回 upload_id 和各分片预签名 URL。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_id}/upload_prepare |
| HTTP Method | POST |
| 接口频率限制 | 10 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_id | string | 是 | 群 OpenID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| file_type | integer | 是 | 业务类型。1=图片, 2=视频, 3=语音, 4=文件 图片软限制 20MB, 视频软限制 30MB, 语音软限制 20MB, 文件软限制 200MB 超过软限制降级为文件类型，超过 200MB 硬限制报错 |
| file_size | string | 是 | 文件大小（字节） |
| file_name | string | 是 | 文件名 |
| md5 | string | 是 | 整个文件的 MD5 校验值 |
| sha1 | string | 是 | 整个文件的 SHA1 校验值 |
| md5_10m | string | 是 | 文件前 10002432 字节（约 10MB）的 MD5 校验值 |

##### 请求示例

**预上传视频文件**

```text
POST /v2/groups/B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5/upload_prepare
{
  "file_type": 2,
  "file_size": "31457280",
  "file_name": "demo.mp4",
  "md5": "d41d8cd98f00b204e9800998ecf8427e",
  "sha1": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
  "md5_10m": "c4d8c5f3a2b1e0f9a8b7c6d5e4f3a2b1"
}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| upload_id | string | 上传任务 ID，后续分片上传和完成合并时需携带 |
| block_size | string | 分块大小（字节），默认 5MB。客户端按此大小对文件分片 |
| parts | [] UploadPart | 分片列表，每个分片包含一个预签名上传 URL |
| upload_config | UploadConfig | 上传配置，由后台下发控制客户端上传行为 |

**UploadPart**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| index | integer | 分片序号，从 0 开始 |
| presigned_url | string | 预签名上传 URL，客户端通过 HTTP PUT 将分片数据上传到此 URL |
| block_size | string | 该分块的大小（字节） |

**UploadConfig**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| concurrency | integer | 上传并发数，默认 1 |
| retry_timeout | integer | 重试超时时间（秒），默认 300（5分钟） |
| retry_delay | integer | 重试延迟（秒），默认 1 |

#### 响应示例

**预上传成功（3 个分片）**

```json
{
  "upload_id": "upload_a1b2c3d4e5f6",
  "block_size": "10485760",
  "parts": [
    {
      "index": 0,
      "presigned_url": "https://cos.example.com/upload?partNumber=1&sign=aaa",
      "block_size": "10485760"
    },
    {
      "index": 1,
      "presigned_url": "https://cos.example.com/upload?partNumber=2&sign=bbb",
      "block_size": "10485760"
    },
    {
      "index": 2,
      "presigned_url": "https://cos.example.com/upload?partNumber=3&sign=ccc",
      "block_size": "10485760"
    }
  ],
  "upload_config": {
    "concurrency": 1,
    "retry_timeout": 300,
    "retry_delay": 1
  }
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 850018 | 群被禁言或者机器人被禁言 | 请检查机器人是否被禁言 |
| 850019 | 不支持的文件格式 | 请检查 file_type 是否正确 |
| 850026 | 下载原始文件失败 | 请检查 URL 是否可访问或重试 |
| 850031 | 上传文件超过大小限制 | 请减小文件大小 |
| 850027 | 发送数据超时 | 请稍后重试 |
| 10000 | 不支持的操作 | 请检查请求参数 |
| 40093001 | 文件上传失败，请重试 | 申请上传失败，请重试 |

<a id="page-16"></a>

### 入群申请审批

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_approval_join_request_member_openid.post.html

审批入群申请：approve 通过，decline 拒绝。

机器人需拥有群管理员身份。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_openid}/approval_join_request/{member_openid} |
| HTTP Method | POST |
| 接口频率限制 | 60 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_openid | string | 是 | 群OpenID |
| member_openid | string | 是 | 成员OpenID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| op | string | 是 | 审批动作：approve 通过，decline 拒绝 |
| join_request_id | string | 否 | 申请ID |
| reject_reason | string | 否 | 拒绝理由，op=decline 时可填 |
| add_to_member_blacklist | boolean | 否 | 是否同时加入群黑名单，默认 false, action=decline 时可填 |

##### 请求示例

**通过用户审批**

```text
POST /v2/groups/30584554AA2BF4E72BD3B8F27A70339D/approval_join_request/FE003FAF76C4817251FDC128A16753BB
{
  "op": "approve",
  "join_request_id": "AURi8Rr6MfGdUNedupWf2uV5XiayURHaetzwGyOdrj6mHYOsfJFkbe9u8UjCMpLTxUouwr1SJ9IGEbxlbzDi43hPS4rw64G4i2Y4nL4DTH50U15xKPZYRsXPB7WUxZOUdceNSAv_GJtO4ffSrVZIhQxknoPD2SDT"
}
```

**拒绝并拉黑**

```text
POST /v2/groups/30584554AA2BF4E72BD3B8F27A70339D/approval_join_request/FE003FAF76C4817251FDC128A16753BB
{
  "op": "decline",
  "join_request_id": "AVKiFWpdy0-q0rfCkpQFbWB9GvX7QPIe9hlsbVeO6TiurrZw1DHP0sXGnbUR4Xm79tKNpfl4zZynxeibVwwUD6h96RqiFB-4V6p5FKGXfqInOuQQSf5WwXr8lyIsn6yeaMwEI1KSuTTMBMNe6WN8bDtKg2REXTcF",
  "reject_reason": "示例拒绝：机器人自动拒绝",
  "add_to_member_blacklist": true
}
```

#### 响应

无

#### 响应示例

```json
{}
```

<a id="page-15"></a>

### 群成员批量移除

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_batch_remove_members.post.html

批量移除群成员，单次最多 20 个，可选择同时加入黑名单。

该能力正在内邀接入中，敬请期待

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_openid}/batch_remove_members |
| HTTP Method | POST |
| 接口频率限制 | 30 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_openid | string | 是 | 群OpenID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| member_openids | []string | 是 | 需要移除的成员 member_openid 列表，单次最多 20 个 |
| add_to_member_blacklist | boolean | 否 | 是否同时加入群黑名单，默认 false |

##### 请求示例

```text
POST /v2/groups/3E5D8A1F7B2C9E4D6A0F1B3C5D7E9F2A/batch_remove_members
{
    "member_openids": [
        "7A3B9C1D5E2F4A6B8C0D1E3F5A7B9C2D"
    ]
}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| remove_members_result | string | 成功时返回 success |
| add_to_member_blacklist_fail_openids | []string | 拉黑失败的 openid |

#### 响应示例

```json
{
    "remove_members_result": "success",
    "add_to_member_blacklist_fail_openids": []
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 11253 | 应用无接口访问权限 | 该接口仅白名单机器人可用，请联系平台运营申请权限 |

<a id="page-17"></a>

### 获取机器人群内状态

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_bot_state.get.html

获取机器人在指定群中的状态信息。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_openid}/bot_state |
| HTTP Method | GET |
| 接口频率限制 | 30 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_openid | string | 是 | 群OpenID |

##### 请求示例

**获取机器人群内状态**

```text
GET /v2/groups/3E5D8A1F7B2C9E4D6A0F1B3C5D7E9F2A/bot_state
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| member_openid | string | 机器人的 openid |
| joined_at | string | 入群时间戳（RFC3339格式） |
| allow_proactive_msg | boolean | 是否接收主动推送。true: 接受主动推送 |
| recv_msg_setting | string | 接受消息的类型：群内接收消息的设置：all、only_mention、mention_and_context |
| member_role | string | 群成员角色 member-普通成员，owner-群主，admin-管理员 |
| admin_permissions | []BotPermissionItem | 机器人管理员权限项及群主授权状态 |

**BotPermissionItem**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| permission | string | 权限项：remove_member / recall_others_message / at_all_members |
| group_authorized | boolean | 群主是否授权机器人使用该项 |

#### 响应示例

**获取机器人群内状态**

```json
{
  "member_openid": "7A3B9C1D5E2F4A6B8C0D1E3F5A7B9C2D",
  "joined_at": "2025-06-15T14:30:00+08:00",
  "allow_proactive_msg": false,
  "recv_msg_setting": "only_mention",
  "member_role": "admin",
  "admin_permissions": [
    {
      "permission": "remove_member",
      "group_authorized": true
    },
    {
      "permission": "recall_others_message",
      "group_authorized": true
    },
    {
      "permission": "at_all_members",
      "group_authorized": false
    }
  ]
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 11253 | 应用无接口访问权限 | 该接口仅白名单机器人可用，请联系平台运营申请权限 |

<a id="page-18"></a>

### 群聊富媒体上传

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_files.post.html

上传图片/视频/语音到群聊，返回 file_info 用于发送消息接口的 media 字段。 srv_send_msg=true 时直接发送消息并占用主动消息频次；false 时仅返回 file_info。 用群接口上传的文件仅能发送到群聊。 文件类型与大小限制:

* 1=图片(png/jpg): 软限制 20MB, 硬限制 200MB
* 2=视频(mp4): 软限制 30MB, 硬限制 200MB
* 3=语音(silk): 软限制 20MB, 硬限制 200MB
* 4=文件: 软限制 200MB, 硬限制 200MB 超过软限制会降级为文件类型上传，超过硬限制会报错。

支持三种上传方式，按实际文件大小和资源来源选择。

#### 一、支持的上传方式

| 方式 | 说明 | 限制 / 注意 |
| --- | --- | --- |
| URL 上传 | 传入 url，由平台下载并转存 | 服务端下载资源可能因网络等原因失败 |
| 分片上传合并 | 先通过 upload_prepare + upload_part_finish 完成分片上传，再携带 upload_id 调用本接口完成合并 | 推荐使用 |
| 直接上传二进制数据 | 直接传文件二进制内容 | 数据大小不能超过 5M，超过建议使用分片上传 |

#### 二、推荐流程：分片上传

1. 调用 `upload_prepare`，获取 `upload_id`、`block_size` 以及各分片的预签名 URL。
2. 按 `block_size` 将文件切分为多个分片，逐片通过 HTTP `PUT` 上传到对应的预签名 URL。
3. 每片 `PUT` 成功后，调用 `upload_part_finish` 通知服务端该分片上传完成。
4. 全部分片上传完成后，携带 `upload_id` 调用本接口完成合并，返回 `file_info`。

#### 三、注意事项

* URL 上传存在服务端下载失败的可能，若遇到下载失败，可先将资源下载到本地，再通过**直接上传二进制数据** 的方式上传。
* 二进制直传有 5M 大小上限，文件较大时请改用分片上传。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_openid}/files |
| HTTP Method | POST |
| 接口频率限制 | 50 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_openid | string | 是 | 群 OpenID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| file_type | integer | 否 | 媒体类型。1=图片, 2=视频, 3=语音, 4=文件 图片支持 png/jpg，视频支持 mp4，语音支持 silk,mp3,wav |
| url | string | 否 | 媒体资源的 URL，需以 http 开头，平台会下载并转存 分片上传合并时可为空 |
| srv_send_msg | boolean | 否 | true=直接发送消息并占用主动消息频次，返回中包含消息 ID false=仅返回 file_info，用于后续发送消息接口的 media 字段 |
| upload_id | string | 否 | 分片上传任务 ID。来自 UploadPrepare 响应的 upload_id， 传入后走分片上传合并路径，url 可为空 |
| file_name | string | 否 | 文件名 (分片上传或者二进制上传时必填） |
| file_data | string | 否 | 直接上传二进制数据。 直接上传二进制有大小限制，需要在5M以内，如果超过则需要使用URL上传或者分片上传。 |

##### 请求示例

**URL 上传图片**

```text
POST /v2/groups/B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5/files
{
  "file_type": 1,
  "url": "https://example.com/image.png",
  "srv_send_msg": false
}
```

**分片上传合并**

```text
POST /v2/groups/B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5/files
{
  "file_type": 2,
  "srv_send_msg": false,
  "file_name": "video.mp4",
  "upload_id": "upload_a1b2c3d4e5f6"
}
```

**二进制上传**

```text
POST /v2/groups/B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5/files
{
  "file_type": 1,
  "file_name": "video.mp4",
  "file_data": "xxxx图片的二进制数据"
}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| file_uuid | string | 文件唯一 ID |
| file_info | string | 文件信息，用于发送消息接口的 media.file_info 字段。 内部为序列化的二进制数据，开发者无需解析，直接透传即可 |
| ttl | integer | file_info 有效期（秒）。到期后需重新上传。 0 表示可长期使用 |
| id | string | 发送消息的唯一 ID。仅 srv_send_msg=true 时返回 |
| raw_url | string | 文件下载链接（COS 预签名 GET URL），有效期与 ttl 一致 仅分片上传合并（upload_id 路径）且 file_type 为图片/视频/语音时返回； URL 直传和文件类型(file_type=4)不返回此字段 |

#### 响应示例

**上传成功**

```json
{
  "file_uuid": "uuid_a1b2c3d4e5f6",
  "file_info": "AE86C5D3F0E14B238C656C0F6DD1D0479C",
  "ttl": 300
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 850018 | 群被禁言或者机器人被禁言 | 请检查机器人是否被禁言 |
| 850019 | 不支持的文件格式 | 请检查 file_type 是否正确 |
| 850026 | 下载原始文件失败 | 请检查 URL 是否可访问或重试 |
| 850031 | 上传文件超过大小限制 | 请减小文件大小 |
| 850027 | 发送数据超时 | 请稍后重试 |
| 10000 | 不支持的操作 | 请检查请求参数 |
| 40093001 | 文件上传失败，请重试 | 大文件分片上传中 BDH 通道异常，请重试 |
| 40093002 | 超过今天发送文件容量上限 | 请明天再试或减少文件大小 |

<a id="page-19"></a>

### 获取群基本信息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_info.get.html

获取指定群的基本信息。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_openid}/info |
| HTTP Method | GET |
| 接口频率限制 | 30 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_openid | string | 是 | 群OpenID |

##### 请求示例

**获取群信息**

```text
GET /v2/groups/3E5D8A1F7B2C9E4D6A0F1B3C5D7E9F2A/info
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| group_openid | string | 群 OpenID |
| group_name | string | 群名称 |
| group_finger_memo | string | 群简介 |
| group_class_text | string | 群分类 |
| group_tags | []string | 群标签列表 |
| group_member_num | integer | 群成员人数 |
| union_group_openid | string | 跨应用关联群openid，当绑定了3方应用时有效 |
| owner_openid | string | 群主 openid |
| owner_union_openid | string | 群主在应用/开放平台下的统一标识（如有） |

#### 响应示例

**获取群信息**

```json
{
  "group_openid": "3E5D8A1F7B2C9E4D6A0F1B3C5D7E9F2A",
  "group_name": "读书分享会",
  "group_finger_memo": "每周共读一本好书",
  "group_class_text": "文化",
  "group_tags": [
    "阅读",
    "文学",
    "成长"
  ],
  "group_member_num": 256,
  "owner_openid": "B5D2C8A1E4F6A2C8D0E2F4A6B8C0D2E4",
  "owner_union_openid": "U_9F3A7C21B4D5E6F7A8B9C0D1E2F3A4B5"
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 11253 | 应用无接口访问权限 | 该接口仅白名单机器人可用，请联系平台运营申请权限 |

<a id="page-195"></a>

### 查询群公告列表

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_announces.get.html

分页查询群公告列表。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_openid}/announces |
| HTTP Method | GET |
| 接口频率限制 | 30 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_openid | string | 是 | 群OpenID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| cursor | string | 否 | 分页游标，首页传空 |
| limit | integer | 否 | 单页数量，默认 10，最大 50 |

##### 请求示例

**查询群公告列表**

```text
GET /v2/groups/3E5D8A1F7B2C9E4D6A0F1B3C5D7E9F2A/announces?cursor=&limit=10
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| announces | []GroupAnnouncement | 公告与入群须知合并列表，按时间倒序；入群须知仅在首页出现且排在最前 |
| next_cursor | string | 下一页游标，空表示没有更多 |

**GroupAnnouncement**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| content | string | 内容 |
| publish_time | string | 发布时间（RFC3339 格式） |
| pinned | boolean | 是否置顶（入群须知恒为 false） |
| publisher_openid | string | 发布人 openid |
| publisher_name | string | 发布人昵称 |
| read_count | integer | 已读人数（入群须知恒为 0） |
| images | []string | 图片 URL 列表 |
| type | string | 类型：announcement-公告 / instruction-入群须知 |

#### 响应示例

**查询群公告列表**

```json
{
  "announces": [
    {
      "content": "入群须知测试",
      "publish_time": "2026-12-03T16:20:34+08:00",
      "pinned": false,
      "publisher_openid": "B5D2C8A1E4F6A2C8D0E2F4A6B8C0D2E4",
      "publisher_name": "abcdef",
      "read_count": 0,
      "images": [],
      "type": "instruction"
    },
    {
      "content": "公告测试",
      "publish_time": "2026-12-03T16:31:08+08:00",
      "pinned": true,
      "publisher_openid": "B5D2C8A1E4F6A2C8D0E2F4A6B8C0D2E4",
      "publisher_name": "xxx",
      "read_count": 2,
      "images": [
        "https://gdynamic.qpic.cn/gdynamic/fPbP01GTfeHw2iaJTNckH61SxZ3wMHCSKERzS5LjGRGw/628"
      ],
      "type": "announcement"
    }
  ],
  "next_cursor": ""
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 11253 | 应用无接口访问权限 | 该接口仅白名单机器人可用，请联系平台运营申请权限 |

<a id="page-20"></a>

### 入群申请列表拉取

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_join_request_list.get.html

拉取入群申请列表，支持分页。

机器人需拥有群管理员身份。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_openid}/join_request_list |
| HTTP Method | GET |
| 接口频率限制 | 30 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_openid | string | 是 | 群OpenID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| cursor | string | 否 | 分页游标，首次请求可不传或传空串 |
| limit | integer | 否 | 单页数量，默认 20，最大 50 |

##### 请求示例

```text
GET /v2/groups/30584554AA2BF4E72BD3B8F27A70339D/join_request_list
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| list | [] JoinRequest | 入群申请列表 |
| next_cursor | string | 下一页游标，空串表示已到末页 |

**JoinRequest**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| join_request_id | string | 申请ID,需要在申请接口回传 |
| risk_tips | string | 安全提示语；可疑消息直接返回 warning_tips；普通消息命中 sec_risk_rules 时返回 top_tips |
| union_openid | string | 用户在应用/开放平台下的统一标识（如有） |
| member_openid | string | 申请人 openid |
| username | string | 申请人昵称 |
| apply_at | string | 申请时间戳（RFC3339 格式） |
| apply_source | string | 申请来源：self_apply 主动申请，invited 被邀请 |
| invited_by | string | 邀请人 openid（apply_source=invited 时有效） |
| bot | boolean | 是否为机器人账号 |
| verify_info | VerifyInfo | 用户入群验证方式 |

**VerifyInfo**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| method | string | 入群验证方式：verify_message / admin_review_qa |
| verify_message | string | 验证消息内容；仅 auth_type=verify_message 时可能携带 |
| review_qa_list | [] ReviewQA | 问答列表；仅 auth_type=admin_review_qa 时可能携带 |

**ReviewQA**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| question | string | 管理员设置的问题 |
| answer | string | 申请人填写的答案 |

#### 响应示例

```json
{
  "list": [
    {
      "join_request_id": "Ael-dmvlRdC9fZepnrfMhamsZgO103pSjmzwUz5SyyORaQMX-q0zkY3Q1caz71KiH2nJzehE-QWM-xCWzIsLg1i1vAPkdJfdPkUDVImXoiR8OY_s40J7OsFZGaEFUdDkIhAPs9uMXOxNpW91mGWQTlaFnmgksAxk",
      "risk_tips": "",
      "union_openid": "FE003FAF76C4817251FDC128A16753BB",
      "member_openid": "FE003FAF76C4817251FDC128A16753BB",
      "username": "痞孓小光光╮hw灰",
      "apply_at": "2026-08-05T14:19:09+08:00",
      "apply_source": "self_apply",
      "invited_by": "",
      "bot": false,
      "verify_info": {
        "method": "verify_message",
        "verify_message": "几款看看",
        "review_qa_list": []
      }
    }
  ],
  "next_cursor": "1785767153250497"
}
```

<a id="page-21"></a>

### 群黑名单查询

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_member_blacklist.get.html

查询群黑名单列表，支持分页。

该能力正在内邀接入中，敬请期待

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_openid}/member_blacklist |
| HTTP Method | GET |
| 接口频率限制 | 30 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_openid | string | 是 | 群OpenID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| cursor | string | 否 | 分页游标，首次请求可不传或传空串 |
| limit | integer | 否 | 单页数量，默认 20，最大 100 |

##### 请求示例

**群黑名单查询**

```text
GET /v2/groups/3E5D8A1F7B2C9E4D6A0F1B3C5D7E9F2A/member_blacklist
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| users | [] BlacklistUser | 黑名单用户列表 |
| next_cursor | string | 下一页游标，空串表示已到末页 |

**BlacklistUser**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| union_openid | string | 用户在应用/开放平台下的统一标识（如有） |
| member_openid | string | 用户 openid |
| username | string | 用户昵称 |
| banned_at | string | 拉黑时间戳（RFC3339 格式） |
| bot | boolean | 是否为机器人账号 |

#### 响应示例

**获取群黑名单列表成功**

```json
{
  "users": [
    {
      "union_openid": "9F2E872045CCCC5948BEAF5B5FCCDF22",
      "member_openid": "7A3B9C1D5E2F4A6B8C0D1E3F5A7B9C2D",
      "username": "阳光少年",
      "banned_at": "2025-07-01T10:30:00+08:00",
      "bot": false
    }
  ],
  "next_cursor": ""
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 11253 | 应用无接口访问权限 | 该接口仅白名单机器人可用，请联系平台运营申请权限 |

<a id="page-23"></a>

### 群黑名单操作

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_member_blacklist.post.html

群黑名单操作，只有在目标用户不在群中时才能加入群黑名单。

该能力正在内邀接入中，敬请期待

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_openid}/member_blacklist |
| HTTP Method | POST |
| 接口频率限制 | 60 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_openid | string | 是 | 群OpenID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| op | string | 是 | 操作类型：del 移出黑名单, add 加入黑名单（目标成员在群中时无法加入黑名单） |
| member_openids | []string | 是 | 目标成员 openid 列表，单次最多 20 个 |

##### 请求示例

**添加群黑名单**

```text
POST /v2/groups/3E5D8A1F7B2C9E4D6A0F1B3C5D7E9F2A/member_blacklist
{
  "op": "add",
  "member_openids": [
    "7A3B9C1D5E2F4A6B8C0D1E3F5A7B9C2D"
  ]
}
```

**移出群黑名单**

```text
POST /v2/groups/3E5D8A1F7B2C9E4D6A0F1B3C5D7E9F2A/member_blacklist
{
  "op": "del",
  "member_openids": [
    "7A3B9C1D5E2F4A6B8C0D1E3F5A7B9C2D"
  ]
}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| fail_openids | []string | op=add 时返回拉黑失败的 openid 列表；op=del 时同义 |

#### 响应示例

**操作群黑名单成功**

```json
{
    "fail_openids": []
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 11253 | 应用无接口访问权限 | 该接口仅白名单机器人可用，请联系平台运营申请权限 |

<a id="page-22"></a>

### 获取群成员列表

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_members.get.html

获取群成员列表，每次最多返回 30 条，支持分页。

该能力正在内邀接入中，敬请期待

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_openid}/members |
| HTTP Method | GET |
| 接口频率限制 | 60 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_openid | string | 是 | 群OpenID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| cursor | string | 否 | 分页游标，首次请求可不传或传空串；后续传上一次响应的 next_cursor |

##### 请求示例

```text
GET /v2/groups/3E5D8A1F7B2C9E4D6A0F1B3C5D7E9F2A/members?cursor=
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| members | [] Member | 成员列表，每次最多返回 30 条 |
| next_cursor | string | 下一页游标，空串表示已到末页 |

**Member**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| member_openid | string | 成员 OpenID |
| username | string | 用户昵称 |
| member_role | string | 群成员角色 member-普通成员，owner-群主，admin-管理员 |
| bot | boolean | 是否机器人 |
| joined_at | string | 入群时间戳（RFC3339格式） |
| union_openid | string | 用户在应用/开放平台下的统一标识（如有） |

#### 响应示例

```json
{
    "members": [
        {
            "member_openid": "7A3B9C1D5E2F4A6B8C0D1E3F5A7B9C2D",
            "username": "阳光小助手",
            "member_role": "member",
            "bot": false,
            "joined_at": "2025-08-20T09:15:00+08:00",
            "union_openid": "9F2E872045CCCC5948BEAF5B5FCCDF22"
        },
        {
            "member_openid": "EC58D87F598C8294A533B9D458DAAF33",
            "username": "T小不点101",
            "member_role": "member",
            "bot": false,
            "joined_at": "2025-07-01T10:30:00+08:00",
            "union_openid": "FE003FAF76C4817251FDC128A16753BB"
        }
    ],
    "next_cursor": "bG1fNmIxOTM1NTRjNy4zMA"
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 11253 | 应用无接口访问权限 | 该接口仅白名单机器人可用，请联系平台运营申请权限 |

<a id="page-24"></a>

### 获取群成员信息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_members_member_openid.get.html

获取指定群成员的详细信息。

该能力正在内邀接入中，敬请期待

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_openid}/members/{member_openid} |
| HTTP Method | GET |
| 接口频率限制 | 30 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_openid | string | 是 | 群OpenID |
| member_openid | string | 是 | 成员OpenID |

##### 请求示例

**获取群成员信息**

```text
GET /v2/groups/3E5D8A1F7B2C9E4D6A0F1B3C5D7E9F2A/members/7A3B9C1D5E2F4A6B8C0D1E3F5A7B9C2D
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| member_openid | string | 成员 OpenID |
| username | string | 用户昵称 |
| member_role | string | 群成员角色 member-普通成员，owner-群主，admin-管理员 |
| bot | boolean | 是否机器人 |
| joined_at | string | 入群时间戳（RFC3339格式） |
| union_openid | string | 用户在应用/开放平台下的统一标识（如有） |

#### 响应示例

**获取群成员信息**

```json
{
  "member_openid": "7A3B9C1D5E2F4A6B8C0D1E3F5A7B9C2D",
  "username": "小明",
  "member_role": "admin",
  "bot": false,
  "joined_at": "2025-08-20T09:15:00+08:00",
  "union_openid": "B4C6D8E0F2A4B6C8D0E2F4A6B8C0D2E4"
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 40103002 | 请求错误 | 检查请求 |
| 40011028 | 请求的资源不存在(用户/群已注销) | 群已经解散 |
| 11253 | 应用无接口访问权限 | 该接口仅白名单机器人可用，请联系平台运营申请权限 |

<a id="page-25"></a>

### 发送群聊消息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages.post.html

向指定群发送消息。支持文本/Markdown/富媒体等类型，可附带内嵌键盘。 注意: 群消息不支持流式参数

* 被动消息有效时间 **60 分钟**，每个消息最多回复 **5 次**（机器人开发者为群主或管理员时 **50 次**）
* 群消息支持通过单聊私聊回复：使用群消息的 `msg_id` 调用[发送单聊消息](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_messages.post.html)接口，可私聊回复该群消息的发送者，要求该用户与机器人为好友关系；有效时间按群消息计算，回复次数与群内回复共用同一个 `msg_id` 的上限
* 主动消息频控规则
  * Bot 维度（发送方）：企业认证/个人身份证认证 **60/qpm**；未认证 **30/qpm**
  * 单关系维度（接收方）：**20/qpm**，每个群 1 天最多接收 **1000** 条

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_openid}/messages |
| HTTP Method | POST |
| 接口频率限制 | 100 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_openid | string | 是 | 群 OpenID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| msg_type | integer | 否 | 消息类型。决定哪个内容字段生效: 0=纯文本(content) 2=Markdown(markdown) 7=富媒体(media) 8=图文卡片(card) |
| content | string | 否 | 文本内容。msg_type=0 时为全文 注意: 传了 markdown 后此字段必须为空 |
| markdown | MessageMarkdown | 否 | Markdown 消息。msg_type=2 时必填 注意: 填写此字段后 content/ark 必须全为空 |
| keyboard | Keyboard | 否 | 内嵌键盘。短形式只传 id，长形式传 content.rows |
| msg_id | string | 否 | 被动回复的消息 ID。从 GROUP_AT_MESSAGE_CREATE 等事件的 d.id 获取，60 分钟内有效。也可用于单聊消息接口私聊回复群消息发送者（需好友关系，与群内回复共用次数上限） |
| event_id | string | 否 | 被动回复的事件 ID。从事件最外层的id获取。与 msg_id 二选一，支持事件："INTERACTION_CREATE"、"GROUP_ADD_ROBOT"、"GROUP_BOT_RECV_SCOPE_CHANGE" |
| msg_seq | integer | 否 | 回复消息的序号，与 msg_id 联合使用，避免相同消息 id 回复重复发送，不填默认是 1。相同的 msg_id + msg_seq 重复发送会失败。 |
| media | MediaInfo | 否 | 富媒体消息。msg_type=7 时填写，file_info 来自 /v2/groups/{group_openid}/files |
| message_reference | MessageReference | 否 | 引用回复。填写后以引用形式展示，关联上下文 |
| card | MessageCard | 否 | msg_type=8时必须填写 |

**MessageMarkdown**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| template_id | integer | 否 | 【已废弃】平台 Markdown 模板 ID。使用模板时填写，非模板不传 |
| content | string | 否 | Markdown 内容。支持的格式参考文档： Markdown (opens new window) |
| custom_template_id | string | 否 | 【已废弃】自定义模板 ID，与 template_id 二选一 |
| force_verify_image_resource | boolean | 否 | 是否校验图片转存结果，当为true时，如果出现图片转存失败，则会返回错误，消息不会发送。 默认为false |

**Keyboard**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| id | string | 否 | 内嵌键盘模板 ID。使用平台预设模板时填写此字段 |
| content | KeyboardContent | 否 | 自定义键盘布局。与 id 互斥，用于自定义按钮 |

**KeyboardContent**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| rows | [] Row | 否 | 按钮行列表 |

**Row**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| buttons | [] Button | 否 | 行内按钮，从左到右排列 |

**Button**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| id | string | 否 | 按钮 ID。同一键盘内唯一 |
| render_data | RenderData | 否 | 按钮渲染 |
| action | Action | 否 | 按钮点击行为 |
| group_id | string | 否 | 分组ID, 同一分组内有一个按钮操作后, 其它按钮则变灰不可点击 注意:只有当action.type = 1 时才有效 |

**RenderData**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| label | string | 否 | 按钮文字，最多 10 字符 |
| visited_label | string | 否 | 点击后文字，不传则保持不变 |
| style | integer | 否 | 0：灰色线框，1：蓝色线框 3: 白色背景+红色字体, 4:蓝色背景+白色字体 |

**Action**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| type | integer | 否 | 0：跳转按钮：http 或 小程序 1：回调按钮：回调后台接口, data 传给后台， 2：指令按钮：自动在输入框插入 @bot data |
| permission | Permission | 否 | 操作权限 |
| data | string | 否 | 回调数据。type=1/2 时必填 |
| click_limit | integer | 否 | 【已废弃】可点击次数限制。0=无限 |
| unsupport_tips | string | 否 | 版本过低时提示文案 |
| enter | boolean | 否 | 指令按钮可用，点击按钮后直接自动发送 data，仅单聊可用，默认 false。支持版本 8983 |
| reply | boolean | 否 | 指令按钮可用，指令是否带引用回复本消息，默认 false。支持版本 8983 |
| anchor | integer | 否 | 本字段仅在指令按钮下有效，设置后后会忽略 action.enter 配置。 设置为 1 时，点击按钮自动唤起启手Q选图器，其他值暂无效果。 （仅支持手机端版本 8983+ 的单聊场景，桌面端不支持） |
| modal | Modal | 否 | 用户点击二次确认操作 |

**Permission**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| type | integer | 否 | 0=指定用户, 1=管理员, 2=所有人 |
| specify_user_ids | []string | 否 | 有权限的用户 id 的列表 |
| specify_role_ids | []string | 否 | 有权限的身份组 id 的列表（仅频道可用） |

**Modal**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| content | string | 否 | 二次确认的提示文本,如果不为空则会进行二次确认. 注意:最多40个字符, 不能有URL |
| confirm_text | string | 否 | 二次确认提示确认按钮中展示的文字,可以为空,  默认为"确认" 注意:最多4个字符 |
| cancel_text | string | 否 | 二次确认提示取消按钮中的文字,可以为空,默认为"取消" 注意:最多4个字符 |

**MediaInfo**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| file_info | string | 否 | 文件数据。来自文件上传接口返回值 |

**MessageReference**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| message_id | string | 否 | 被引用消息 ID，例如REFIDX_xxxxxx - 非机器人发的消息，从消息事件的 MessageScene 的 ext 数组， msg_idx 字段中获取 - 机器人自己发的消息，从发消息请求响应 ext_info.ref_idx 获取 |

**MessageCard**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| type | string | 否 | 卡片类型：tuwen： 图文卡片 |
| content | object | 否 | 卡片消息中上传的元素 当type=tuwen, 时必须包括: title(1-50 字符), description(1-200 字符), url(必须为https,链接长度≤ 1024 字符), pic_url(必须为https,链接长度≤ 1024 字符) |

##### 请求示例

**文本消息 (msg_type=0)**

```text
POST /v2/groups/B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5/messages
{
  "msg_type": 0,
  "content": "欢迎使用本群助手，有什么可以帮你的吗？",
  "msg_id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "msg_seq": 1
}
```

**Markdown + 键盘消息 (msg_type=2)**

```text
POST /v2/groups/B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5/messages
{
  "msg_type": 2,
  "markdown": {
    "content": "## 每日签到\n\n今日签到成功！获得 **50** 积分\n连续签到 **7** 天"
  },
  "keyboard": {
    "content": {
      "rows": [
        {
          "buttons": [
            {
              "id": "btn_signin",
              "render_data": {
                "label": "签到",
                "style": 1
              },
              "action": {
                "type": 2,
                "permission": {
                  "type": 2
                },
                "data": "/签到",
                "enter": true
              }
            }
          ]
        }
      ]
    }
  },
  "msg_id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "msg_seq": 1
}
```

**富媒体消息 (msg_type=7)**

```text
POST /v2/groups/B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5/messages
{
  "msg_type": 7,
  "msg_id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "msg_seq": 2,
  "media": {
    "file_info": "AE86C5D3F0E14B238C656C0F6DD1D0479C"
  },
  "message_reference": {
    "message_id": "ROBOT1.0_yyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyy"
  }
}
```

**图文卡片消息 (msg_type=8)**

```text
POST /v2/groups/B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5/messages
{
  "msg_type": 8,
  "msg_id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "msg_seq": 2,
  "card": {
    "type": "tuwen",
    "content": {
      "title":       "iPhone 17 Pro 正式发布",
      "description": "全新 A20 芯片 / 钛金属机身 / 支持卫星通信",
      "url":         "https://news.qq.com/rain/a/20261014A05XYZ00",
      "pic_url":     "https://inews.gtimg.com/newsapp_bt/0/xxx/1000.jpg"
    }
  },
  "message_reference": {
    "message_id": "ROBOT1.0_yyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyy"
  }
}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 消息 ID，可用于后续撤回 |
| timestamp | string | 发送时间，RFC3339 东八区 |
| ext_info | MessageExtInfo | 扩展信息 |

**MessageExtInfo**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| ref_idx | string | 引用消息索引。对应消息时间ext里的msg_idx与ref_msg_idx |

#### 响应示例

**发送成功**

```json
{
  "id": "ROBOT1.0_a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2",
  "timestamp": "2026-07-21T10:00:00+08:00",
  "ext_info": {
    "ref_idx": "REFIDX_xxxxxxxxxxxxxxx=="
  }
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 22006 | 消息类型与内容不匹配 | 请检查msg_type与content是否对应 |
| 304004 | 无权限使用该ARK模板 | 请先申请ARK模板权限 |
| 304036 | 无Markdown模板权限 | 请先申请Markdown模板权限 |
| 304061 | 消息内容无效 | 请检查消息格式是否符合要求 |
| 304064 | 订阅消息未授权 | 请先引导用户授权订阅消息 |
| 304080 | 文件信息无效 | 请检查文件信息格式是否正确 |
| 304103 | 消息ID已过期，不能回复 | 请在收到消息后尽快回复 |
| 305007 | 键盘样式参数错误 | 请检查keyboard参数 |
| 340069 | 消息类型无效 | 请检查msg_type取值 |
| 40034004 | 富媒体信息转存失败 | 请重试 |
| 40034005 | 回复消息msg_id已过期 | 请在收到消息后尽快回复 |
| 40034006 | 消息内容违规 | 请修改消息内容后重试 |
| 40034008 | markdown参数有空值 | 请确保所有Markdown参数都有值 |
| 40034009 | markdown参数有换行符 | 请移除Markdown参数中的换行符 |
| 40034010 | 模版参数中不能含有markdown语法 | 请使用纯文本参数，不要包含Markdown语法 |
| 40034011 | 无效的markdown内容 | 请检查Markdown语法是否正确 |
| 40034024 | 请求参数msg_id无效或越权 | 请检查msg_id是否正确 |
| 40034025 | 请求参数event_id无效 | 请检查event_id是否正确 |
| 40034026 | 请求参数event_id已过期 | 请在收到事件后尽快回复 |
| 40034027 | 该事件不支持回复消息 | 请确认事件类型是否支持回复 |
| 40034029 | 内联键盘行/列超限 | 请减少键盘按钮数量 |
| 40034100 | 主动消息发送超过频控限制 | 请降低发送频率或等待配额恢复 |
| 40034101 | 机器人非群成员 | 请先将机器人加入群聊 |
| 40034105 | 主动消息发送失败，无权限 | 请检查机器人权限设置 |
| 40034106 | 消息不支持该指令类型 | 请检查消息指令类型 |
| 40034108 | 指令参数长度超限 | 请缩短指令参数 |
| 40034109 | 指令参数解析失败 | 请检查指令参数格式 |
| 40034124 | markdown消息参数错误 | 请检查Markdown参数格式 |
| 40034127 | 无markdown模板权限 | 请先申请Markdown模板权限 |
| 40034128 | 被动回复时间或次数超限 | 请在收到事件后尽快回复 |
| 40054002 | 机器人被禁言 | 请等待解禁后再发送 |
| 40054003 | 机器人不是群成员 | 请先将机器人加入群聊 |
| 40054005 | 消息被去重 | 请确保每次请求使用不同的msgseq值 |
| 40054007 | 消息长度超限 | 请缩短消息内容 |
| 40054010 | 不允许发送URL | 请移除消息中的URL |
| 40054016 | 机器人已下线 | 请检查机器人状态 |
| 50055001 | 消息发送异常，请稍后重试 | 请稍后重试 |
| 50055006 | ARK消息发送异常，请稍后重试 | 请稍后重试 |

<a id="page-26"></a>

### 撤回群聊消息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages_message_id.delete.html

撤回群消息。发送超过 2 分钟的消息不可撤回。 成功返回 HTTP 200，无响应体。

* 发送超出 **2 分钟** 的消息不可撤回。
* 机器人如果是群管理员，可以撤回机器人自己的消息以及普通群成员的消息，群成员的消息ID从群消息事件`GROUP_AT_MESSAGE_CREATE`或`GROUP_MESSAGE_CREATE`里，`d.id`这个字段中获取。
* 机器人如果是普通成员，只能撤回机器人自己发送的消息，消息ID可以从消息发送接口响应里获取。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_openid}/messages/{message_id} |
| HTTP Method | DELETE |
| 接口频率限制 | 10 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_openid | string | 是 | 群 OpenID |
| message_id | string | 是 | 消息 ID |

##### 请求示例

**撤回群消息**

```text
DELETE /v2/groups/B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5/messages/0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF
```

#### 响应

无

#### 响应示例

**响应示例**

```json
{}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 40061001 | 请求参数无效 | 请检查请求参数格式 |
| 40062003 | 无操作权限 | 请检查机器人是否有操作权限，机器人是否为群管理员或者发消息的用户是否为普通用户 |
| 40064004 | 已超出消息撤回时限 | 消息发送超过2分钟后不可撤回 |
| 40064009 | 操作失败，消息已被其他成员撤回 | 操作失败，消息已被其他成员撤回 |
| 40064010 | 操作失败，消息已被本机器人撤回，无法重复操作 | 机器人已经撤回过消息，重复撤回 |
| 50065001 | 消息撤回失败，请稍后重试 | 请稍后重试 |

<a id="page-27"></a>

### 查询群禁言状态

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_restrict_chat_setting.get.html

查询群禁言状态，包含全员禁言模式与成员级禁言列表。

机器人需拥有群管理员身份。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_openid}/restrict_chat_setting |
| HTTP Method | GET |
| 接口频率限制 | 30 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_openid | string | 是 | 群OpenID |

##### 请求示例

**查询群内有禁言状态**

```text
GET /v2/groups/30584554AA2BF4E72BD3B8F27A70339D/restrict_chat_setting

{}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| global_rule | GlobalMuteRule | 群级禁言规则（全员禁言配置） |
| members | [] MemberMuteState | 当前处于禁言中的用户列表（不含已过期） |

**GlobalMuteRule**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| mode | string | 全员禁言模式：none 未开启，always 始终禁言，schedule 定时禁言(定时和周期性) |
| schedule_rules | [] MuteScheduleRule | 定时禁言规则列表（可包含多条） |
| recurring_rules | [] MuteRecurringRule | 周期禁言规则列表（可包含多条） |

**MuteScheduleRule**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| task_id | string | 任务ID，用于标记此定时禁言任务 |
| start_at | string | 禁言开始时间（RFC3339 格式） |
| end_at | string | 禁言结束时间（RFC3339 格式） |
| enabled | boolean | 此规则是否启用 |

**MuteRecurringRule**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| task_id | string | 任务ID，用于标记此周期禁言规则 |
| weekdays | []integer | 生效星期几列表，取值 1~7（1=周一，7=周日），可多选 |
| start_time | string | 时段开始时间，格式 HH:mm（北京时间） |
| end_time | string | 时段结束时间，格式 HH:mm（北京时间）；若小于 start_time 表示跨天到次日 |
| enabled | boolean | 此规则是否启用 |

**MemberMuteState**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| member_openid | string | 被禁言成员的 openid |
| mute_expire_at | string | 禁言到期时间（RFC3339 格式） |
| username | string | 被禁言成员的昵称 |
| union_openid | string | 用户在应用/开放平台下的统一标识（如有） |

#### 响应示例

```json
{
  "global_rule": {
    "mode": "schedule",
    "schedule_rules": [
      {
        "task_id": "task_7ffd5d31e2b37c1c872acb51",
        "start_at": "2026-07-22T10:44:00+08:00",
        "end_at": "2026-07-22T11:44:00+08:00",
        "enabled": false
      },
      {
        "task_id": "task_e9ca43ca9a31b539d824639c",
        "start_at": "2026-07-22T10:54:00+08:00",
        "end_at": "2026-07-22T11:54:00+08:00",
        "enabled": false
      }
    ],
    "recurring_rules": [
      {
        "task_id": "task_3a6348b8fb04bbc48b8a8709",
        "weekdays": [
          1,
          2,
          3,
          4,
          5,
          6,
          7
        ],
        "start_time": "13:05",
        "end_time": "14:05",
        "enabled": true
      }
    ]
  },
  "members": [
    {
      "member_openid": "EC58D87F598C8294A533B9D458DAAF33",
      "mute_expire_at": "2026-08-05T11:23:04+08:00",
      "username": "T小不点101",
      "union_openid": "EC58D87F598C8294A533B9D458DAAF33"
    }
  ]
}
```

<a id="page-30"></a>

### 设置群成员禁言

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_restrict_chat_setting.post.html

设置群成员级禁言。

机器人需拥有群管理员身份，最大禁言时长为 30 天。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/{group_openid}/restrict_chat_setting |
| HTTP Method | POST |
| 接口频率限制 | 60 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_openid | string | 是 | 群OpenID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| members | [] SetMemberMuteState | 否 | 用户禁言列表；每项通过 op 控制增/改/删， 单次设置不能超过 20 个 |

**SetMemberMuteState**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| op | string | 是 | 操作类型：add 增加禁言，update 更新禁言到期时间，del 解除禁言 |
| member_openid | string | 是 | 注意：增加/更新时，只能操作普通成员，不能操作群主，管理员，机器人 被禁言成员的 openid |
| mute_expire_at | string | 否 | 禁言到期时间（RFC3339 格式）；op=del 时可传空串表示立即解除禁言 |

##### 请求示例

**禁言指定用户 **

```text
POST /v2/groups/30584554AA2BF4E72BD3B8F27A70339D/restrict_chat_setting

{
    "members": [
        {
            "op": "add",
            "member_openid": "EC58D87F598C8294A533B9D458DAAF33",
            "mute_expire_at": "2026-08-05T11:23:05+08:00"
        }
    ]
}
```

#### 响应

无

#### 响应示例

```json
{}
```

<a id="page-29"></a>

### 查询入群自动审批策略列表

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy.get.html

查询当前生效中的策略列表，按创建时间倒序，支持分页。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/join_approval_strategy |
| HTTP Method | GET |
| 接口频率限制 | 60 QPM |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| cursor | string | 否 | 分页游标，首次请求可不传或传空串 |
| limit | integer | 否 | 单页数量，默认 20，最大 50 |

##### 请求示例

```text
GET /v2/groups/join_approval_strategy

{}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| strategies | [] JoinApprovalStrategy | 生效中的策略列表 |
| next_cursor | string | 下一页游标，空串表示已到末页 |

**JoinApprovalStrategy**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| strategy_id | string | 策略 ID |
| group_openids | []string | 关联的群 openid 列表（创建时使用 group_openids 时返回） |
| group_ids | array | 关联的 QQ 群号列表（创建时使用 group_ids 时返回） |
| whitelist_user_count | integer | 白名单中的号码数量（估算，可能存在少量误差） |
| is_enable | string | 策略是否启用，on-启用 off-关闭 |
| expire_at | string | 过期时间（RFC3339 格式） |
| created_at | string | 创建时间（RFC3339 格式） |
| updated_at | string | 最近更新时间（RFC3339 格式） |
| remark | string | 策略备注 |

#### 响应示例

```json
{
  "strategies": [
    {
      "strategy_id": "st_d83eca11e9",
      "group_openids": [],
      "group_ids": [],
      "whitelist_user_count": 2,
      "is_enable": "on",
      "expire_at": "2027-08-05T15:30:16+08:00",
      "created_at": "2026-08-05T15:30:16+08:00",
      "updated_at": "2026-08-05T15:45:28+08:00"
    },
    {
      "strategy_id": "st_7c0b77d442",
      "group_openids": [],
      "group_ids": [
        "10****499"
      ],
      "whitelist_user_count": 0,
      "is_enable": "on",
      "expire_at": "2027-08-04T11:20:40+08:00",
      "created_at": "2026-08-04T11:20:40+08:00",
      "updated_at": "2026-08-04T11:20:40+08:00"
    },
    {
      "strategy_id": "st_42cc272536",
      "group_openids": [],
      "group_ids": [
        "26****763",
        "26****978"
      ],
      "whitelist_user_count": 3,
      "is_enable": "on",
      "expire_at": "2027-07-31T11:40:21+08:00",
      "created_at": "2026-07-31T11:40:21+08:00",
      "updated_at": "2026-08-05T14:28:37+08:00"
    }
  ],
  "next_cursor": ""
}
```

<a id="page-28"></a>

### 创建入群自动审批策略

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy.post.html

创建入群自动审批策略，指定关联群号。strategy_id 由服务端生成。一个机器人最多 20 个策略。

设置的规则只有当机器人需拥有群管理员身份时，才会生效会运行。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/join_approval_strategy |
| HTTP Method | POST |
| 接口频率限制 | 60 QPM |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| group_openids | []string | 否 | group_openids 与 group_ids 二选一必填，同时传入或均未传入均返回错误 关联的群 openid 列表，最多 100 个；与 group_ids 互斥 |
| group_ids | array | 否 | 关联的 QQ 群号列表（uint64），最多 100 个；与 group_openids 互斥 |
| is_enable | string | 否 | 是否启用策略，on-启用 off-关闭，默认 on |
| expire_at | string | 否 | 过期时间（RFC3339 格式）；不传默认一年过期 |
| remark | string | 否 | 策略备注，最多 255 个汉字，不必填 |

##### 请求示例

```text
POST /v2/groups/join_approval_strategy

{"group_openids":["\u003cxxxxxxxx1","xxxxx2\u003e"],"is_enable":"on","expire_at":""}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| strategy_id | string | 服务端生成的策略 ID |
| is_enable | string | 是否启用，on-启用 off-关闭 |
| expire_at | string | 过期时间（RFC3339 格式） |

#### 响应示例

```json
{
  "strategy_id": "st_d83eca11e9",
  "is_enable": "on",
  "expire_at": "2027-08-05T15:30:16+08:00"
}
```

<a id="page-31"></a>

### 删除入群自动审批策略

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy_strategy_id.delete.html

删除指定的入群自动审批策略。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/join_approval_strategy/{strategy_id} |
| HTTP Method | DELETE |
| 接口频率限制 | 60 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| strategy_id | string | 是 | 策略 ID |

##### 请求示例

```text
DELETE /v2/groups/join_approval_strategy/st_d83eca11e9

{}
```

#### 响应

无

#### 响应示例

```json
{}
```

<a id="page-36"></a>

### 修改入群自动审批策略

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy_strategy_id.patch.html

修改策略的生效状态、失效时间或增删关联群。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/join_approval_strategy/{strategy_id} |
| HTTP Method | PATCH |
| 接口频率限制 | 60 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| strategy_id | string | 是 | 策略 ID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| is_enable | string | 否 | 是否启用策略，on-启用 off-关闭 |
| expire_at | string | 否 | 过期时间（RFC3339 格式） |
| group_action | GroupAction | 否 | 关联群增删操作；群标识形式须与创建时一致 |
| remark | string | 否 | 策略备注，最多 255 个汉字，不必填 |

**GroupAction**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| op | string | 是 | 操作类型：add 新增关联群，del 删除关联群 |
| group_openids | []string | 否 | 待操作的群 openid 列表；与 group_ids 互斥 |
| group_ids | array | 否 | 待操作的 QQ 群号列表（uint64）；与 group_openids 互斥 |

##### 请求示例

**停用规则**

```text
PATCH /v2/groups/join_approval_strategy/st_d83eca11e9

 {"is_enable":"off"}
```

**增加群OpenID**

```text
 {"group_action":{"op":"add","group_openids":["aBCsdfasd"]}}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| is_enable | string | 是否启用，on-启用 off-关闭 |
| expire_at | string | 过期时间（RFC3339 格式） |

#### 响应示例

**停用规则**

```json
{
  "is_enable": "off",
  "expire_at": "2027-08-05T15:30:16+08:00"
}
```

<a id="page-32"></a>

### 执行入群自动审批策略

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy_strategy_id_execute.post.html

对策略关联的全部群发起全量扫描，命中白名单号码的入群申请自动审批通过。异步执行，约 10 分钟完成。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/join_approval_strategy/{strategy_id}/execute |
| HTTP Method | POST |
| 接口频率限制 | 60 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| strategy_id | string | 是 | 策略 ID |

##### 请求示例

```text
POST /v2/groups/join_approval_strategy/st_d83eca11e9/execute
{}
```

#### 响应

无

#### 响应示例

```json
{}
```

<a id="page-34"></a>

### 修改入群自动审批策略的白名单号码

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy_strategy_id_whitelist_users.post.html

对指定策略批量新增或删除白名单 QQ 号码，单次最多 10000 个，号码上限 10W。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/groups/join_approval_strategy/{strategy_id}/whitelist_users |
| HTTP Method | POST |
| 接口频率限制 | 60 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| strategy_id | string | 是 | 策略 ID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| op | string | 是 | 操作类型：add 新增号码，del 删除号码 |
| whitelist_users | []string | 是 | QQ 号码列表，单次最多 10000 个；使用字符串类型避免 JS 精度问题 |

##### 请求示例

**添加白名单**

```text
POST /v2/groups/join_approval_strategy/st_d83eca11e9/whitelist_users

{"op":"add","whitelist_users":["1234567","1234568"]}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| strategy_id | string | 策略 ID |
| whitelist_user_count | integer | 操作后策略当前白名单号码数（估算） |
| updated_at | string | 策略更新时间（RFC3339 格式） |

#### 响应示例

```json
{
  "strategy_id": "st_d83eca11e9",
  "whitelist_user_count": 2,
  "updated_at": "2026-08-05T15:45:28+08:00"
}
```

<a id="page-33"></a>

### 查询全局自定义菜单

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_menu.get.html

查询当前已设置的自定义菜单配置

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/menu |
| HTTP Method | GET |
| 接口频率限制 | 30 QPM |

##### 请求示例

**查询当前菜单**

```text
GET /v2/menu
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| version | integer | 当前菜单的版本号 |
| menu | Menu | 当前生效的菜单配置。未设置过菜单时该字段为空 |

**Menu**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| items | [] MenuItem | 菜单项列表，最多 10 个，按列表顺序从左到右展示 |

**MenuItem**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| name | string | 按钮名称，最多 10 个字符，一个中文汉字算2个字符 |
| type | string | 按钮类型，可选值：switch（开关）、send_message（发送消息）、link（链接跳转）、menu（含子菜单的折叠项） |
| sub_menu_items | [] SubMenuItem | 子菜单列表，仅 type=menu 时有效。子菜单最多 5 个，不支持再嵌套子菜单 |
| send_message | string | 发送的内容，仅 type=send_message 时有效。用户点击后该文本会自动填入聊天输入框 |
| link | string | 跳转链接 URL，仅 type=link 时有效。用户点击后跳转到该地址，链接必须以https://开头 |
| switch | Switch | 开关配置，仅 type=switch 时有效。定义开关的标识和默认状态 |

**SubMenuItem**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| name | string | 按钮名称，最多 14 个字符，约7个中文汉字 |
| type | string | 按钮类型，可选值：send_message（发送消息）、link（链接跳转）。二级菜单不支持 menu 类型 |
| send_message | string | 发送的内容，仅 type=send_message 时有效。用户点击后该文本会自动填入聊天输入框 |
| link | string | 跳转链接 URL，仅 type=link 时有效。用户点击后跳转到该地址，链接必须以https://开头 |

**Switch**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| switch_id | string | 开关唯一标识。用户切换开关状态后会发送一条消息，消息内容中会携带此字段。 例如 switch_id 为 "search" 时，用户打开开关后消息的ext字段中会携带 "search=1"的标识，关闭后不会携带这个标识 |
| default | boolean | 开关的初始状态。true 表示默认打开，false 表示默认关闭 |

#### 响应示例

**成功**

```json
{
  "menu": {
    "items": [
      {
        "type": "send_message",
        "name": "帮助",
        "send_message": "/help"
      }
    ]
  },
  "version": 1
}
```

<a id="page-35"></a>

### 修改全局自定义菜单

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_menu.put.html

修改自定义菜单。自定义菜单仅支持 C2C（单聊）场景，设置后对所有用户生效，不支持按用户维度区分

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/menu |
| HTTP Method | PUT |
| 接口频率限制 | 5 QPM |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| menu | Menu | 否 | 菜单配置。传入后会覆盖原有的完整菜单配置 |

**Menu**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| items | [] MenuItem | 否 | 菜单项列表，最多 10 个，按列表顺序从左到右展示 |

**MenuItem**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| name | string | 否 | 按钮名称，最多 10 个字符，一个中文汉字算2个字符 |
| type | string | 否 | 按钮类型，可选值：switch（开关）、send_message（发送消息）、link（链接跳转）、menu（含子菜单的折叠项） |
| sub_menu_items | [] SubMenuItem | 否 | 子菜单列表，仅 type=menu 时有效。子菜单最多 5 个，不支持再嵌套子菜单 |
| send_message | string | 否 | 发送的内容，仅 type=send_message 时有效。用户点击后该文本会自动填入聊天输入框 |
| link | string | 否 | 跳转链接 URL，仅 type=link 时有效。用户点击后跳转到该地址，链接必须以https://开头 |
| switch | Switch | 否 | 开关配置，仅 type=switch 时有效。定义开关的标识和默认状态 |

**SubMenuItem**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| name | string | 否 | 按钮名称，最多 14 个字符，约7个中文汉字 |
| type | string | 否 | 按钮类型，可选值：send_message（发送消息）、link（链接跳转）。二级菜单不支持 menu 类型 |
| send_message | string | 否 | 发送的内容，仅 type=send_message 时有效。用户点击后该文本会自动填入聊天输入框 |
| link | string | 否 | 跳转链接 URL，仅 type=link 时有效。用户点击后跳转到该地址，链接必须以https://开头 |

**Switch**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| switch_id | string | 否 | 开关唯一标识。用户切换开关状态后会发送一条消息，消息内容中会携带此字段。 例如 switch_id 为 "search" 时，用户打开开关后消息的ext字段中会携带 "search=1"的标识，关闭后不会携带这个标识 |
| default | boolean | 否 | 开关的初始状态。true 表示默认打开，false 表示默认关闭 |

##### 请求示例

**创建包含多种类型的菜单**

```text
{
  "menu": {
    "items": [
      {
        "type": "send_message",
        "name": "帮助",
        "send_message": "/help"
      },
      {
        "type": "link",
        "name": "官网",
        "link": "https://example.com"
      },
      {
        "type": "menu",
        "name": "更多",
        "sub_menu_items": [
          {
            "type": "send_message",
            "name": "设置",
            "send_message": "/settings"
          }
        ]
      }
    ]
  }
}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| version | integer | 本次修改后的菜单版本号，可用于后续判断配置是否有变更 |

#### 响应示例

**成功**

```json
{
  "version": 1
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 40030008 | URL 格式错误 | 确认 URL 以 https:// 开头 |
| 40030013 | 超出数量限制 | 请减少请求数量，具体限制值见返回信息中的 limit |
| 40030014 | 菜单类型不合法 | menu.type 仅支持 switch/send_message/link/menu |
| 40030016 | 必填字段缺失 | 检查必填字段是否全部正确传入 |
| 40030020 | 内容存在安全风险，请修改后重试 | 请检查菜单/面板内容是否包含敏感信息 |

<a id="page-37"></a>

### 查询指令面板列表

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels.get.html

分页拉取指定场景下已生效的指令面板列表，按设置时间倒序排列。必须传入 scope 参数进行场景筛选

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/panels |
| HTTP Method | GET |
| 接口频率限制 | 30 QPM |

##### 查询参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| scope | string | 是 | 生效场景，可选值：c2c（单聊）、group（群聊）、channel（文字子频道）、dm（频道私信）。 按指定场景筛选面板列表 |
| cursor | string | 否 | 分页游标。首次请求不传或传空串，后续请求传入上次响应中的 next_cursor 值 |
| limit | integer | 否 | 每页拉取条数，默认 20，最大 50 |

##### 请求示例

**查询 c2c 场景面板（第一页）**

```text
GET /v2/panels?scope=c2c&limit=10
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| records | [] PanelRecord | 面板记录列表，按设置时间倒序排列 |
| next_cursor | string | 下一页游标。空串表示已到最后一页，无更多数据 |
| is_end | boolean | 是否已拉取到最后一页。true 表示无更多数据 |

**PanelRecord**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| panel_id | string | 面板 ID |
| scope | string | 生效场景，可选值：c2c（单聊）、group（群聊）、channel（文字子频道）、dm（频道私信） |
| target_type | string | 作用范围，可选值：all（全局配置）、specific（指定用户/群生效）。仅 c2c/group 场景可能为 specific |
| panel | Panel | 面板配置内容 |
| created_at | string | 面板创建时间，RFC3339 格式（如 2024-01-15T10:30:00Z） |
| updated_at | string | 面板更新时间，RFC3339 格式（如 2024-01-15T10:30:00Z） |
| version | integer | 面板版本号 |

**Panel**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| items | [] PanelItem | 面板元素列表，定义面板中展示的指令或链接项，一个指令面板里最多配置 20 个面板元素 |
| remark | string | 面板备注，用于开发者标记面板用途，最多 255 个字符，不对用户展示 |
| version | integer | 当前版本号 |

**PanelItem**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| name | string | 元素名称。type=command 时用户点击后该内容会填入聊天输入框；type=link 时仅用于面板展示 最多 14 个字符，约 7 个中文汉字 |
| desc | string | 元素描述，用于补充说明该指令或链接的功能，在面板中展示给用户 最多 30 个字符，约 15 个中文汉字 |
| type | string | 元素类型，可选值：command（指令）、link（链接跳转） |
| only_admin | boolean | 是否仅管理员可操作。true 时仅频道/群管理员可点击，false 时所有用户可点击 |
| link | string | 跳转链接 URL，仅 type=link 时有效。用户点击后在浏览器中打开该地址 |

#### 响应示例

**成功**

```json
{
  "records": [
    {
      "panel_id": "p_102030405_x8k2",
      "scope": "c2c",
      "target_type": "all",
      "panel": {
        "items": [
          {
            "type": "command",
            "name": "查询天气",
            "desc": "查询当前天气"
          }
        ]
      },
      "version": 1
    }
  ],
  "next_cursor": "",
  "is_end": true
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 40030001 | 参数错误 | 检查请求参数是否正确 |
| 40030011 | 生效场景不合法 | scope 仅支持 c2c/group/channel/dm |

<a id="page-38"></a>

### 创建指令面板

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels.post.html

创建指令面板。支持 c2c（单聊）、group（群聊）、channel（文字子频道）、dm（频道私信）四种场景。其中 c2c 和 group 场景支持按指定用户或群生效（target_type=specific），channel 和 dm 场景仅支持全局配置（target_type=all）

* 一个机器人最多创建 20 个指令面板

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/panels |
| HTTP Method | POST |
| 接口频率限制 | 10 QPM |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| scope | string | 是 | 生效场景，可选值：c2c（单聊）、group（群聊）、channel（文字子频道）、dm（频道私信）。 四种场景均支持创建面板，但 channel 和 dm 场景仅支持全局配置（target_type 只能为 all） |
| target_type | string | 否 | 作用范围，可选值：all（对该场景下所有用户/群生效）、specific（仅对指定用户/群生效）。 仅 c2c 和 group 场景支持 specific；channel 和 dm 场景只能传 all |
| user_openids | []string | 否 | 用户 openid 列表，仅 c2c 场景且 target_type=specific 时有效。 指定面板对这些用户生效，一次最多传 20 个。后续可通过「修改指令面板关联对象」接口增删 |
| group_openids | []string | 否 | 群 openid 列表，仅 group 场景且 target_type=specific 时有效。 指定面板对这些群生效，一次最多传 20 个。后续可通过「修改指令面板关联对象」接口增删 |
| panel | Panel | 是 | 面板配置内容，定义面板中展示的指令和链接项 |

**Panel**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| items | [] PanelItem | 否 | 面板元素列表，定义面板中展示的指令或链接项，一个指令面板里最多配置 20 个面板元素 |
| remark | string | 否 | 面板备注，用于开发者标记面板用途，最多 255 个字符，不对用户展示 |
| version | integer | 否 | 当前版本号 |

**PanelItem**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| name | string | 否 | 元素名称。type=command 时用户点击后该内容会填入聊天输入框；type=link 时仅用于面板展示 最多 14 个字符，约 7 个中文汉字 |
| desc | string | 否 | 元素描述，用于补充说明该指令或链接的功能，在面板中展示给用户 最多 30 个字符，约 15 个中文汉字 |
| type | string | 否 | 元素类型，可选值：command（指令）、link（链接跳转） |
| only_admin | boolean | 否 | 是否仅管理员可操作。true 时仅频道/群管理员可点击，false 时所有用户可点击 |
| link | string | 否 | 跳转链接 URL，仅 type=link 时有效。用户点击后在浏览器中打开该地址 |

##### 请求示例

**创建 c2c 全局面板**

```text
{
  "scope": "c2c",
  "target_type": "all",
  "panel": {
    "items": [
      {
        "type": "command",
        "name": "查询天气",
        "desc": "查询当前天气"
      },
      {
        "type": "link",
        "name": "更多服务",
        "link": "https://example.com"
      }
    ],
    "remark": "C2C面板"
  }
}
```

**创建 group 指定群面板**

```text
{
  "scope": "group",
  "target_type": "specific",
  "group_openids": [
    "openid_group_001",
    "openid_group_002"
  ],
  "panel": {
    "items": [
      {
        "type": "command",
        "name": "群签到",
        "desc": "每日签到"
      }
    ]
  }
}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| panel_id | string | 新创建的面板 ID。后续修改、删除、查询详情均需使用此 ID |

#### 响应示例

**成功**

```json
{
  "panel_id": "p_x8k2x8k2x8k2"
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 40030008 | URL 格式错误 | 确认 URL 以 https:// 开头 |
| 40030009 | 指令面板操作进行中，请稍后重试 | 存在并发操作冲突，请稍后重试 |
| 40030011 | 生效场景不合法 | scope 仅支持 c2c/group/channel/dm |
| 40030012 | 生效范围不合法 | target_type 仅支持 all/specific；channel/dm 场景仅支持 all |
| 40030013 | 超出数量限制 | 请减少请求数量，具体限制值见返回信息中的 limit |
| 40030015 | 面板元素类型不合法 | panel_item.type 仅支持 command/link |
| 40030016 | 必填字段缺失 | 检查必填字段是否全部正确传入 |
| 40030018 | 当前场景不支持此操作 | 检查 scope 是否支持当前操作 |
| 40030020 | 内容存在安全风险，请修改后重试 | 请检查菜单/面板内容是否包含敏感信息 |
| 40030021 | 全局面板不支持添加指定关联对象 | target_type=all 的面板不支持此操作，请使用 specific 模式 |

<a id="page-39"></a>

### 删除指令面板

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels_panel_id.delete.html

删除指定的指令面板。删除后该面板不再对任何用户或群生效

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/panels/{panel_id} |
| HTTP Method | DELETE |
| 接口频率限制 | 10 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| panel_id | string | 是 | 面板 ID |

##### 请求示例

**删除面板**

```text
DELETE /v2/panels/p_x8k2x8k2x8k2
```

#### 响应

无

#### 响应示例

**成功**

```json
{}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 40030006 | 指令面板不存在 | 确认 panel_id 是否正确 |

<a id="page-40"></a>

### 查询指令面板详情

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels_panel_id.get.html

查询指定指令面板的完整配置详情，包括面板内容、生效场景、生效范围，以及关联的用户或群 openid 列表

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/panels/{panel_id} |
| HTTP Method | GET |
| 接口频率限制 | 30 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| panel_id | string | 是 | 面板 ID |

##### 请求示例

**查询面板详情**

```text
GET /v2/panels/p_x8k2x8k2x8k2
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| panel_id | string | 面板 ID |
| scope | string | 生效场景，可选值：c2c（单聊）、group（群聊）、channel（文字子频道）、dm（频道私信） |
| target_type | string | 作用范围，可选值：all（全局配置）、specific（指定用户/群生效）。仅 c2c/group 场景可能为 specific |
| panel | Panel | 面板配置内容 |
| created_at | string | 面板创建时间，RFC3339 格式（如 2024-01-15T10:30:00Z） |
| updated_at | string | 面板更新时间，RFC3339 格式（如 2024-01-15T10:30:00Z） |
| version | integer | 面板版本号 |
| user_openids | []string | 关联的用户 openid 列表。仅 c2c 场景且 target_type=specific 时返回，最多 1000 条 |
| group_openids | []string | 关联的群 openid 列表。仅 group 场景且 target_type=specific 时返回，最多 1000 条 |

**Panel**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| items | [] PanelItem | 面板元素列表，定义面板中展示的指令或链接项，一个指令面板里最多配置 20 个面板元素 |
| remark | string | 面板备注，用于开发者标记面板用途，最多 255 个字符，不对用户展示 |
| version | integer | 当前版本号 |

**PanelItem**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| name | string | 元素名称。type=command 时用户点击后该内容会填入聊天输入框；type=link 时仅用于面板展示 最多 14 个字符，约 7 个中文汉字 |
| desc | string | 元素描述，用于补充说明该指令或链接的功能，在面板中展示给用户 最多 30 个字符，约 15 个中文汉字 |
| type | string | 元素类型，可选值：command（指令）、link（链接跳转） |
| only_admin | boolean | 是否仅管理员可操作。true 时仅频道/群管理员可点击，false 时所有用户可点击 |
| link | string | 跳转链接 URL，仅 type=link 时有效。用户点击后在浏览器中打开该地址 |

#### 响应示例

**成功**

```json
{
  "panel_id": "p_x8k2x8k2x8k2",
  "scope": "group",
  "target_type": "specific",
  "panel": {
    "items": [
      {
        "type": "command",
        "name": "群签到",
        "desc": "每日签到"
      }
    ]
  },
  "version": 1,
  "user_openids": [],
  "group_openids": [
    "openid_group_001"
  ]
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 40030006 | 指令面板不存在 | 确认 panel_id 是否正确 |

<a id="page-41"></a>

### 修改指令面板

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels_panel_id.put.html

修改指定指令面板的配置内容，包括面板元素列表和备注。不影响已关联的用户/群列表

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/panels/{panel_id} |
| HTTP Method | PUT |
| 接口频率限制 | 10 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| panel_id | string | 是 | 面板 ID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| panel | Panel | 是 | 面板配置内容。传入后会覆盖原有的面板元素列表和备注，不影响已关联的用户/群列表 |

**Panel**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| items | [] PanelItem | 否 | 面板元素列表，定义面板中展示的指令或链接项，一个指令面板里最多配置 20 个面板元素 |
| remark | string | 否 | 面板备注，用于开发者标记面板用途，最多 255 个字符，不对用户展示 |
| version | integer | 否 | 当前版本号 |

**PanelItem**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| name | string | 否 | 元素名称。type=command 时用户点击后该内容会填入聊天输入框；type=link 时仅用于面板展示 最多 14 个字符，约 7 个中文汉字 |
| desc | string | 否 | 元素描述，用于补充说明该指令或链接的功能，在面板中展示给用户 最多 30 个字符，约 15 个中文汉字 |
| type | string | 否 | 元素类型，可选值：command（指令）、link（链接跳转） |
| only_admin | boolean | 否 | 是否仅管理员可操作。true 时仅频道/群管理员可点击，false 时所有用户可点击 |
| link | string | 否 | 跳转链接 URL，仅 type=link 时有效。用户点击后在浏览器中打开该地址 |

##### 请求示例

**修改面板元素**

```text
{
  "panel": {
    "items": [
      {
        "type": "command",
        "name": "新指令",
        "desc": "更新后的指令"
      }
    ],
    "remark": "更新备注"
  }
}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| version | integer | 本次修改后的面板版本号 |

#### 响应示例

**成功**

```json
{
  "version": 1
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 40030006 | 指令面板不存在 | 确认 panel_id 是否正确 |
| 40030008 | URL 格式错误 | 确认 URL 以 https:// 开头 |
| 40030009 | 指令面板操作进行中，请稍后重试 | 存在并发操作冲突，请稍后重试 |
| 40030013 | 超出数量限制 | 请减少请求数量，具体限制值见返回信息中的 limit |
| 40030015 | 面板元素类型不合法 | panel_item.type 仅支持 command/link |
| 40030016 | 必填字段缺失 | 检查必填字段是否全部正确传入 |
| 40030018 | 当前场景不支持此操作 | 检查 scope 是否支持当前操作 |
| 40030020 | 内容存在安全风险，请修改后重试 | 请检查菜单/面板内容是否包含敏感信息 |
| 40030021 | 全局面板不支持添加指定关联对象 | target_type=all 的面板不支持此操作，请使用 specific 模式 |

<a id="page-43"></a>

### 修改指令面板关联对象

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels_panel_id_target.put.html

对指定指令面板关联的用户或群进行添加或删除操作。c2c 场景操作用户 openid，group 场景操作群 openid。channel 和 dm 场景为全局配置，不支持此操作

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/panels/{panel_id}/target |
| HTTP Method | PUT |
| 接口频率限制 | 60 QPM |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| panel_id | string | 是 | 面板 ID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| op | string | 是 | 操作类型，可选值：add（添加关联对象）、del（移除关联对象） |
| user_openids | []string | 否 | 用户 openid 列表，仅 c2c 场景有效，一次最多 20 个 |
| group_openids | []string | 否 | 群 openid 列表，仅 group 场景有效，一次最多 20 个 |

##### 请求示例

**添加群关联**

```text
{
  "op": "add",
  "group_openids": [
    "openid_group_003"
  ]
}
```

**删除用户关联**

```text
{
  "op": "del",
  "user_openids": [
    "openid_user_001"
  ]
}
```

#### 响应

无

#### 响应示例

**成功**

```json
{}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 40030013 | 超出数量限制 | 请减少请求数量，具体限制值见返回信息中的 limit |
| 40030017 | 操作类型不合法 | op 仅支持 add/del |
| 40030018 | 当前场景不支持此操作 | 检查 scope 是否支持当前操作 |
| 40030021 | 全局面板不支持添加指定关联对象 | target_type=all 的面板不支持此操作，请使用 specific 模式 |

<a id="page-44"></a>

### 单聊分片上传完成

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_id_upload_part_finish.post.html

通知服务端某个分片已上传完成。全部分片完成后，用 upload_id 作为 MediaUpload 的 upload_id 字段调一次上传接口完成合并

分片上传第二步。每个分片 PUT 到预签名 URL 成功后调用，通知服务端该分片已上传完成。 全部分片完成后，携带 upload_id 调用 /v2/users/{user_openid}/files 完成合并。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/users/{user_id}/upload_part_finish |
| HTTP Method | POST |
| 接口频率限制 | 10 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| user_id | string | 是 | 用户 OpenID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| upload_id | string | 否 | 上传任务 ID |
| part_index | integer | 否 | 分片序号 |
| block_size | string | 否 | 分块大小（字节） |
| md5 | string | 否 | 分片 MD5 |

##### 请求示例

**通知分片 0 上传完成**

```text
POST /v2/users/A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4/upload_part_finish
{
  "upload_id": "upload_a1b2c3d4e5f6",
  "part_index": 0,
  "block_size": "10485760",
  "md5": "c4d8c5f3a2b1e0f9a8b7c6d5e4f3a2b1"
}
```

#### 响应

无

#### 响应示例

**分片完成确认**

```json
{}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 850018 | 群被禁言或者机器人被禁言 | 请检查机器人是否被禁言 |
| 850019 | 不支持的文件格式 | 请检查 file_type 是否正确 |
| 850026 | 下载原始文件失败 | 请检查 URL 是否可访问或重试 |
| 850031 | 上传文件超过大小限制 | 请减小文件大小 |
| 850027 | 发送数据超时 | 请稍后重试 |
| 10000 | 不支持的操作 | 请检查请求参数 |
| 40093001 | 文件上传失败，请重试 | 分片转存 BDH 通道异常，请重试 |
| 40093002 | 超过今天发送文件容量上限 | 请明天再试或减少文件大小 |

<a id="page-42"></a>

### 单聊富媒体预上传

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_id_upload_prepare.post.html

单聊大文件分片上传前的准备工作。返回 upload_id、分片预签名 URL 和上传配置。 后续将文件按 block_size 分片，逐片 PUT 到预签名 URL，每片完成后调用分片完成接口。

大文件分片上传第一步。传入文件大小、MD5/SHA1 校验值，服务端返回 upload_id 和各分片预签名 URL。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/users/{user_id}/upload_prepare |
| HTTP Method | POST |
| 接口频率限制 | 10 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| user_id | string | 是 | 用户 OpenID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| file_type | integer | 是 | 业务类型。1=图片, 2=视频, 3=语音, 4=文件 |
| file_size | string | 是 | 文件大小（字节） |
| file_name | string | 是 | 文件名 |
| md5 | string | 是 | 整个文件的 MD5 |
| sha1 | string | 是 | 整个文件的 SHA1 |
| md5_10m | string | 是 | 文件前 10002432 字节（约 10MB）的 MD5 校验值 |

##### 请求示例

**预上传视频文件**

```text
POST /v2/users/A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4/upload_prepare
{
  "file_type": 2,
  "file_size": "31457280",
  "file_name": "demo.mp4",
  "md5": "d41d8cd98f00b204e9800998ecf8427e",
  "sha1": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
  "md5_10m": "c4d8c5f3a2b1e0f9a8b7c6d5e4f3a2b1"
}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| upload_id | string | 上传任务 ID，后续分片上传和完成合并时需携带 |
| block_size | string | 分块大小（字节），默认 5MB。客户端按此大小对文件分片 |
| parts | [] UploadPart | 分片列表，每个分片包含一个预签名上传 URL |
| upload_config | UploadConfig | 上传配置，由后台下发控制客户端上传行为 |

**UploadPart**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| index | integer | 分片序号，从 0 开始 |
| presigned_url | string | 预签名上传 URL，客户端通过 HTTP PUT 将分片数据上传到此 URL |
| block_size | string | 该分块的大小（字节） |

**UploadConfig**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| concurrency | integer | 上传并发数，默认 1 |
| retry_timeout | integer | 重试超时时间（秒），默认 300（5分钟） |
| retry_delay | integer | 重试延迟（秒），默认 1 |

#### 响应示例

**预上传成功（3 个分片）**

```json
{
  "upload_id": "upload_a1b2c3d4e5f6",
  "block_size": "10485760",
  "parts": [
    {
      "index": 0,
      "presigned_url": "https://cos.example.com/upload?partNumber=1&sign=aaa",
      "block_size": "10485760"
    },
    {
      "index": 1,
      "presigned_url": "https://cos.example.com/upload?partNumber=2&sign=bbb",
      "block_size": "10485760"
    },
    {
      "index": 2,
      "presigned_url": "https://cos.example.com/upload?partNumber=3&sign=ccc",
      "block_size": "10485760"
    }
  ],
  "upload_config": {
    "concurrency": 1,
    "retry_timeout": 300,
    "retry_delay": 1
  }
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 850018 | 群被禁言或者机器人被禁言 | 请检查机器人是否被禁言 |
| 850019 | 不支持的文件格式 | 请检查 file_type 是否正确 |
| 850026 | 下载原始文件失败 | 请检查 URL 是否可访问或重试 |
| 850031 | 上传文件超过大小限制 | 请减小文件大小 |
| 850027 | 发送数据超时 | 请稍后重试 |
| 10000 | 不支持的操作 | 请检查请求参数 |
| 40093001 | 文件上传失败，请重试 | 申请上传失败，请重试 |

<a id="page-47"></a>

### 单聊富媒体上传

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_files.post.html

上传图片/视频/语音到单聊，返回 file_info 用于发送消息接口的 media 字段。 用单聊接口上传的文件仅能发送到单聊。 文件类型与大小限制:

* 1=图片(png/jpg): 软限制 20MB, 硬限制 200MB
* 2=视频(mp4): 软限制 30MB, 硬限制 200MB
* 3=语音(silk): 软限制 20MB, 硬限制 200MB
* 4=文件: 软限制 200MB, 硬限制 200MB 超过软限制会降级为文件类型上传，超过硬限制会报错。

支持三种上传方式，按实际文件大小和资源来源选择。

#### 一、支持的上传方式

| 方式 | 说明 | 限制 / 注意 |
| --- | --- | --- |
| URL 上传 | 传入 url，由平台下载并转存 | 服务端下载资源可能因网络等原因失败 |
| 分片上传合并 | 先通过 upload_prepare + upload_part_finish 完成分片上传，再携带 upload_id 调用本接口完成合并 | 推荐使用 |
| 直接上传二进制数据 | 直接传文件二进制内容 | 数据大小不能超过 5M，超过建议使用分片上传 |

#### 二、推荐流程：分片上传

1. 调用 `upload_prepare`，获取 `upload_id`、`block_size` 以及各分片的预签名 URL。
2. 按 `block_size` 将文件切分为多个分片，逐片通过 HTTP `PUT` 上传到对应的预签名 URL。
3. 每片 `PUT` 成功后，调用 `upload_part_finish` 通知服务端该分片上传完成。
4. 全部分片上传完成后，携带 `upload_id` 调用本接口完成合并，返回 `file_info`。

#### 三、注意事项

* URL 上传存在服务端下载失败的可能，若遇到下载失败，可先将资源下载到本地，再通过**直接上传二进制数据** 的方式上传。
* 二进制直传有 5M 大小上限，文件较大时请改用分片上传。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/users/{user_openid}/files |
| HTTP Method | POST |
| 接口频率限制 | 50 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| user_openid | string | 是 | 用户 OpenID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| file_type | integer | 否 | 媒体类型。1=图片, 2=视频, 3=语音, 4=文件 图片支持 png/jpg，视频支持 mp4，语音支持 silk |
| url | string | 否 | 媒体资源的 URL，需以 http 开头，平台会下载并转存 分片上传合并时可为空 |
| srv_send_msg | boolean | 否 | true=直接发送消息并占用主动消息频次，返回中包含消息 ID false=仅返回 file_info，用于后续发送消息接口的 media 字段 |
| upload_id | string | 否 | 分片上传任务 ID。来自 UploadPrepare 响应的 upload_id， 传入后走分片上传合并路径，url 可为空 |
| file_name | string | 否 | 文件名 (分片上传或者二进制上传时必填） |
| file_data | string | 否 | 直接上传二进制数据。 直接上传二进制有大小限制，需要在5M以内，如果超过则需要使用URL上传或者分片上传。 |

##### 请求示例

**URL 上传图片**

```text
POST /v2/users/A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4/files
{
  "file_type": 1,
  "url": "https://example.com/image.png",
  "srv_send_msg": false
}
```

**分片上传合并**

```text
POST /v2/users/A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4/files
{
  "file_type": 2,
  "srv_send_msg": false,
  "file_name": "video.mp4",
  "upload_id": "upload_a1b2c3d4e5f6"
}
```

**二进制上传**

```text
POST /v2/users/A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4/files

{
  "file_type": 1,
  "file_name": "111.png",
  "file_data": "xxxx图片的二进制数据"
}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| file_uuid | string | 文件唯一 ID |
| file_info | string | 文件信息，用于发送消息接口的 media.file_info 字段。 内部为序列化的二进制数据，开发者无需解析，直接透传即可 |
| ttl | integer | file_info 有效期（秒）。到期后需重新上传。 0 表示可长期使用 |
| id | string | 发送消息的唯一 ID。仅 srv_send_msg=true 时返回 |
| raw_url | string | 文件下载链接（COS 预签名 GET URL），有效期与 ttl 一致 仅分片上传合并（upload_id 路径）且 file_type 为图片/视频/语音时返回； URL 直传和文件类型(file_type=4)不返回此字段 |

#### 响应示例

**上传成功**

```json
{
  "file_uuid": "uuid_a1b2c3d4e5f6",
  "file_info": "AE86C5D3F0E14B238C656C0F6DD1D0479C",
  "ttl": 300
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 850018 | 群被禁言或者机器人被禁言 | 请检查机器人是否被禁言 |
| 850019 | 不支持的文件格式 | 请检查 file_type 是否正确 |
| 850026 | 下载原始文件失败 | 请检查 URL 是否可访问或重试 |
| 850031 | 上传文件超过大小限制 | 请减小文件大小 |
| 850027 | 发送数据超时 | 请稍后重试 |
| 10000 | 不支持的操作 | 请检查请求参数 |
| 40093001 | 文件上传失败，请重试 | 大文件分片上传中 BDH 通道异常，请重试 |
| 40093002 | 超过今天发送文件容量上限 | 请明天再试或减少文件大小 |

<a id="page-46"></a>

### 发送单聊消息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_messages.post.html

向指定用户发送私聊消息。

* 被动消息有效时间 **60 分钟**，每个消息最多回复 **4 次**
* 群消息私聊回复：`msg_id` 可传群消息的 ID，私聊回复该群消息的发送者
  * 要求该用户与机器人为好友关系，且 `user_openid` 必须是该群消息的发送者
  * 有效时间与回复次数按群消息规则计算（**60 分钟**、**5 次**；机器人开发者为该群群主或管理员时为 **50 次**），且与群内回复共用同一个 `msg_id` 的次数上限
* 主动消息频控规则:
  * Bot 维度（发送方）：企业认证/个人身份证认证 **10/qps**；未认证 **5/qps** 且 **30/qpm**
  * 单关系维度（接收方）：**20/qpm**，每个好友 1 天最多接收 **1000** 条
* 互动召回消息：在用户主动与机器人对话之后，机器人在未来 30 天内可下发互动召回消息给用户（消息类型与当前机器人拥有的消息类型权限一致），每个周期内可下发一条。分别为：当天、1 - 3 天、3 - 7 天、7 - 30 天，合计：4 个周期。在发消息接口中使用 is_wakeup 字段声明使用该能力。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/users/{user_openid}/messages |
| HTTP Method | POST |
| 接口频率限制 | 100 QPS，包括主动、被动等所有消息类型 |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| user_openid | string | 是 | 用户 OpenID |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| msg_type | integer | 否 | 消息类型。决定哪个内容字段生效: 0=纯文本(content) 2=Markdown(markdown) 6=输入中状态（input_notify) 7=富媒体(media) 8=图文卡片(card) |
| content | string | 否 | 文本内容。msg_type=0 时为全文 注意: 传了 markdown 后此字段必须为空 |
| markdown | MessageMarkdown | 否 | Markdown 消息。msg_type=2 时必填 注意: 填写此字段后 content/ark 必须全为空 |
| keyboard | Keyboard | 否 | 内嵌键盘。短形式只传 id，长形式传 content.rows |
| msg_id | string | 否 | 被动回复的消息 ID。从 C2C_MESSAGE_CREATE 等事件的 d.id 获取，60 分钟内有效。也可传 GROUP_AT_MESSAGE_CREATE、GROUP_MESSAGE_CREATE 事件的 d.id，私聊回复该群消息的发送者，要求为好友关系，有效时间与次数按群消息规则计算 |
| event_id | string | 否 | 被动回复的事件 ID。从事件最外层的id获取。与 msg_id 二选一，支持事件："INTERACTION_CREATE"、"C2C_MSG_RECEIVE"、"FRIEND_ADD" |
| msg_seq | integer | 否 | 回复消息的序号，与 msg_id 联合使用，避免相同消息 id 回复重复发送，不填默认是 1。相同的 msg_id + msg_seq 重复发送会失败。 |
| media | MediaInfo | 否 | 富媒体消息。msg_type=7 时填写，file_info 来自 /v2/users/{user_openid}/files |
| message_reference | MessageReference | 否 | 引用回复。填写后以引用形式展示，关联上下文 |
| is_wakeup | boolean | 否 | 指明发送消息为互动召回消息，与 msg_id，event_id 互斥使用 |
| card | MessageCard | 否 | msg_type=8时必须填写 |
| input_notify | InputNotify | 否 | 输入中状态，msg_type=6时使用 |
| suggest_prompt | []SuggestPrompt | 否 | 自动建议结构 可使用消息类型：文本，md 一个消息最多3个自动建议，每条建议最多为20个汉字，不能为空。 |

**MessageMarkdown**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| template_id | integer | 否 | 【已废弃】平台 Markdown 模板 ID。使用模板时填写，非模板不传 |
| content | string | 否 | Markdown 内容。支持的格式参考文档： Markdown (opens new window) |
| custom_template_id | string | 否 | 【已废弃】自定义模板 ID，与 template_id 二选一 |
| force_verify_image_resource | boolean | 否 | 是否校验图片转存结果，当为true时，如果出现图片转存失败，则会返回错误，消息不会发送。 默认为false |

**Keyboard**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| id | string | 否 | 内嵌键盘模板 ID。使用平台预设模板时填写此字段 |
| content | KeyboardContent | 否 | 自定义键盘布局。与 id 互斥，用于自定义按钮 |

**KeyboardContent**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| rows | [] Row | 否 | 按钮行列表 |

**Row**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| buttons | [] Button | 否 | 行内按钮，从左到右排列 |

**Button**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| id | string | 否 | 按钮 ID。同一键盘内唯一 |
| render_data | RenderData | 否 | 按钮渲染 |
| action | Action | 否 | 按钮点击行为 |
| group_id | string | 否 | 分组ID, 同一分组内有一个按钮操作后, 其它按钮则变灰不可点击 注意:只有当action.type = 1 时才有效 |

**RenderData**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| label | string | 否 | 按钮文字，最多 10 字符 |
| visited_label | string | 否 | 点击后文字，不传则保持不变 |
| style | integer | 否 | 0：灰色线框，1：蓝色线框 3: 白色背景+红色字体, 4:蓝色背景+白色字体 |

**Action**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| type | integer | 否 | 0：跳转按钮：http 或 小程序 1：回调按钮：回调后台接口, data 传给后台， 2：指令按钮：自动在输入框插入 @bot data |
| permission | Permission | 否 | 操作权限 |
| data | string | 否 | 回调数据。type=1/2 时必填 |
| click_limit | integer | 否 | 【已废弃】可点击次数限制。0=无限 |
| unsupport_tips | string | 否 | 版本过低时提示文案 |
| enter | boolean | 否 | 指令按钮可用，点击按钮后直接自动发送 data，仅单聊可用，默认 false。支持版本 8983 |
| reply | boolean | 否 | 指令按钮可用，指令是否带引用回复本消息，默认 false。支持版本 8983 |
| anchor | integer | 否 | 本字段仅在指令按钮下有效，设置后后会忽略 action.enter 配置。 设置为 1 时，点击按钮自动唤起启手Q选图器，其他值暂无效果。 （仅支持手机端版本 8983+ 的单聊场景，桌面端不支持） |
| modal | Modal | 否 | 用户点击二次确认操作 |

**Permission**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| type | integer | 否 | 0=指定用户, 1=管理员, 2=所有人 |
| specify_user_ids | []string | 否 | 有权限的用户 id 的列表 |
| specify_role_ids | []string | 否 | 有权限的身份组 id 的列表（仅频道可用） |

**Modal**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| content | string | 否 | 二次确认的提示文本,如果不为空则会进行二次确认. 注意:最多40个字符, 不能有URL |
| confirm_text | string | 否 | 二次确认提示确认按钮中展示的文字,可以为空,  默认为"确认" 注意:最多4个字符 |
| cancel_text | string | 否 | 二次确认提示取消按钮中的文字,可以为空,默认为"取消" 注意:最多4个字符 |

**MediaInfo**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| file_info | string | 否 | 文件数据。来自文件上传接口返回值 |

**MessageReference**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| message_id | string | 否 | 被引用消息 ID，例如REFIDX_xxxxxx - 非机器人发的消息，从消息事件的 MessageScene 的 ext 数组， msg_idx 字段中获取 - 机器人自己发的消息，从发消息请求响应 ext_info.ref_idx 获取 |

**MessageCard**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| type | string | 否 | 卡片类型：tuwen： 图文卡片 |
| content | object | 否 | 卡片消息中上传的元素 当type=tuwen, 时必须包括: title(1-50 字符), description(1-200 字符), url(必须为https,链接长度≤ 1024 字符), pic_url(必须为https,链接长度≤ 1024 字符) |

**InputNotify**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| input_type | integer | 否 | 填1 |
| input_second | integer | 否 | 状态持续时间，最长60s |

**SuggestPrompt**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| text | string | 否 | 建议文本，点击后直接作为用户消息发送 |

##### 请求示例

**文本消息 (msg_type=0)**

```text
POST /v2/users/A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4/messages
{
  "content": "你好，欢迎使用机器人助手！",
  "msg_type": 0,
  "msg_id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "msg_seq": 1
}
```

**Markdown 消息 (msg_type=2)**

```text
POST /v2/users/A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4/messages
{
  "msg_type": 2,
  "markdown": {
    "content": "# 今日推荐\n\n**精选文章**\n> 知识就是力量，学习永无止境\n\n[点击查看详情](https://example.com)"
  },
  "keyboard": {
    "id": "1070001"
  },
  "msg_id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "msg_seq": 1
}
```

**输入状态通知 (msg_type=6)**

```text
POST /v2/users/A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4/messages
{
  "msg_type": 6,
  "input_notify": {
    "input_type": 1,
    "input_second": 60
  },
  "msg_id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "msg_seq": 1
}
```

**富媒体消息 (msg_type=7)**

```text
POST /v2/users/A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4/messages
{
  "msg_type": 7,
  "media": {
    "file_info": "AE86C5D3F0E14B238C656C0F6DD1D0479C"
  },
  "msg_id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "msg_seq": 1
}
```

**图文卡片消息 (msg_type=8)**

```text
POST /v2/users/A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4/messages
{
  "msg_type": 8,
  "card": {
    "type": "tuwen",
    "content": {
      "title":       "今日天气预报",
      "description": "深圳 多云转晴 24°C~32°C，紫外线强，注意防晒",
      "url":         "https://xxx",
      "pic_url":     "https://xx.png"
    }
  },
  "msg_id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "msg_seq": 1
}
```

**文本消息带自动建议**

```text
{
  "msg_type": 0,
  "content": "suggest_prompt 示例：这条消息带 3 条自动建议",
  "suggest_prompt": [
    { "text": "今天适合做点什么？" },
    { "text": "讲个冷笑话" },
    { "text": "推荐一部电影" }
  ]
}
```

**Markdown消息带自动建议**

```text
{
  "msg_type": 2,
  "markdown": {
    "content": "## suggest_prompt 示例\n\n这是一条 **Markdown** 消息，下面三条建议来自 `suggest_prompt`。"
  },
  "suggest_prompt": [
    { "text": "把这段总结成三点" },
    { "text": "换一种更正式的语气" },
    { "text": "再补充一个例子" }
  ]
}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 消息 ID，可用于后续撤回 |
| timestamp | string | 发送时间，RFC3339 东八区 |
| ext_info | MessageExtInfo | 扩展信息 |

**MessageExtInfo**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| ref_idx | string | 引用消息索引。对应消息时间ext里的msg_idx与ref_msg_idx |

#### 响应示例

**消息发送成功**

```json
{
  "id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "timestamp": "2026-07-21T10:30:00+08:00"
}
```

**消息发送成功（含扩展信息）**

```json
{
  "id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "timestamp": "2026-07-21T10:30:00+08:00",
  "ext_info": {
    "ref_idx": "REFIDX_xxxxxxxxxxxxxxxxxxxx=="
  }
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 22006 | 消息类型与内容不匹配 | 请检查msg_type与content是否对应 |
| 50059 | 输入类型错误 | 请检查输入类型 |
| 304004 | 无权限使用该ARK模板 | 请先申请ARK模板权限 |
| 304061 | 消息内容无效 | 请检查消息格式是否符合要求 |
| 304062 | 订阅按钮数量达到上限 | 请减少按钮数量 |
| 304064 | 订阅消息未授权 | 请先引导用户授权订阅消息 |
| 304080 | 文件信息无效 | 请检查文件信息格式是否正确 |
| 304103 | 消息ID已过期，不能回复 | 请在收到消息后尽快回复 |
| 340067 | 获取机器人信息失败 | 请检查机器人状态 |
| 40034004 | 富媒体信息转存失败 | 请重试 |
| 40034005 | 回复消息msg_id已过期 | 请在收到消息后尽快回复 |
| 40034006 | 消息内容违规 | 请修改消息内容后重试 |
| 40034008 | markdown参数有空值 | 请确保所有Markdown参数都有值 |
| 40034009 | markdown参数有换行符 | 请移除Markdown参数中的换行符 |
| 40034010 | 模版参数中不能含有markdown语法 | 请使用纯文本参数，不要包含Markdown语法 |
| 40034011 | 无效的markdown内容 | 请检查Markdown语法是否正确 |
| 40034024 | 请求参数msg_id无效或越权 | 请检查msg_id是否正确 |
| 40034025 | 请求参数event_id无效 | 请检查event_id是否正确 |
| 40034026 | 请求参数event_id已过期 | 请在收到事件后尽快回复 |
| 40034027 | 该事件不支持回复消息 | 请确认事件类型是否支持回复 |
| 40034029 | 内联键盘行/列超限 | 请减少键盘按钮数量 |
| 40034100 | 主动消息发送超过频控限制 | 请降低发送频率或等待配额恢复 |
| 40034105 | 主动消息发送失败，无权限 | 请检查机器人权限设置 |
| 40034106 | 消息不支持该指令类型 | 请检查消息指令类型 |
| 40034108 | 指令参数长度超限 | 请缩短指令参数 |
| 40034109 | 指令参数解析失败 | 请检查指令参数格式 |
| 40034122 | 召回消息已达区间上限 | 召回消息已达上限，无法继续召回 |
| 40034123 | 不支持召回消息 | 该消息不支持召回操作 |
| 40034124 | markdown消息参数错误 | 请检查Markdown参数格式 |
| 40034127 | 无markdown模板权限 | 请先申请Markdown模板权限 |
| 40034128 | 被动回复时间或次数超限 | 请在收到事件后尽快回复 |
| 40054004 | 无好友关系 | 请先添加好友后再发送私信 |
| 40054005 | 消息被去重 | 请确保每次请求使用不同的msgseq值 |
| 40054006 | 验证好友关系失败 | 请重试 |
| 40054007 | 消息长度超限 | 请缩短消息内容 |
| 40054013 | 用户拒收消息 | 用户已拒收消息，无法发送 |
| 40054016 | 机器人已下线 | 请检查机器人状态 |
| 40054018 | 消息过长或异常 | 请缩短消息内容 |
| 50055002 | 消息发送异常，请稍后重试 | 请稍后重试 |

<a id="page-45"></a>

### 撤回单聊消息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_messages_message_id.delete.html

撤回机器人发送给当前用户的消息。发送超过 2 分钟的消息不可撤回。 成功返回 HTTP 200，无响应体。

* 发送超出 **2 分钟** 的消息不可撤回

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/users/{user_openid}/messages/{message_id} |
| HTTP Method | DELETE |
| 接口频率限制 | 10 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| user_openid | string | 是 | 用户 OpenID |
| message_id | string | 是 | 消息 ID |

##### 请求示例

**示例1**

```text
DELETE /v2/users/A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4/messages/0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF
```

#### 响应

无

#### 响应示例

**示例1**

```json
{}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 306009 | 用户openid无效 | 请检查user_openid是否正确 |
| 40061001 | 请求参数无效 | 请检查请求参数格式 |
| 40061002 | 请求参数msgid无效 | 请检查msgid格式是否正确 |
| 40064004 | 已超出消息撤回时限 | 消息发送超过2分钟后不可撤回 |

<a id="page-48"></a>

### 流式发送单聊消息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_stream_messages.post.html

流式分批发送单聊消息。每个分片使用相同 stream_msg_id， index 从0递增。支持 markdown 内容格式。

#### 请求

##### 基础信息

| 字段 | 值 |
| --- | --- |
| HTTP URL | /v2/users/{user_openid}/stream_messages |
| HTTP Method | POST |
| 接口频率限制 | 50 QPS |

#### 路径参数

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| user_openid | string | 是 |  |

#### 请求体

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| input_mode | string | 否 | 输入模式。 append（默认）：ContentRaw 拼接到 Pending。 replace：ContentRaw 为当前全量正文，须以上游已下发前缀 SentContent 开头；合并后 Pending 仅存未下发后缀。 |
| input_state | integer | 否 | 输入状态。1=生成中，10=生成结束 11=自动建议生成中,20=消息发送完成 注意:如果需要发送自动建议,则发送完正文后,不能发送状态10. |
| index | integer | 否 | 分片序号，从0递增 |
| content_type | string | 否 | 内容格式类型 text: 文本消息 markdown：MarkDown消息 |
| content_raw | string | 否 | Markdown 格式的文本内容 |
| event_id | string | 否 | 被动回复事件ID（与 msg_id 二选一） |
| msg_id | string | 否 | 被动回复消息ID（与 event_id 二选一） |
| stream_msg_id | string | 否 | 流式消息ID。第一条由服务端生成并返回，后续分片需携带上一分片返回的 id |
| msg_seq | integer | 否 | 消息序号，用于去重 |
| is_wakeup | boolean | 否 | 是否为召回消息。true 时不校验 msg_id/event_id 有效期 |
| suggest_prompt | []SuggestPrompt | 否 | 自动建议结构 一个消息最多3个自动建议，每条建议最多为20个汉字，不能为空。 注意:只有在状态为20的消息中携带此字段. |

**SuggestPrompt**

| 名称 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| text | string | 否 | 建议文本，点击后直接作为用户消息发送 |

##### 请求示例

**首片消息 (input_state=1, index=0)**

```text
POST /v2/users/A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4/stream_messages
{
  "input_mode": "replace",
  "input_state": 1,
  "index": 0,
  "content_type": "markdown",
  "content_raw": "正在生成回答，请稍候",
  "msg_id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "msg_seq": 1
}
```

**续片消息 (input_state=1, index=1)**

```text
POST /v2/users/A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4/stream_messages
{
  "input_mode": "replace",
  "input_state": 1,
  "index": 1,
  "content_type": "markdown",
  "content_raw": "正在生成回答，请稍候。目前已完成大部分内容",
  "msg_id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "stream_msg_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "msg_seq": 1
}
```

**结束片消息 (input_state=10)**

```text
POST /v2/users/A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4/stream_messages
{
  "input_mode": "replace",
  "input_state": 10,
  "index": 2,
  "content_type": "markdown",
  "content_raw": "正在生成回答，请稍候。目前已完成全部内容，以下是最终结果。",
  "msg_id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "stream_msg_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "msg_seq": 1
}
```

**带自动建议的流式消息**

```text
{"input_mode":"append","input_state":1,"index":0,"content_type":"markdown","content_raw":"流式被动回复：正文第1片。","msg_id":"ROBOT1.0_tDO0AVoWi49oDfq3wQuJvbmjxXuoFxsC3mISq3xOQDmS0cm04hBogVPmBFVgHnShFnWthU1aMjxM6Mek2oD.arK7vOIcYRDE9IfsMXwqNnE!","msg_seq":1}

{"input_mode":"append","input_state":1,"index":1,"content_type":"markdown","content_raw":"正文第2片，正文结束。","msg_id":"ROBOT1.0_tDO0AVoWi49oDfq3wQuJvbmjxXuoFxsC3mISq3xOQDmS0cm04hBogVPmBFVgHnShFnWthU1aMjxM6Mek2oD.arK7vOIcYRDE9IfsMXwqNnE!","msg_seq":2,"stream_msg_id":"736a3676-867d-484b-bfc3-f32e2c5e8bca"}

{
  "input_mode":"append",
  "input_state":20,
  "index":2,
  "content_type":"markdown",
  "content_raw":"",
  "msg_id":"ROBOT1.0_tDO0AVoWi49oDfq3wQuJvbmjxXuoFxsC3mISq3xOQDmS0cm04hBogVPmBFVgHnShFnWthU1aMjxM6Mek2oD.arK7vOIcYRDE9IfsMXwqNnE!",
  "msg_seq":3,
  "stream_msg_id":"736a3676-867d-484b-bfc3-f32e2c5e8bca",
  "suggest_prompt":[
    {"text":"继续展开讲讲"},
    {"text":"换成更短的版本"},
    {"text":"这段能用在哪些场景？"}
  ]
}
```

#### 响应

##### 响应体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 消息ID。首条返回 stream_msg_id，用于后续分片 |
| timestamp | string | 消息发送时间，RFC3339 格式 |
| ext_info | MessageExtInfo | 扩展信息。ref_idx: 引用消息索引 扩展信息 |
| remain_msg_len | integer | 流式消息剩余长度（字符数） |

**MessageExtInfo**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| ref_idx | string | 引用消息索引。对应消息时间ext里的msg_idx与ref_msg_idx |

#### 响应示例

**首片响应（返回 stream_msg_id）**

```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "timestamp": "2026-07-21T10:00:00+08:00",
  "ext_info": {
    "ref_idx": "REFIDX_xxxxxxxxxxxxxxx=="
  }
}
```

**续片/结束片响应**

```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "timestamp": "2026-07-21T10:00:01+08:00",
  "ext_info": {
    "ref_idx": "REFIDX_xxxxxxxxxxxxxxx=="
  }
}
```

##### 错误码

| 错误码 | 描述 | 排查建议 |
| --- | --- | --- |
| 40007 | 已下发内容前缀不可修改 | 请保持已下发内容前缀一致 |
| 50001 | 服务内部错误 | 请稍后重试 |
| 50002 | 频率限制 | 请降低调用频率 |

<a id="sec-9"></a>

## 十、事件列表（自动生成事件文档）

<a id="page-52"></a>

### 单聊消息事件

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/c2c_message_create.html

用户给机器人发送单聊消息时触发。 为确保消息可达，相同 msg_id 可能重复推送，开发者需结合 msg_seq 做去重。

为确保消息可达，相同 msg_id 可能重复推送，需结合 message_scene.ext 中的 msg_idx 做去重。message_type 决定消息结构：0=纯文本，3=ARK卡片（ark_data 有值），103=引用消息（msg_elements 有值，message_scene.ext 含 ref_msg_idx）。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | C2C_MESSAGE_CREATE |
| Intent | GROUP_AND_C2C_EVENT (1&lt;&lt;25) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 消息 ID，可用于被动回复和撤回 |
| author | User | 发送者（user_openid 有值） |
| content | string | 消息文本内容 |
| timestamp | string | 消息发送时间，RFC3339 格式 |
| message_type | integer | 消息内容类型: 0=普通文本, 3=结构化卡片, 101=并行消息, 102=聊天记录, 103=引用消息 |
| message_scene | MessageScene | 消息场景上下文（含消息索引、鉴权令牌等） |
| attachments | [] MessageAttachment | 消息附件（图片、文件、语音等） |
| ark_data | ARKData | 结构化卡片消息数据（message_type=3 时有值） |
| msg_elements | [] MsgElement | 消息元素列表（message_type=103 引用消息时包含被引用内容） |

**User**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 用户唯一标识（OpenID 格式） |
| username | string | 用户昵称 |
| avatar | string | 用户头像 URL |
| bot | boolean | 是否为机器人 |
| union_openid | string | 跨应用统一用户 OpenID（可能为空） |
| union_user_account | string | 跨应用统一用户账号（可能为空） |
| user_openid | string | 用户 OpenID（单聊场景使用） |
| member_openid | string | 群成员 OpenID（群聊场景使用） |
| member_role | string | 群内角色。member=普通成员, admin=管理员, owner=群主 |

**MessageScene**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| source | string | 场景来源。default=默认聊天窗口 |
| ext | []string | 扩展数据列表，key=value 格式: msg_idx=消息索引, 用于引用场景 ref_msg_idx=引用的消息索引 auth_token=鉴权令牌 |

**MessageAttachment**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| url | string | 附件下载 URL |
| filename | string | 文件名 |
| width | integer | 图片宽度（像素），非图片附件无此字段 |
| height | integer | 图片高度（像素），非图片附件无此字段 |
| size | integer | 文件大小（字节） |
| content_type | string | 附件内容类型（MIME 类型）: voice=语音消息 image/jpeg=JPEG 图片 image/png=PNG 图片 image/gif=GIF 图片 video/mp4=MP4 视频 file=群文件 |
| voice_wav_url | string | 语音消息 SILK 等转换后的 WAV 文件 URL |
| asr_refer_text | string | 语音消息 ASR 参考结果 |

**ARKData**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| prompt | string | 卡片消息中的用户操作提示文本 |
| ark_type | string | 卡片消息类型标识: tuwen         = 图文 H5（如快手分享链接） feed          = 图文卡片（群相册、频道帖子、分享卡片） miniapp       = 小程序（微信小程序、QQ 小程序、哔哩哔哩等） map           = 位置卡片 contact_card  = 好友名片 video_share   = 视频分享 music_together = 一起听歌 picture        = 图片 |
| ark_name | string | 卡片消息类型的中文名称，如"图文 H5"、"小程序"、"图文卡片" |
| fields | object | 卡片消息字段，常见键名: tag/tags=来源标签, title=标题, desc=描述, jump_url=跳转链接, preview=预览图, source=来源名称, source_logo=来源图标, tag_icon=标签图标, nickname=昵称, avatar=头像, address=地址 |

**MsgElement**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| msg_idx | string | 消息元素在列表中的引用消息索引 |
| author | User | 该元素对应的消息发送者 |
| message_type | integer | 消息内容类型: 0=普通文本, 3=结构化卡片, 101=并行消息, 102=聊天记录, 103=引用消息 |
| content | string | 消息正文内容 |
| attachments | [] MessageAttachment | 该元素携带的附件 |
| ark_data | ARKData | 结构化卡片消息数据（message_type=3 时有值） |
| msg_elements | [] MsgElement | 嵌套消息元素列表（递归结构） |

##### 事件示例

**示例1**

```text
{
  "id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "author": {
    "id": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
    "user_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
    "union_openid": "",
    "username": "",
    "bot": false
  },
  "content": "你好，今天有什么推荐的活动吗？",
  "message_type": 0,
  "message_scene": {
    "source": "default",
    "ext": [
      "msg_idx=REFIDX_xxxxxxxxxxxxxxx=="
    ]
  },
  "timestamp": "2026-07-21T10:00:00+08:00"
}
```

**示例2**

```text
{
  "id": "ROBOT1.0_yyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyy",
  "author": {
    "id": "B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5",
    "user_openid": "B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5",
    "union_openid": "B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5",
    "username": "",
    "bot": false
  },
  "content": "[卡片消息] 小程序\n摘要: [每日打卡]快来完成今日学习打卡",
  "message_type": 3,
  "ark_data": {
    "ark_type": "miniapp",
    "ark_name": "小程序",
    "prompt": "[每日打卡]快来完成今日学习打卡",
    "fields": {
      "title": "快来完成今日学习打卡",
      "source": "学习助手",
      "tag": "微信小程序",
      "preview": "https://pubminishare-30161.picsz.qpic.cn/preview_a1b2c3d4",
      "source_logo": "https://miniapp.gtimg.cn/generated-icon/app_a1b2c3d4.png",
      "tag_icon": "https://miniapp.gtimg.cn/public/miniwx.png"
    }
  },
  "message_scene": {
    "source": "default",
    "ext": [
      "msg_idx=REFIDX_yyyyyyyyyyyyyyy=="
    ]
  },
  "timestamp": "2026-07-21T10:01:00+08:00"
}
```

**示例3**

```text
{
  "id": "ROBOT1.0_zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz",
  "author": {
    "id": "C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6",
    "user_openid": "C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6",
    "union_openid": "",
    "username": "",
    "bot": false
  },
  "content": "这个建议很有帮助，谢谢你！",
  "message_type": 103,
  "msg_elements": [
    {
      "msg_idx": "REFIDX_aaaaaaaaaaaaaaa==",
      "message_type": 103,
      "content": "每天坚持阅读半小时，一个月后你会发现自己的变化"
    }
  ],
  "message_scene": {
    "source": "default",
    "ext": [
      "ref_msg_idx=REFIDX_aaaaaaaaaaaaaaa==",
      "msg_idx=REFIDX_zzzzzzzzzzzzzzz=="
    ]
  },
  "timestamp": "2026-07-21T10:02:00+08:00"
}
```

<a id="page-49"></a>

### 单聊消息接收开启

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/c2c_msg_receive.html

用户在机器人资料卡手动开启"主动消息"推送开关时触发。

用户在机器人资料卡手动开启主动消息推送开关时触发。开启后机器人可向该用户发送主动消息。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | C2C_MSG_RECEIVE |
| Intent | GROUP_AND_C2C_EVENT (1&lt;&lt;25) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| timestamp | integer | 操作时间戳（Unix 秒） |
| openid | string | 用户 OpenID |

##### 事件示例

**C2C消息接收开启**

```text
{
  "openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "timestamp": 1784570617
}
```

<a id="page-50"></a>

### 单聊消息接收关闭

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/c2c_msg_reject.html

用户在机器人资料卡手动关闭"主动消息"推送时触发。

用户在机器人资料卡手动关闭主动消息推送时触发。关闭后机器人无法向该用户发送主动消息。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | C2C_MSG_REJECT |
| Intent | GROUP_AND_C2C_EVENT (1&lt;&lt;25) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| timestamp | integer | 操作时间戳（Unix 秒） |
| openid | string | 用户 OpenID |

##### 事件示例

**C2C消息接收关闭**

```text
{
  "openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "timestamp": 1784570599
}
```

<a id="page-51"></a>

### 子频道创建

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/channel_create.html

子频道被创建时触发。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | CHANNEL_CREATE |
| Intent | GUILDS (1&lt;&lt;0) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 子频道 ID |
| guild_id | string | 所属频道 ID |
| name | string | 子频道名称 |
| type | integer | 子频道类型。0=文字, 2=语音, 4=分组, 10005=直播, 10006=应用, 10007=论坛 |
| sub_type | integer | 子频道子类型 |
| owner_id | string | 创建者 ID |
| op_user_id | string | 操作人 ID |

##### 事件示例

**示例1**

```text
{
  "id": "123456",
  "guild_id": "123456789012345678",
  "name": "新子频道",
  "type": 0,
  "sub_type": 0,
  "position": 1,
  "owner_id": "123456789012345678"
}
```

<a id="page-55"></a>

### 子频道删除

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/channel_delete.html

子频道被删除时触发。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | CHANNEL_DELETE |
| Intent | GUILDS (1&lt;&lt;0) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 子频道 ID |
| guild_id | string | 所属频道 ID |
| name | string | 子频道名称 |
| type | integer | 子频道类型。0=文字, 2=语音, 4=分组, 10005=直播, 10006=应用, 10007=论坛 |
| sub_type | integer | 子频道子类型 |
| owner_id | string | 创建者 ID |
| op_user_id | string | 操作人 ID |

##### 事件示例

**示例1**

```text
{
  "id": "123456",
  "guild_id": "123456789012345678",
  "name": "被删除的子频道",
  "type": 0,
  "sub_type": 0,
  "position": 1,
  "owner_id": "123456789012345678"
}
```

<a id="page-53"></a>

### 子频道更新

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/channel_update.html

子频道信息变更时触发。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | CHANNEL_UPDATE |
| Intent | GUILDS (1&lt;&lt;0) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 子频道 ID |
| guild_id | string | 所属频道 ID |
| name | string | 子频道名称 |
| type | integer | 子频道类型。0=文字, 2=语音, 4=分组, 10005=直播, 10006=应用, 10007=论坛 |
| sub_type | integer | 子频道子类型 |
| owner_id | string | 创建者 ID |
| op_user_id | string | 操作人 ID |

##### 事件示例

**示例1**

```text
{
  "id": "123456",
  "guild_id": "123456789012345678",
  "name": "更新后的子频道",
  "type": 0,
  "sub_type": 0,
  "position": 1,
  "owner_id": "123456789012345678"
}
```

<a id="page-54"></a>

### 用户添加好友

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/friend_add.html

通过传 scene_param 中的 callback_data 可区分不同来源的添加好友场景。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | FRIEND_ADD |
| Intent | GROUP_AND_C2C_EVENT (1&lt;&lt;25) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| timestamp | integer | 添加时间戳（Unix 秒） |
| openid | string | 用户 OpenID |
| scene | integer | 加好友场景值。1000=缺省默认, 1001=网络搜索（全部tab）, 1002=网络搜索（机器人tab）, 1003=群场景, 1004=空间场景, 2001=站内分享资料页, 2002=站外分享资料页, 2003=开发者生成的分享链接（站内）, 2004=开发者生成的分享链接（站外） |
| scene_param | string | 开发者自定义的回调数据（callback_data），用于区分不同来源 |
| author | FriendAuthor | 用户信息 |
| short_code | string | 机器人分享链接的短链code |

**FriendAuthor**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| union_openid | string | 用户统一 OpenID（跨应用标识） |

##### 事件示例

**用户添加好友（网络搜索场景）**

```text
{
  "openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "timestamp": 1784570523,
  "scene": 1001,
  "scene_param": "",
  "author": {
    "union_openid": "DB85A74E07BA08B5B44CD9ED332FCBD2"
  }
}
```

**用户添加好友（开发者分享链接）**

```text
{
  "openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "timestamp": 1784570600,
  "scene": 2003,
  "scene_param": "callback_abc123",
  "author": {
    "union_openid": "DB85A74E07BA08B5B44CD9ED332FCBD2"
  }
}
```

<a id="page-56"></a>

### 用户删除好友

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/friend_del.html

用户删除机器人好友时触发。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | FRIEND_DEL |
| Intent | GROUP_AND_C2C_EVENT (1&lt;&lt;25) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| timestamp | integer | 删除时间戳（Unix 秒） |
| openid | string | 用户 OpenID |
| author | FriendAuthor | 用户信息 |

**FriendAuthor**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| union_openid | string | 用户统一 OpenID（跨应用标识） |

##### 事件示例

**用户删除好友**

```text
{
  "openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "timestamp": 1784570524
}
```

<a id="page-57"></a>

### 机器人加入群聊

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_add_robot.html

机器人被添加到群聊时触发。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GROUP_ADD_ROBOT |
| Intent | GROUP_AND_C2C_EVENT (1&lt;&lt;25) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| timestamp | integer | 加入时间戳（Unix 秒） |
| group_openid | string | 群 OpenID |
| op_member_openid | string | 操作添加机器人进群的群成员 OpenID |
| union_group_openid | string | 跨应用关联群openid，当绑定了3方应用时有效 |

##### 事件示例

**机器人加入群聊**

```text
{
  "group_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "op_member_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "timestamp": 1784570534
}
```

<a id="page-60"></a>

### 群@机器人消息

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_at_message_create.html

用户在群里@机器人发送消息时触发。这是机器人最常接收的事件。 content 字段已自动去除@机器人的前缀。 为确保消息可达，相同 msg_id 可能重复推送，开发者需结合 msg_seq 做去重。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GROUP_AT_MESSAGE_CREATE |
| Intent | GROUP_AND_C2C_EVENT (1&lt;&lt;25) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 消息 ID，可用于被动回复和撤回 |
| author | User | 发送者（member_openid 有值） |
| content | string | 消息文本内容（已去除@机器人的前缀） |
| group_openid | string | 群 OpenID |
| timestamp | string | 消息发送时间，RFC3339 格式 |
| message_type | integer | 消息内容类型（同 C2C_MESSAGE_CREATE） |
| message_scene | MessageScene | 消息场景上下文 |
| attachments | [] MessageAttachment | 消息附件 |
| mentions | [] User | 消息中@的用户列表（不含@机器人自身） |
| ark_data | ARKData | 结构化卡片消息数据 |
| msg_elements | [] MsgElement | 消息元素列表 |
| union_group_openid | string | 跨应用关联群openid，当绑定了3方应用时有效 |

**User**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 用户唯一标识（OpenID 格式） |
| username | string | 用户昵称 |
| avatar | string | 用户头像 URL |
| bot | boolean | 是否为机器人 |
| union_openid | string | 跨应用统一用户 OpenID（可能为空） |
| union_user_account | string | 跨应用统一用户账号（可能为空） |
| user_openid | string | 用户 OpenID（单聊场景使用） |
| member_openid | string | 群成员 OpenID（群聊场景使用） |
| member_role | string | 群内角色。member=普通成员, admin=管理员, owner=群主 |
| member_nickname | string | 群场景：用户在群内的昵称 |

**MessageScene**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| source | string | 场景来源。default=默认聊天窗口 |
| ext | []string | 扩展数据列表，key=value 格式: msg_idx=消息索引, 用于引用场景 ref_msg_idx=引用的消息索引 auth_token=鉴权令牌 |

**MessageAttachment**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| url | string | 附件下载 URL |
| filename | string | 文件名 |
| width | integer | 图片宽度（像素），非图片附件无此字段 |
| height | integer | 图片高度（像素），非图片附件无此字段 |
| size | integer | 文件大小（字节） |
| content_type | string | 附件内容类型（MIME 类型）: voice=语音消息 image/jpeg=JPEG 图片 image/png=PNG 图片 image/gif=GIF 图片 video/mp4=MP4 视频 file=群文件 |
| voice_wav_url | string | 语音消息 SILK 等转换后的 WAV 文件 URL |
| asr_refer_text | string | 语音消息 ASR 参考结果 |

**ARKData**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| prompt | string | 卡片消息中的用户操作提示文本 |
| ark_type | string | 卡片消息类型标识: tuwen         = 图文 H5（如快手分享链接） feed          = 图文卡片（群相册、频道帖子、分享卡片） miniapp       = 小程序（微信小程序、QQ 小程序、哔哩哔哩等） map           = 位置卡片 contact_card  = 好友名片 video_share   = 视频分享 music_together = 一起听歌 picture        = 图片 |
| ark_name | string | 卡片消息类型的中文名称，如"图文 H5"、"小程序"、"图文卡片" |
| fields | object | 卡片消息字段，常见键名: tag/tags=来源标签, title=标题, desc=描述, jump_url=跳转链接, preview=预览图, source=来源名称, source_logo=来源图标, tag_icon=标签图标, nickname=昵称, avatar=头像, address=地址 |

**MsgElement**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| msg_idx | string | 消息元素在列表中的引用消息索引 |
| author | User | 该元素对应的消息发送者 |
| message_type | integer | 消息内容类型: 0=普通文本, 3=结构化卡片, 101=并行消息, 102=聊天记录, 103=引用消息 |
| content | string | 消息正文内容 |
| attachments | [] MessageAttachment | 该元素携带的附件 |
| ark_data | ARKData | 结构化卡片消息数据（message_type=3 时有值） |
| msg_elements | [] MsgElement | 嵌套消息元素列表（递归结构） |

##### 事件示例

**示例1**

```text
{
  "id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "author": {
    "id": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
    "member_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
    "member_role": "member",
    "username": "小明",
    "bot": false
  },
  "content": " /今日天气 ",
  "group_openid": "B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5",
  "message_type": 0,
  "timestamp": "2026-07-21T10:00:00+08:00",
  "message_scene": {
    "source": "default",
    "ext": [
      "msg_idx=REFIDX_xxxxxxxxxxxxxxx==",
      "auth_token=xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
    ]
  }
}
```

**示例2**

```text
{
  "id": "ROBOT1.0_yyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyy",
  "author": {
    "id": "C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6",
    "member_openid": "C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6",
    "member_role": "member",
    "username": "小红",
    "bot": false
  },
  "content": " 看看这张风景照 ",
  "group_openid": "B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5",
  "message_type": 0,
  "timestamp": "2026-07-21T10:05:00+08:00",
  "attachments": [
    {
      "content_type": "image/jpeg",
      "filename": "photo.jpg",
      "url": "https://multimedia.nt.qq.com.cn/download?appid=xxx&fileid=xxx&rkey=xxx&spec=0",
      "width": 1920,
      "height": 1080,
      "size": 256000
    }
  ],
  "message_scene": {
    "source": "default",
    "ext": [
      "msg_idx=REFIDX_yyyyyyyyyyyyyyy==",
      "auth_token=yyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyy"
    ]
  }
}
```

**示例3**

```text
{
  "id": "ROBOT1.0_zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz",
  "author": {
    "id": "D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6A1",
    "member_openid": "D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6A1",
    "member_role": "owner",
    "username": "小华",
    "bot": false
  },
  "content": " ",
  "group_openid": "B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5",
  "message_type": 103,
  "timestamp": "2026-07-21T10:10:00+08:00",
  "msg_elements": [
    {
      "content": "=== 消息 1 ===\n[消息内容] 今天的学习计划已完成\n\n=== 消息 2 ===\n[消息内容] 很棒！继续保持，明天继续加油\n\n=== 消息 3 ===\n[消息内容] 好的，一起进步！"
    }
  ],
  "message_scene": {
    "source": "default",
    "ext": [
      "msg_idx=REFIDX_zzzzzzzzzzzzzzz==",
      "auth_token=zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz",
      "ref_msg_idx=TMP_xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
    ]
  }
}
```

<a id="page-58"></a>

### 机器人退出群聊

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_del_robot.html

机器人被移出群聊时触发。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GROUP_DEL_ROBOT |
| Intent | GROUP_AND_C2C_EVENT (1&lt;&lt;25) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| timestamp | integer | 移除时间戳（Unix 秒） |
| group_openid | string | 群 OpenID |
| op_member_openid | string | 操作移除机器人退群的群成员 OpenID |
| union_group_openid | string | 跨应用关联群openid，当绑定了3方应用时有效 |

##### 事件示例

**机器人退出群聊**

```text
{
  "group_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "op_member_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "timestamp": 1784570535
}
```

<a id="page-62"></a>

### 用户申请加群事件

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_join_request.html

用户申请加群请求触发此事件

1.只有当机器人是群管理员时才可以收到此事件。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GROUP_JOIN_REQUEST |
| Intent | GROUP_MEMBER_EVENT (1&lt;&lt;24) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| group_openid | string | 群OpenID |
| join_request_id | string | 申请ID,需要在申请接口回传 |
| risk_tips | string | 安全提示语；可疑消息直接返回 warning_tips；普通消息命中 sec_risk_rules 时返回 top_tips |
| union_openid | string | 用户在应用/开放平台下的统一标识（如有） |
| member_openid | string | 申请人 openid |
| username | string | 申请人昵称 |
| apply_at | string | 申请时间戳（RFC3339 格式） |
| apply_source | string | 申请来源：self_apply 主动申请，invited 被邀请 |
| invited_by | string | 邀请人 openid（apply_source=invited 时有效） |
| bot | boolean | 是否为机器人账号 |
| verify_info | VerifyInfo | 用户入群验证方式 |
| auto_approved | AutoAppproved | 自动审批通过的扩展信息, 只有在下行事件中会携带。 |

**VerifyInfo**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| method | string | 入群验证方式：verify_message / admin_review_qa |
| verify_message | string | 验证消息内容；仅 auth_type=verify_message 时可能携带 |
| review_qa_list | [] ReviewQA | 问答列表；仅 auth_type=admin_review_qa 时可能携带 |

**ReviewQA**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| question | string | 管理员设置的问题 |
| answer | string | 申请人填写的答案 |

**AutoAppproved**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| strategy_id | string | 自动审批通过的策略ID |

##### 事件示例

**用户申请入群申请**

```text
{
  "group_openid": "30584554AA2BF4E72BD3B8F27A70339D",
  "join_request_id": "AVKiFWpdy0-q0rfCkpQFbWB9GvX7QPIe9hlsbVeO6TiurrZw1DHP0sXGnbUR4Xm79tKNpfl4zZynxeibVwwUD6h96RqiFB-4V6p5FKGXfqInOuQQSf5WwXr8lyIsn6yeaMwEI1KSuTTMBMNe6WN8bDtKg2REXTcF",
  "member_openid": "FE003FAF76C4817251FDC128A16753BB",
  "username": "痞孓小光光╮hw灰",
  "apply_at": "2026-08-05T16:21:40+08:00",
  "apply_source": "self_apply",
  "verify_info": {
    "method": "verify_message",
    "verify_message": "就快乐了"
  }
}
```

**其他用户邀请用户入群**

```text
{
  "group_openid": "30584554AA2BF4E72BD3B8F27A70339D",
  "join_request_id": "AZj4L11PQ3oFrs2xf0wyfPmJ-3ONzbTr9MZRnXCSfoGce4KkWIgaTDwtkLXJVBaPx61VW9dzQz041oPt8o-JbBSyIerWVziQp1LaxYQCoyEx8rhffLwfBp5OW1-WL5C5HNji3M9lwDfZO4h_zNT4r0lywGojY4CX",
  "member_openid": "DE538D0B23260BFEC30EA4A17C3A71B1",
  "username": "吓唬",
  "apply_at": "2026-08-05T16:36:32+08:00",
  "apply_source": "invited",
  "invited_by": "FE003FAF76C4817251FDC128A16753BB"
}
```

**用户入群申请自动申请通过**

```text
{
  "group_openid": "30584554AA2BF4E72BD3B8F27A70339D",
  "join_request_id": "AZ22mGUrkPeeNy6Fzz_raGskCnpnbdy7pIq6pME7XUgS72LOXTH4TxgzGlv3FmAGmNQAelRYYhBZYKgJUEoSgu21rSJVSdKOznbSu6FdXqXvZ10SkpI5fyE_876Va8KSbuLFbWdKa8Rh9nc_hzvZYKZT0_X1W0o4",
  "member_openid": "FE003FAF76C4817251FDC128A16753BB",
  "username": "痞孓小光光╮hw灰",
  "apply_at": "2026-08-05T17:32:52+08:00",
  "apply_source": "self_apply",
  "verify_info": {
    "method": "verify_message",
    "verify_message": "健健康康"
  },
  "auto_approved": {
    "strategy_id": "st_7c0b77d442"
  }
}
```

<a id="page-59"></a>

### 群成员加入

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_member_add.html

有新成员加入群聊时触发。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GROUP_MEMBER_ADD |
| Intent | GROUP_MEMBER_EVENT (1&lt;&lt;24) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| timestamp | integer | 事件时间戳（Unix 秒） |
| group_openid | string | 群 OpenID |
| member_openid | string | 新加入成员的 OpenID |
| union_group_openid | string | 跨应用关联群openid，当绑定了3方应用时有效 |

##### 事件示例

**示例1**

```text
{
  "timestamp": 1784276757,
  "group_openid": "B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5",
  "member_openid": "C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6"
}
```

<a id="page-61"></a>

### 群成员退出

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_member_remove.html

群成员退出或被移出群聊时触发。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GROUP_MEMBER_REMOVE |
| Intent | GROUP_MEMBER_EVENT (1&lt;&lt;24) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| timestamp | integer | 事件时间戳（Unix 秒） |
| group_openid | string | 群 OpenID |
| member_openid | string | 退出成员的 OpenID |
| user_openid | string | 退出成员的用户 OpenID（可能为空） |
| union_group_openid | string | 跨应用关联群openid，当绑定了3方应用时有效 |

##### 事件示例

**示例1**

```text
{
  "timestamp": 1784276759,
  "group_openid": "B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5",
  "member_openid": "C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6",
  "user_openid": "C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6"
}
```

<a id="page-63"></a>

### 群消息（全量模式）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_message_create.html

当机器人开启了"接收所有消息"功能后，群里的每一条消息（不限于@机器人）都会推送此事件。 各字段含义与 GROUP_AT_MESSAGE_CREATE 完全一致。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GROUP_MESSAGE_CREATE |
| Intent | GROUP_AND_C2C_EVENT (1&lt;&lt;25) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 消息 ID，可用于被动回复和撤回 |
| author | User | 发送者 |
| content | string | 消息文本内容。 消息中 @ 某成员时，会替换为 &lt;@ + 该成员的 member_openid + &gt; （如 &lt;@7A3B9C1D5E2F4A6B8C0D1E3F5A7B9C2D&gt;）； 消息中 @全体成员时，会替换为 &lt;@all&gt;。 被 @ 的成员列表见 mentions 字段 |
| group_openid | string | 群 OpenID |
| timestamp | string | 消息发送时间，RFC3339 格式 |
| message_type | integer | 消息内容类型 |
| message_scene | MessageScene | 消息场景上下文 |
| attachments | [] MessageAttachment | 消息附件 |
| mentions | [] User | 消息中@的用户列表 |
| ark_data | ARKData | 结构化卡片消息数据 |
| msg_elements | [] MsgElement | 消息元素列表 |
| union_group_openid | string | 跨应用关联群openid，当绑定了3方应用时有效 |

**User**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 用户唯一标识（OpenID 格式） |
| username | string | 用户昵称 |
| avatar | string | 用户头像 URL |
| bot | boolean | 是否为机器人 |
| union_openid | string | 跨应用统一用户 OpenID（可能为空） |
| union_user_account | string | 跨应用统一用户账号（可能为空） |
| user_openid | string | 用户 OpenID（单聊场景使用） |
| member_openid | string | 群成员 OpenID（群聊场景使用） |
| member_role | string | 群内角色。member=普通成员, admin=管理员, owner=群主 |
| member_nickname | string | 群场景：用户在群内的昵称 |

**MessageScene**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| source | string | 场景来源。default=默认聊天窗口 |
| ext | []string | 扩展数据列表，key=value 格式: msg_idx=消息索引, 用于引用场景 ref_msg_idx=引用的消息索引 auth_token=鉴权令牌 |

**MessageAttachment**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| url | string | 附件下载 URL |
| filename | string | 文件名 |
| width | integer | 图片宽度（像素），非图片附件无此字段 |
| height | integer | 图片高度（像素），非图片附件无此字段 |
| size | integer | 文件大小（字节） |
| content_type | string | 附件内容类型（MIME 类型）: voice=语音消息 image/jpeg=JPEG 图片 image/png=PNG 图片 image/gif=GIF 图片 video/mp4=MP4 视频 file=群文件 |
| voice_wav_url | string | 语音消息 SILK 等转换后的 WAV 文件 URL |
| asr_refer_text | string | 语音消息 ASR 参考结果 |

**ARKData**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| prompt | string | 卡片消息中的用户操作提示文本 |
| ark_type | string | 卡片消息类型标识: tuwen         = 图文 H5（如快手分享链接） feed          = 图文卡片（群相册、频道帖子、分享卡片） miniapp       = 小程序（微信小程序、QQ 小程序、哔哩哔哩等） map           = 位置卡片 contact_card  = 好友名片 video_share   = 视频分享 music_together = 一起听歌 picture        = 图片 |
| ark_name | string | 卡片消息类型的中文名称，如"图文 H5"、"小程序"、"图文卡片" |
| fields | object | 卡片消息字段，常见键名: tag/tags=来源标签, title=标题, desc=描述, jump_url=跳转链接, preview=预览图, source=来源名称, source_logo=来源图标, tag_icon=标签图标, nickname=昵称, avatar=头像, address=地址 |

**MsgElement**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| msg_idx | string | 消息元素在列表中的引用消息索引 |
| author | User | 该元素对应的消息发送者 |
| message_type | integer | 消息内容类型: 0=普通文本, 3=结构化卡片, 101=并行消息, 102=聊天记录, 103=引用消息 |
| content | string | 消息正文内容 |
| attachments | [] MessageAttachment | 该元素携带的附件 |
| ark_data | ARKData | 结构化卡片消息数据（message_type=3 时有值） |
| msg_elements | [] MsgElement | 嵌套消息元素列表（递归结构） |

##### 事件示例

**示例1**

```text
{
  "id": "ROBOT1.0_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "author": {
    "id": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
    "member_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
    "member_role": "member",
    "username": "小明",
    "bot": false
  },
  "content": "大家早上好呀",
  "group_openid": "B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5",
  "message_type": 0,
  "timestamp": "2026-07-21T08:00:00+08:00",
  "message_scene": {
    "source": "default",
    "ext": [
      "msg_idx=REFIDX_xxxxxxxxxxxxxxx==",
      "auth_token=xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
    ]
  }
}
```

**示例2**

```text
{
  "id": "ROBOT1.0_yyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyy",
  "author": {
    "id": "C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6",
    "member_openid": "C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6",
    "member_role": "owner",
    "username": "小红",
    "bot": false
  },
  "content": "分享一张今天的风景照",
  "group_openid": "B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5",
  "message_type": 0,
  "timestamp": "2026-07-21T09:30:00+08:00",
  "attachments": [
    {
      "content_type": "image/jpeg",
      "filename": "photo.jpg",
      "url": "https://multimedia.nt.qq.com.cn/download?appid=xxx&fileid=xxx&rkey=xxx&spec=0",
      "width": 1920,
      "height": 1080,
      "size": 256000
    }
  ],
  "message_scene": {
    "source": "default",
    "ext": [
      "msg_idx=REFIDX_yyyyyyyyyyyyyyy==",
      "auth_token=yyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyy"
    ]
  }
}
```

**示例3**

```text
{
  "id": "ROBOT1.0_zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz",
  "author": {
    "id": "D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6A1",
    "member_openid": "D4E5F6A1B2C3D4E5F6A1B2C3D4E5F6A1",
    "member_role": "admin",
    "username": "小华",
    "bot": false
  },
  "content": " ",
  "group_openid": "B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5",
  "message_type": 103,
  "timestamp": "2026-07-21T10:10:00+08:00",
  "msg_elements": [
    {
      "content": "=== 消息 1 ===\n[消息内容] 今天的学习计划已完成\n\n=== 消息 2 ===\n[消息内容] 很棒！继续保持，明天继续加油\n\n=== 消息 3 ===\n[消息内容] 好的，一起进步！"
    }
  ],
  "message_scene": {
    "source": "default",
    "ext": [
      "msg_idx=REFIDX_zzzzzzzzzzzzzzz==",
      "auth_token=zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz",
      "ref_msg_idx=TMP_xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
    ]
  }
}
```

<a id="page-66"></a>

### 群聊消息接收开启【已下线】

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_msg_receive.html

群管理员在机器人资料页操作开启通知时触发。

该事件已下线，已合并至 [机器人接收消息范围变更](#page-197)（`GROUP_BOT_RECV_SCOPE_CHANGE`）事件。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GROUP_MSG_RECEIVE |
| Intent | GROUP_AND_C2C_EVENT (1&lt;&lt;25) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| timestamp | integer | 操作时间戳（Unix 秒） |
| group_openid | string | 群 OpenID |
| op_member_openid | string | 操作群成员 OpenID |

##### 事件示例

**群消息接收开启**

```text
{
  "timestamp": 1784276800,
  "group_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "op_member_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4"
}
```

<a id="page-64"></a>

### 群聊消息接收关闭【已下线】

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_msg_reject.html

群管理员在机器人资料页操作关闭通知时触发。

该事件已下线，已合并至 [机器人接收消息范围变更](#page-197)（`GROUP_BOT_RECV_SCOPE_CHANGE`）事件。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GROUP_MSG_REJECT |
| Intent | GROUP_AND_C2C_EVENT (1&lt;&lt;25) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| timestamp | integer | 操作时间戳（Unix 秒） |
| group_openid | string | 群 OpenID |
| op_member_openid | string | 操作群成员 OpenID |

##### 事件示例

**群消息接收关闭**

```text
{
  "timestamp": 1784276810,
  "group_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "op_member_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4"
}
```

<a id="page-65"></a>

### 频道创建

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/guild_create.html

机器人被加入到某个频道时触发。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GUILD_CREATE |
| Intent | GUILDS (1&lt;&lt;0) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 频道 ID |
| name | string | 频道名称 |
| icon | string | 频道头像 URL |
| owner_id | string | 频道创建者 ID |
| member_count | integer | 频道成员数 |
| max_members | integer | 频道成员上限 |
| description | string | 频道简介 |
| joined_at | string | 加入时间，ISO8601 格式 |
| op_user_id | string | 操作人 ID |

##### 事件示例

**示例1**

```text
{
  "id": "123456789012345678",
  "name": "技术交流频道",
  "icon": "https://thirdqq.qlogo.cn/0",
  "owner_id": "123456789012345678",
  "member_count": 100,
  "max_members": 1000,
  "description": "专注于技术分享与交流的频道",
  "joined_at": "2026-01-01T00:00:00+08:00",
  "op_user_id": "123456789012345678"
}
```

<a id="page-67"></a>

### 频道解散

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/guild_delete.html

频道被解散或机器人被移除时触发。事件内容为变更前的数据。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GUILD_DELETE |
| Intent | GUILDS (1&lt;&lt;0) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 频道 ID |
| name | string | 频道名称 |
| icon | string | 频道头像 URL |
| owner_id | string | 频道创建者 ID |
| member_count | integer | 频道成员数 |
| max_members | integer | 频道成员上限 |
| description | string | 频道简介 |
| joined_at | string | 加入时间，ISO8601 格式 |
| op_user_id | string | 操作人 ID |

##### 事件示例

**示例1**

```text
{
  "id": "123456789012345678",
  "name": "测试频道",
  "owner_id": "123456789012345678",
  "icon": "https://thirdqq.qlogo.cn/0",
  "member_count": 10,
  "max_members": 1000,
  "description": "频道描述"
}
```

<a id="page-68"></a>

### 频道更新

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/guild_update.html

频道信息变更时触发。事件内容为变更后的数据。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GUILD_UPDATE |
| Intent | GUILDS (1&lt;&lt;0) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 频道 ID |
| name | string | 频道名称 |
| icon | string | 频道头像 URL |
| owner_id | string | 频道创建者 ID |
| member_count | integer | 频道成员数 |
| max_members | integer | 频道成员上限 |
| description | string | 频道简介 |
| joined_at | string | 加入时间，ISO8601 格式 |
| op_user_id | string | 操作人 ID |

##### 事件示例

**示例1**

```text
{
  "id": "123456789012345678",
  "name": "更新后的频道",
  "owner_id": "123456789012345678",
  "icon": "https://thirdqq.qlogo.cn/0",
  "member_count": 12,
  "max_members": 1000,
  "description": "更新后的描述"
}
```

<a id="page-69"></a>

### 互动事件

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/interaction_create.html

用户与机器人的互动操作触发此事件，包括消息按钮点击、快捷菜单回调、消息反馈、清空会话、进出故事集、切换模型、用户/群授权等。 收到事件后需调用 PUT /interactions/{interaction_id} 接口回应，否则客户端会一直 loading 直到超时。

仅 type=11（消息按钮）和 type=12（快捷菜单）需要调用 PUT /interactions/{interaction_id} 回应；其他类型（消息反馈、清空会话、进出故事集、切换模型、授权等）无需回应。同一 interaction_id 只能回应一次，超时后失效。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | INTERACTION_CREATE |
| Intent | INTERACTION (1&lt;&lt;26) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 事件 ID，用于被动消息发送和互动回调 |
| type | integer | 互动类型 11 - 消息按钮回调（INLINE_KEYBOARD）：用户点击消息中的内联键盘按钮 12 - 单聊快捷菜单回调（CALLBACK_COMMAND）：用户点击单聊场景下的自定义菜单 13 - 消息反馈（MESSAGE_FEEDBACK）：用户对智能体消息进行点赞/点踩反馈 14 - 清空会话（CLEAR_SESSION）：用户清空智能体会话历史 15 - 进出故事集（IN_OUT_STORY）：用户进入或退出故事集 16 - 切换模型（SWITCH_MODEL）：用户切换智能体模型 18 - 用户授权（USER_AUTHORIZE）：用户授权事件 19 - 群授权（GROUP_AUTHORIZE）：群授权事件 20 - 群授权状态变更（GROUP_AUTHORIZE_STATUS） |
| scene | string | 事件发生场景。c2c=单聊, group=群聊, guild=频道 |
| chat_type | integer | 聊天场景。0=频道, 1=群聊, 2=单聊 |
| timestamp | string | 触发时间，RFC3339 格式 |
| guild_id | string | 频道 OpenID（仅频道场景有值） |
| channel_id | string | 子频道 OpenID（仅频道场景有值） |
| user_openid | string | 用户 OpenID（仅单聊场景有值） |
| group_openid | string | 群 OpenID（仅群聊场景有值） |
| group_member_openid | string | 群成员 OpenID（仅群聊场景有值） |
| data | InteractionData | 互动数据 |
| version | integer | 版本号，默认 1 |
| application_id | string | 机器人 AppID |

**InteractionData**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| type | integer | 互动数据类型，与外层 type 含义一致。11=消息按钮点击, 12=快捷菜单点击, 13=消息反馈点击, 14=清空会话点击, 15=故事集点击, 16=切换模型点击 |
| resolved | InteractionResolved | 解析后的互动数据 |

**InteractionResolved**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| button_data | string | 按钮的 data 字段值（发送消息按钮时设置）；消息反馈场景下为回调数据 |
| button_id | string | 按钮的 id 字段值（发送消息按钮时设置） |
| user_id | string | 操作用户 ID（仅频道场景有值） |
| feature_id | string | 功能 ID（仅快捷菜单有值，管理端设置） |
| message_id | string | 操作的消息 ID（频道场景为消息 OpenID；消息反馈场景为机器人消息 ID） |
| feedback_opt | string | 反馈选项（仅 type=13 消息反馈）。LIKE=点赞, UNLIKE=点踩 |
| checked | integer | 反馈选项是否选中（仅 type=13 消息反馈） |
| action | string | 操作类型（type=15 故事集：ENTER_STORY=进入, QUIT_STORY=退出；type=16 切换模型：对应操作动作） |
| message_scene | InteractionMessageScene | 消息场景信息（仅 type=13 消息反馈） |
| authorize_data | AuthorizeData | 授权数据（仅 type=18/19 用户/群授权事件） |

**InteractionMessageScene**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| ext | []string | 扩展信息键值对列表，如 "disable_net_search=1" 表示关闭联网搜索 |

**AuthorizeData**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| opt_scene | string | 授权操作场景。setting=资料页设置, dialog=弹窗授权 |
| scope | string | 授权范围。c2c_push=C2C 主动消息推送, group_push=群主动消息推送 |

##### 事件示例

**示例1**

```text
{
  "application_id": "1904842048",
  "chat_type": 2,
  "data": {
    "resolved": {
      "button_data": "confirm:once",
      "button_id": "allow-once"
    },
    "type": 11
  },
  "id": "1b13d569-4610-4ab9-bc51-feecc5def6d4",
  "scene": "c2c",
  "timestamp": "2026-07-20T21:53:54+08:00",
  "type": 11,
  "user_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "version": 1
}
```

**示例2**

```text
{
  "application_id": "101984245",
  "chat_type": 1,
  "data": {
    "resolved": {
      "button_data": "eyJjb21tYW5kIjogInNhbXBsZSJ9"
    },
    "type": 11
  },
  "group_member_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "group_openid": "B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4E5",
  "id": "06915133-7aef-46ed-94f7-c50939e285ae",
  "scene": "group",
  "timestamp": "2026-07-20T21:53:54+08:00",
  "type": 11,
  "version": 1
}
```

**示例3**

```text
{
  "application_id": "102057050",
  "data": {
    "resolved": {
      "authorize_data": {
        "opt_scene": "setting",
        "scope": "c2c_push"
      }
    }
  },
  "id": "c30c003e-9454-4450-8e5e-665267c088c4",
  "scene": "c2c",
  "timestamp": "2026-07-20T21:54:38+08:00",
  "type": 18,
  "user_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "version": 1
}
```

<a id="page-70"></a>

### 订阅消息授权状态变更

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/subscribe_message_status.html

用户对订阅消息模板的授权状态发生变化时触发。 可用于判断用户是否允许/拒绝接收某个订阅消息模板。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | SUBSCRIBE_MESSAGE_STATUS |
| Intent | GROUP_AND_C2C_EVENT (1&lt;&lt;25) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| group_openid | string | 群 OpenID（群订阅场景时有值） |
| openid | string | 用户 OpenID（个人订阅场景时有值） |
| result | [] SubscribeMsgTemplateResult | 各模板的授权结果列表 |

**SubscribeMsgTemplateResult**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| template_id | integer | 平台提供的订阅模板 ID |
| custom_template_id | string | 自定义订阅模板 ID |
| op | integer | 用户操作。1=允许订阅, 2=拒绝订阅 |
| subscribe_id | string | 订阅 ID，发送订阅消息时需使用 |
| subscribe_ts | integer | 订阅操作时间戳（Unix 秒） |
| update_ts | integer | 订阅状态最后更新时间戳（Unix 秒） |

##### 事件示例

**订阅消息授权状态变更**

```text
{
  "openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "result": [
    {
      "template_id": 10001,
      "custom_template_id": "tpl_abc123",
      "op": 1,
      "subscribe_id": "sub_def456",
      "subscribe_ts": 1784276820,
      "update_ts": 1784276820
    },
    {
      "template_id": 10002,
      "custom_template_id": "tpl_xyz789",
      "op": 2,
      "subscribe_id": "sub_ghi012",
      "subscribe_ts": 1784276815,
      "update_ts": 1784276820
    }
  ]
}
```

<a id="page-196"></a>

### 机器人主动消息开关变更

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_bot_proactive_msg_change.html

群主或管理员开启或关闭机器人主动消息能力时触发。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GROUP_BOT_PROACTIVE_MSG_CHANGE |
| Intent | GROUP_AND_C2C_EVENT (1&lt;&lt;25) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| timestamp | integer | 事件时间戳（秒） |
| group_openid | string | 群 openid |
| bot_openid | string | 机器人 openid |
| op_member_openid | string | 操作者 openid |
| allow_proactive_msg | boolean | 变更后是否允许主动消息 |
| previous_allow_proactive_msg | boolean | 变更前是否允许主动消息 |

#### 事件示例

**机器人主动消息开关变更**

```json
{
  "timestamp": 1796119332,
  "group_openid": "C9E1A2F3B4D5E6F7A8B9C0D1E2F3A4B5",
  "bot_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "op_member_openid": "E7F8A9B0C1D2E3F4A5B6C7D8E9F0A1B2",
  "allow_proactive_msg": false,
  "previous_allow_proactive_msg": true
}
```

<a id="page-197"></a>

### 机器人接收消息范围变更

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_bot_recv_scope_change.html

机器人的消息接收范围发生变化时触发。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GROUP_BOT_RECV_SCOPE_CHANGE |
| Intent | GROUP_AND_C2C_EVENT (1&lt;&lt;25) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| timestamp | integer | 事件时间戳（Unix 秒） |
| group_openid | string | 群 OpenID |
| bot_openid | string | 机器人 OpenID |
| op_member_openid | string | 操作者 OpenID |
| recv_msg_setting | string | 变更后：all / only_mention / mention_and_context |
| previous_recv_msg_setting | string | 变更前 |

#### 事件示例

**机器人接收消息范围变更**

```json
{
  "timestamp": 1796119332,
  "group_openid": "C9E1A2F3B4D5E6F7A8B9C0D1E2F3A4B5",
  "bot_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "op_member_openid": "E7F8A9B0C1D2E3F4A5B6C7D8E9F0A1B2",
  "recv_msg_setting": "all",
  "previous_recv_msg_setting": "only_mention"
}
```

<a id="page-198"></a>

### 机器人管理员权限变更

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_bot_permission_change.html

群管理修改机器人的管理员权限项时触发，一次操作修改的多项权限在同一事件内下发。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GROUP_BOT_PERMISSION_CHANGE |
| Intent | GROUP_AND_C2C_EVENT (1&lt;&lt;25) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| timestamp | integer | 事件时间戳（Unix 秒） |
| group_openid | string | 群 OpenID |
| bot_openid | string | 机器人 OpenID |
| op_member_openid | string | 操作者 OpenID |
| changes | []BotPermissionChangeItem | 本次变更的权限项 |

**BotPermissionChangeItem**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| permission | string | remove_member / recall_others_message / at_all_members（与查询接口 permission 同一套） |
| enabled | boolean | 变更后是否开启 |

#### 事件示例

**机器人管理员权限变更**

```json
{
  "timestamp": 1796119332,
  "group_openid": "C9E1A2F3B4D5E6F7A8B9C0D1E2F3A4B5",
  "bot_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "op_member_openid": "E7F8A9B0C1D2E3F4A5B6C7D8E9F0A1B2",
  "changes": [
    {
      "permission": "recall_others_message",
      "enabled": true
    }
  ]
}
```

<a id="page-199"></a>

### 群成员角色变更

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_member_role_change.html

机器人在群内的角色发生变化（被设为管理员或取消管理员）时触发；被设为管理员时携带当前管理员权限快照。

#### 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GROUP_MEMBER_ROLE_CHANGE |
| Intent | GROUP_AND_C2C_EVENT (1&lt;&lt;25) |

##### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| timestamp | integer | 事件时间戳（Unix 秒） |
| group_openid | string | 群 OpenID |
| member_openid | string | 被变更成员的 openid |
| op_member_openid | string | 操作者 openid |
| member_role | string | 变更后角色：member / admin / owner |
| previous_member_role | string | 变更前角色 |
| admin_permissions | []BotPermissionItem | 当前管理员权限快照（查询失败时为空） |

**BotPermissionItem**

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| permission | string | 权限项：remove_member / recall_others_message / at_all_members |
| group_authorized | boolean | 群主是否授权机器人使用该项 |

#### 事件示例

**群成员角色变更**

```json
{
  "timestamp": 1796119332,
  "group_openid": "C9E1A2F3B4D5E6F7A8B9C0D1E2F3A4B5",
  "member_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "op_member_openid": "E7F8A9B0C1D2E3F4A5B6C7D8E9F0A1B2",
  "member_role": "admin",
  "previous_member_role": "member",
  "admin_permissions": [
    {
      "permission": "remove_member",
      "group_authorized": true
    },
    {
      "permission": "recall_others_message",
      "group_authorized": true
    },
    {
      "permission": "at_all_members",
      "group_authorized": false
    }
  ]
}
```

<a id="sec-10"></a>

## 十一、错误码与排错

<a id="page-73"></a>

### 错误与调试（dev-prepare/error-trace/）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/error-trace/

#### 错误码

#### 有关 traceID

在 openapi 的返回 http 头上，有一个 `X-Tps-trace-ID` 自定义头部，是平台的链路追踪 ID，如果开发者有无法自己定位的问题，需要找平台协助的时候，可以提取这个 ID，提交给平台方。

方便查询相关日志。

<a id="page-75"></a>

### WebSocket

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/error-trace/websocket.html

##### 错误码 code

| 值 | 含义 | 是否可以重试 RESUME | 是否可以重试 IDENTIFY |
| --- | --- | --- | --- |
| 4001 | 无效的 opcode | 否 | 否 |
| 4002 | 无效的 payload | 否 | 否 |
| 4007 | seq 错误 | 否 | 是 |
| 4006 | 无效的 session id，无法继续 resume，请 identify | 否 | 是 |
| 4008 | 发送 payload 过快，请重新连接，并遵守连接后返回的频控信息 | 是 | 是 |
| 4009 | 连接过期，请重连并执行 resume 进行重新连接 | 是 | 是 |
| 4010 | 无效的 shard | 否 | 否 |
| 4011 | 连接需要处理的 guild 过多，请进行合理的分片 | 否 | 否 |
| 4012 | 无效的 version | 否 | 否 |
| 4013 | 无效的 intent | 否 | 否 |
| 4014 | intent 无权限 | 否 | 否 |
| 4014 | intent 无权限 | 否 | 否 |
| 4900~4913 | 内部错误，请重连 | 否 | 是 |
| 4914 | 机器人已下架,只允许连接沙箱环境,请断开连接,检验当前连接环境 | 否 | 否 |
| 4915 | 机器人已封禁,不允许连接,请断开连接,申请解封后再连接 | 否 | 否 |

##### 针对 WebSocket 错误码的简单处理逻辑

* 4009 可以重新发起 resume
* 4914，4915 不可以连接，请联系官方解封
* 其他错误，请重新发起 identify

<a id="page-87"></a>

### 业务报错返回的数据信息(Data)（gateway/error/data/model.html）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/gateway/error/data/model.html

##### Data

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| message_audit | MessageAudited 对象 | 消息审核信息，只会填充该对象的 audit_id 字段 |

<a id="page-86"></a>

### websocket 错误

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/gateway/error/error.html

##### code

| 值 | 含义 | 是否可以重试 RESUME | 是否可以重试 IDENTIFY |
| --- | --- | --- | --- |
| 4001 | 无效的 opcode | 否 | 否 |
| 4002 | 无效的 payload | 否 | 否 |
| 4007 | seq 错误 | 否 | 是 |
| 4006 | 无效的 session id，无法继续 resume，请 identify | 否 | 是 |
| 4008 | 发送 payload 过快，请重新连接，并遵守连接后返回的频控信息 | 是 | 是 |
| 4009 | 连接过期，请重连并执行 resume 进行重新连接 | 是 | 是 |
| 4010 | 无效的 shard | 否 | 否 |
| 4011 | 连接需要处理的 guild 过多，请进行合理的分片 | 否 | 否 |
| 4012 | 无效的 version | 否 | 否 |
| 4013 | 无效的 intent | 否 | 否 |
| 4014 | intent 无权限 | 否 | 否 |
| 4014 | intent 无权限 | 否 | 否 |
| 4900~4913 | 内部错误，请重连 | 否 | 是 |
| 4914 | 机器人已下架,只允许连接沙箱环境,请断开连接,检验当前连接环境 | 否 | 否 |
| 4915 | 机器人已封禁,不允许连接,请断开连接,申请解封后再连接 | 否 | 否 |

##### 针对 websocket 错误码的简单处理逻辑

* 4009 可以重新发起 resume
* 4914，4915 不可以连接，请联系官方解封
* 其他错误，请重新发起 identify

<a id="sec-11"></a>

## 十二、更新日志（变更记录）

<a id="page-72"></a>

### 变更记录

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/changelog.html

#### 20261225

##### 优化

* **错误码描述**：优化错误码描述（公共错误码 11253 ErrorCheckAppPrivilegeNotPass 描述更新为「应用无接口访问权限」）。

#### 20261223

##### 下线

* **频道日程相关接口**：下线频道日程相关接口（获取日程列表、获取日程详情、创建日程、修改日程、删除日程）。

#### 20261218

##### 新增

* **自动建议（`suggest_prompt`）**：单聊消息（`POST /v2/users/{user_openid}/messages`）的文本、Markdown 消息，以及发送流式消息（`POST /v2/users/{user_openid}/stream_messages`）支持携带自动建议，单条消息最多 3 条、每条建议最多 20 个汉字。
* **API 调用指南**：新增「错误处理与重试策略」，说明可重试错误的退避与凭证刷新方式、不可重试错误的处理原则，并补充重点错误场景处理说明与异常调用处罚策略。

##### 下线

* **群聊消息接收开关事件**：`GROUP_MSG_RECEIVE`（群聊消息接收开启）、`GROUP_MSG_REJECT`（群聊消息接收关闭）两个事件已下线，合并至 `GROUP_BOT_RECV_SCOPE_CHANGE`（机器人接收消息范围变更）事件。发送群聊消息接口的 `event_id` 支持事件同步调整为 `GROUP_BOT_RECV_SCOPE_CHANGE`。
* **频道公告接口**：创建频道公告（`POST /guilds/{guild_id}/announces`）、删除频道公告（`DELETE /guilds/{guild_id}/announces/{message_id}`）两个接口此前已下线，本次仅补充文档中的下线标注与说明，不涉及接口变更。

#### 20261211

##### 新增

* **查询群公告列表（`GET /v2/groups/{group_openid}/announces`）**：新增查询群公告列表接口，返回公告与入群须知，支持游标分页。
* **群机器人状态与权限事件**：新增 `GROUP_BOT_PROACTIVE_MSG_CHANGE`（机器人主动消息开关变更）、`GROUP_BOT_RECV_SCOPE_CHANGE`（机器人接收消息范围变更）、`GROUP_MEMBER_ROLE_CHANGE`（群成员角色变更）、`GROUP_BOT_PERMISSION_CHANGE`（机器人管理员权限变更）4 类事件。

##### 优化

* **获取群基本信息（`GET /v2/groups/{group_openid}/info`）**：响应新增 `owner_openid`（群主 openid）、`owner_union_openid`（群主在应用/开放平台下的统一标识（如有））；接口限频由 30 次/分钟调整为 30 次/秒（按 appid 维度）。
* **获取机器人群内状态（`GET /v2/groups/{group_openid}/bot_state`）**：响应新增 `admin_permissions`，返回机器人管理员权限项及群主授权状态，固定 3 项（`remove_member` / `recall_others_message` / `at_all_members`）。

#### 20261127

##### 优化

* **群消息撤回**：支持通过错误码区分消息已撤回与被其他成员撤回的场景。

#### 20261117

##### 新增

* **群消息私聊回复**：群消息的 `msg_id` 可用于发送单聊消息接口（`POST /v2/users/{user_openid}/messages`），私聊回复该群消息的发送者，要求该用户与机器人为好友关系。有效期与回复次数按群消息规则计算，且与群内回复共用次数上限。
* **群消息被动回复次数**：机器人开发者（机器人账号的管理员）为群主或管理员时，该群每条消息的被动回复次数上限由 5 次提升至 50 次（群内回复与私聊回复均适用）。

##### 优化

* **群消息被动回复有效期**：由 5 分钟延长至 60 分钟（群内回复与私聊回复均适用）。

#### 20261116

##### 新增

* **获取用户基本信息（`GET /v2/users/{user_openid}/info`）**：新增获取用户基本信息接口。
* **单聊消息**：下发事件中增加消息发送者的昵称、头像。
* **群聊消息**：下发事件中增加 `member_nickname`（群内昵称）字段及头像。
* **群统一标识**：获取群基本信息接口，以及机器人进群、退群、群成员增减、群消息等事件新增 `union_group_openid` 字段，支持跨应用关联群 openid（当绑定了3方应用时有效）。

#### 20261028

##### 新增

* **群聊 / 单聊消息**：新增**图文卡片消息**，支持在群聊和单聊场景下发送图文卡片。

#### 20261026

##### 新增

* **群聊 @全部成员**：群聊场景文本消息、markdown 消息支持使用 `<qqbot-at-everyone />` @全部成员，机器人需为该群管理员，且每个群每天仅可发送 1 次。

#### 20261021

##### 新增

* 新增**素材管理**：支持将图片上传至平台，获取 `qqbot-media://` 引用后在 Markdown 消息中使用。

#### 20260916

##### 优化

* **生成分享链接（`/v2/generate_url_link`）** 修正请求和响应字段说明。
* **消息事件（群 @ 消息、群消息、单聊消息）**：`ark_type` 枚举新增 `picture`（图片）取值说明。

#### 20260903

##### 新增

* **群管理接口**
  * 新增**群成员管理** 相关接口：
    * 获取群成员列表
    * 获取群成员信息
    * 群成员批量移除
    * 群黑名单查询
    * 群黑名单操作

##### 优化

* 修改了部分接口描述。

#### 20260812

##### 新增

* **自定义菜单**
  * 新增查询、修改全局自定义菜单接口。
* **指令面板**
  * 新增指令面板管理接口，支持查询列表、创建、查询详情、修改、删除及修改关联对象。

#### 20260810

##### 优化

* **接口调用域名统一**：所有接口调用域名统一为 `api.bot.qq.com`。

##### 新增

* **群消息 / C2C 消息**
  * 发送 Markdown 消息：新增可选参数 `force_verify_image_resource`。开启后，当图片资源转存失败时，将中断消息发送并返回失败（默认关闭，保持原有行为）。
* **群管理接口**
  * 新增**群禁言管理** 相关接口：
    * 查询用户禁言状态
    * 设置用户禁言
  * 新增**入群申请审批** 相关接口：
    * 拉取入群申请列表
    * 审批入群请求
  * 新增**入群自动审批策略** 相关接口。
* **事件**
  * 新增用户入群申请事件。

<a id="sec-12"></a>

## 十三、频道（Guild）开放接口（openapi 目录）

<a id="page-88"></a>

### 表情对象

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/openapi/emoji/model.html

##### Emoji

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 表情ID，系统表情使用数字为ID，emoji使用emoji本身为id，参考 Emoji 列表 |
| type | uint32 | 表情类型 EmojiType |

##### EmojiType

| 值 | 描述 |
| --- | --- |
| 1 | 系统表情 |
| 2 | emoji表情 |

##### Emoji列表

本处列表仅包含部分表情，随着时间推移，可能会与线上情况相比有所增减。建议开发者如果要基于表情表态来做逻辑，优先针对已知的QQ系统表情类型（EmojiType=1）来处理。

| 表情类型 | 表情ID | 表情含义 |
| --- | --- | --- |
| 1 | 4 | 得意 |
| 1 | 5 | 流泪 |
| 1 | 8 | 睡 |
| 1 | 9 | 大哭 |
| 1 | 10 | 尴尬 |
| 1 | 12 | 调皮 |
| 1 | 14 | 微笑 |
| 1 | 16 | 酷 |
| 1 | 21 | 可爱 |
| 1 | 23 | 傲慢 |
| 1 | 24 | 饥饿 |
| 1 | 25 | 困 |
| 1 | 26 | 惊恐 |
| 1 | 27 | 流汗 |
| 1 | 28 | 憨笑 |
| 1 | 29 | 悠闲 |
| 1 | 30 | 奋斗 |
| 1 | 32 | 疑问 |
| 1 | 33 | 嘘 |
| 1 | 34 | 晕 |
| 1 | 38 | 敲打 |
| 1 | 39 | 再见 |
| 1 | 41 | 发抖 |
| 1 | 42 | 爱情 |
| 1 | 43 | 跳跳 |
| 1 | 49 | 拥抱 |
| 1 | 53 | 蛋糕 |
| 1 | 60 | 咖啡 |
| 1 | 63 | 玫瑰 |
| 1 | 66 | 爱心 |
| 1 | 74 | 太阳 |
| 1 | 75 | 月亮 |
| 1 | 76 | 赞 |
| 1 | 78 | 握手 |
| 1 | 79 | 胜利 |
| 1 | 85 | 飞吻 |
| 1 | 89 | 西瓜 |
| 1 | 96 | 冷汗 |
| 1 | 97 | 擦汗 |
| 1 | 98 | 抠鼻 |
| 1 | 99 | 鼓掌 |
| 1 | 100 | 糗大了 |
| 1 | 101 | 坏笑 |
| 1 | 102 | 左哼哼 |
| 1 | 103 | 右哼哼 |
| 1 | 104 | 哈欠 |
| 1 | 106 | 委屈 |
| 1 | 109 | 左亲亲 |
| 1 | 111 | 可怜 |
| 1 | 116 | 示爱 |
| 1 | 118 | 抱拳 |
| 1 | 120 | 拳头 |
| 1 | 122 | 爱你 |
| 1 | 123 | NO |
| 1 | 124 | OK |
| 1 | 125 | 转圈 |
| 1 | 129 | 挥手 |
| 1 | 144 | 喝彩 |
| 1 | 147 | 棒棒糖 |
| 1 | 171 | 茶 |
| 1 | 173 | 泪奔 |
| 1 | 174 | 无奈 |
| 1 | 175 | 卖萌 |
| 1 | 176 | 小纠结 |
| 1 | 179 | doge |
| 1 | 180 | 惊喜 |
| 1 | 181 | 骚扰 |
| 1 | 182 | 笑哭 |
| 1 | 183 | 我最美 |
| 1 | 201 | 点赞 |
| 1 | 203 | 托脸 |
| 1 | 212 | 托腮 |
| 1 | 214 | 啵啵 |
| 1 | 219 | 蹭一蹭 |
| 1 | 222 | 抱抱 |
| 1 | 227 | 拍手 |
| 1 | 232 | 佛系 |
| 1 | 240 | 喷脸 |
| 1 | 243 | 甩头 |
| 1 | 246 | 加油抱抱 |
| 1 | 262 | 脑阔疼 |
| 1 | 264 | 捂脸 |
| 1 | 265 | 辣眼睛 |
| 1 | 266 | 哦哟 |
| 1 | 267 | 头秃 |
| 1 | 268 | 问号脸 |
| 1 | 269 | 暗中观察 |
| 1 | 270 | emm |
| 1 | 271 | 吃瓜 |
| 1 | 272 | 呵呵哒 |
| 1 | 273 | 我酸了 |
| 1 | 277 | 汪汪 |
| 1 | 278 | 汗 |
| 1 | 281 | 无眼笑 |
| 1 | 282 | 敬礼 |
| 1 | 284 | 面无表情 |
| 1 | 285 | 摸鱼 |
| 1 | 287 | 哦 |
| 1 | 289 | 睁眼 |
| 1 | 290 | 敲开心 |
| 1 | 293 | 摸锦鲤 |
| 1 | 294 | 期待 |
| 1 | 297 | 拜谢 |
| 1 | 298 | 元宝 |
| 1 | 299 | 牛啊 |
| 1 | 305 | 右亲亲 |
| 1 | 306 | 牛气冲天 |
| 1 | 307 | 喵喵 |
| 1 | 314 | 仔细分析 |
| 1 | 315 | 加油 |
| 1 | 318 | 崇拜 |
| 1 | 319 | 比心 |
| 1 | 320 | 庆祝 |
| 1 | 322 | 拒绝 |
| 1 | 324 | 吃糖 |
| 1 | 326 | 生气 |
| 2 | 9728 | ☀ 晴天 |
| 2 | 9749 | ☕ 咖啡 |
| 2 | 9786 | ☺ 可爱 |
| 2 | 10024 | ✨ 闪光 |
| 2 | 10060 | ❌ 错误 |
| 2 | 10068 | ❔ 问号 |
| 2 | 127801 | 🌹 玫瑰 |
| 2 | 127817 | 🍉 西瓜 |
| 2 | 127822 | 🍎 苹果 |
| 2 | 127827 | 🍓 草莓 |
| 2 | 127836 | 🍜 拉面 |
| 2 | 127838 | 🍞 面包 |
| 2 | 127847 | 🍧 刨冰 |
| 2 | 127866 | 🍺 啤酒 |
| 2 | 127867 | 🍻 干杯 |
| 2 | 127881 | 🎉 庆祝 |
| 2 | 128027 | 🐛 虫 |
| 2 | 128046 | 🐮 牛 |
| 2 | 128051 | 🐳 鲸鱼 |
| 2 | 128053 | 🐵 猴 |
| 2 | 128074 | 👊 拳头 |
| 2 | 128076 | 👌 好的 |
| 2 | 128077 | 👍 厉害 |
| 2 | 128079 | 👏 鼓掌 |
| 2 | 128089 | 👙 内衣 |
| 2 | 128102 | 👦 男孩 |
| 2 | 128104 | 👨 爸爸 |
| 2 | 128147 | 💓 爱心 |
| 2 | 128157 | 💝 礼物 |
| 2 | 128164 | 💤 睡觉 |
| 2 | 128166 | 💦 水 |
| 2 | 128168 | 💨 吹气 |
| 2 | 128170 | 💪 肌肉 |
| 2 | 128235 | 📫 邮箱 |
| 2 | 128293 | 🔥 火 |
| 2 | 128513 | 😁 呲牙 |
| 2 | 128514 | 😂 激动 |
| 2 | 128516 | 😄 高兴 |
| 2 | 128522 | 😊 嘿嘿 |
| 2 | 128524 | 😌 羞涩 |
| 2 | 128527 | 😏 哼哼 |
| 2 | 128530 | 😒 不屑 |
| 2 | 128531 | 😓 汗 |
| 2 | 128532 | 😔 失落 |
| 2 | 128536 | 😘 飞吻 |
| 2 | 128538 | 😚 亲亲 |
| 2 | 128540 | 😜 淘气 |
| 2 | 128541 | 😝 吐舌 |
| 2 | 128557 | 😭 大哭 |
| 2 | 128560 | 😰 紧张 |
| 2 | 128563 | 😳 瞪眼 |

<a id="page-91"></a>

### 业务报错返回的数据信息(Data)（openapi/error/data/model.html）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/data/model.html

#### Data

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| message_audit | MessageAudited 对象 | 消息审核信息，只会填充该对象的 audit_id 字段 |

<a id="page-89"></a>

### 错误与调试（openapi/error/error.html）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html

#### OpenAPI错误码

错误码分为两部分：

* http 状态码
* http body 返回的 json 中的 err_code

例如：

```json
{
  "err_code": 40034005,
  "message": "回复消息msg_id已过期",
  "trace_id": "4a8a61565b909f199b1ec169fdd6f49e"
}
```

##### HTTP 状态码

| 值 | 含义 |
| --- | --- |
| 200 | 成功 |
| 204 | 成功，但是无包体，一般用于删除操作 |
| 201,202 | 异步操作成功，虽然说成功，但是会返回一个 error body，需要特殊处理 |
| 401 | 认证失败 |
| 404 | 未找到 API |
| 405 | http method 不允许 |
| 429 | 频率限制 |
| 500 | 处理失败 |
| 504 | 处理失败 |

##### 公共错误码

> 以下为所有接口通用的公共错误码。各接口特有的错误码请查阅具体接口文档中的「错误码」章节。

| 值 | 含义 |
| --- | --- |
| 10001 | UnknownAccount 账号异常 |
| 10003 | UnknownChannel 子频道异常 |
| 10004 | UnknownGuild 频道异常 |
| 11281 | ErrorCheckAdminFailed 检查是否是管理员失败，系统错误，一般重试一次会好，最多只能重试一次 |
| 11282 | ErrorCheckAdminNotPass 检查是否是管理员未通过，该接口需要管理员权限，但是用户在添加机器人的时候并未授予该权限，属于逻辑错误，可以提示用户进行授权 |
| 11251 | ErrorWrongAppid 参数中的 appid 错误，开发者填的 token 错误，appid 无法识别 |
| 11252 | ErrorCheckAppPrivilegeFailed 检查应用权限失败，系统错误，一般重试一次会好，最多只能重试一次 |
| 11253 | ErrorCheckAppPrivilegeNotPass 应用无接口访问权限 |
| 11254 | ErrorInterfaceForbidden 应用接口被封禁，该机器人虽然获得了该接口权限，但是被封禁了。 |
| 11261 | ErrorWrongAppid 参数中缺少 appid，同 11251 |
| 11262 | ErrorCheckRobot 当前接口不支持使用机器人 Bot Token 调用 |
| 11263 | ErrorCheckGuildAuth 检查频道权限失败，系统错误，一般重试一次会好，最多只能重试一次 |
| 11264 | ErrorGuildAuthNotPass 检查小站权限未通过，管理员添加机器人的时候未授予该接口权限，属于逻辑错误，可提示用户进行授权，如果已经给予授权，请检查传递的 guild id 是否正确 |
| 11265 | ErrorRobotHasBaned 机器人已经被封禁 |
| 11241 | ErrorWrongToken 参数中缺少 token |
| 11242 | ErrorCheckTokenFailed 校验 token 失败，系统错误，一般重试一次会好，最多只能重试一次 |
| 11243 | ErrorCheckTokenNotPass 校验 token 未通过，用户填充的 token 错误，需要开发者进行检查 |
| 11273 | ErrorCheckUserAuth 检查用户权限失败，当前接口不支持使用 Bearer Token 调用 |
| 11274 | ErrorUserAuthNotPass 检查用户权限未通过，用户 OAuth 授权时未给与该接口权限，可提示用户重新进行授权 |
| 11275 | ErrorWrongAppid 无 appid，同 11251 |
| 11301 | ErrorGetHTTPHeader HTTP Header 无效 |
| 11302 | ErrorGetHeaderUIN HTTP Header 无效 |
| 11303 | ErrorGetNick 获取昵称失败 |
| 11304 | ErrorGetAvatar 获取头像失败 |
| 11305 | ErrorGetGuildID 获取频道 ID 失败 |
| 11306 | ErrorGetGuildInfo 获取频道信息失败 |
| 12001 | ReplaceIDFailed 替换 id 失败 |
| 12002 | RequestInvalid 请求体错误 |
| 12003 | ResponseInvalid 回包错误 |
| 20028 | ChannelHitWriteRateLimit 子频道消息触发限频 |
| 50006 | CannotSendEmptyMessage 消息为空 |
| 50035 | InvalidFormBody form-data 内容异常 |
| 50037 | 带有markdown消息只支持 markdown 或者 keyboard 组合 |
| 50038 | 非同频道同子频道 |
| 50039 | 获取消息失败 |
| 50040 | 消息模版类型错误 |
| 50041 | markdown 有空值 |
| 50042 | markdown 列表长达最大值 |
| 50043 | guild_id 转换失败 |
| 50045 | 不能回复机器人自己产生的消息 |
| 50046 | 非 at 机器人消息 |
| 50047 | 非机器人产生的消息 或者 at 机器人消息 |
| 50048 | message id 不能为空 |
| 50049 | 只能修改含有 keyboard 元素的消息 |
| 50050 | 修改消息时，keyboard 元素不能为空 |
| 50051 | 只能修改机器人自己发送的消息 |
| 50053 | 修改消息错误 |
| 50054 | markdown 模版参数错误 |
| 50055 | 无效的 markdown content |
| 50056 | 不允许发送 markdown content |
| 50057 | markdown 参数只支持原生语法或者模版二选一 |
| 301000~301099 | 子频道权限错误 |
| 301000 | 参数错误 |
| 301001 | 查询频道信息错误 |
| 301002 | 查询子频道权限错误 |
| 301003 | 修改子频道权限错误 |
| 301004 | 私密子频道关联的人数到达上限 |
| 301005 | 调用 Rpc 服务失败 |
| 301006 | 非群成员没有查询权限 |
| 301007 | 参数超过数量限制 |
| 302000 | 参数错误 |
| 302001 | 查询频道信息错误 |
| 302002 | 查询日程列表失败 |
| 302003 | 查询日程失败 |
| 302004 | 修改日程失败 |
| 302005 | 删除日程失败 |
| 302006 | 创建日程失败 |
| 302007 | 获取创建者信息失败 |
| 302008 | 子频道 ID 不能为空 |
| 302009 | 频道系统错误，请联系客服 |
| 302010 | 暂无修改日程权限 |
| 302011 | 日程活动已被删除 |
| 302012 | 每天只能创建 10 个日程，明天再来吧！ |
| 302013 | 创建日程触发安全打击 |
| 302014 | 日程持续时间超过 7 天，请重新选择 |
| 302015 | 开始时间不能早于当前时间 |
| 302016 | 结束时间不能早于开始时间 |
| 302017 | Schedule 对象为空 |
| 302018 | 参数类型转换失败 |
| 302019 | 调用下游失败，请联系客服 |
| 302020 | 日程内容违规、账号违规 |
| 302021 | 频道内当日新增活动达上限 |
| 302022 | 不能绑定非当前频道的子频道 |
| 302023 | 开始时跳转不可绑定日程子频道 |
| 302024 | 绑定的子频道不存在 |
| 304003 | URL_NOT_ALLOWED url 未报备 |
| 304004 | ARK_NOT_ALLOWED 没有发 ark 消息权限 |
| 304005 | EMBED_LIMIT embed 长度超限 |
| 304006 | SERVER_CONFIG 后台配置错误 |
| 304007 | GET_GUILD 查询频道异常 |
| 304008 | GET_BOT 查询机器人异常 |
| 304009 | GET_CHENNAL 查询子频道异常 |
| 304010 | CHANGE_IMAGE_URL 图片转存错误 |
| 304011 | NO_TEMPLATE 模板不存在 |
| 304012 | GET_TEMPLATE 取模板错误 |
| 304014 | TEMPLATE_PRIVILEGE 没有模板权限 |
| 304016 | SEND_ERROR 发消息错误 |
| 304017 | UPLOAD_IMAGE 图片上传错误 |
| 304018 | SESSION_NOT_EXIST 机器人没连上 gateway |
| 304019 | AT_EVERYONE_TIMES @全体成员 次数超限 |
| 304020 | FILE_SIZE 文件大小超限 |
| 304021 | GET_FILE 下载文件错误 |
| 304022 | PUSH_TIME 推送消息时间限制 |
| 304023 | PUSH_MSG_ASYNC_OK 推送消息异步调用成功, 等待人工审核 |
| 304024 | REPLY_MSG_ASYNC_OK 回复消息异步调用成功, 等待人工审核 |
| 304025 | BEAT 消息被打击 |
| 304026 | MSG_ID 回复的消息 id 错误 |
| 304027 | MSG_EXPIRE 回复的消息过期 |
| 304028 | MSG_PROTECT 非 At 当前用户的消息不允许回复 |
| 304029 | CORPUS_ERROR 调语料服务错误 |
| 304030 | CORPUS_NOT_MATCH 语料不匹配 |
| 304031 | 私信已关闭 |
| 304032 | 私信不存在 |
| 304033 | 拉私信错误 |
| 304034 | 不是私信成员 |
| 304035 | 推送消息超过子频道数量限制 |
| 304036 | 没有 markdown 模板的权限 |
| 304037 | 没有发消息按钮组件的权限 |
| 304038 | 消息按钮组件不存在 |
| 304039 | 消息按钮组件解析错误 |
| 304040 | 消息按钮组件消息内容错误 |
| 304044 | 取消息设置错误 |
| 304045 | 子频道主动消息数限频 |
| 304046 | 不允许在此子频道发主动消息 |
| 304047 | 主动消息推送超过限制的子频道数 |
| 304048 | 不允许在此频道发主动消息 |
| 304049 | 私信主动消息数限频 |
| 304050 | 私信主动消息总量限频 |
| 304051 | 消息设置引导请求构造错误 |
| 304052 | 发消息设置引导超频 |
| 306001 | param invalid 撤回消息参数错误 |
| 306002 | msgid error 消息 id 错误 |
| 306003 | fail to get message 获取消息错误(可重试) |
| 306004 | no permission to delete message 没有撤回此消息的权限 |
| 306005 | retract message error 消息撤回失败(可重试) |
| 306006 | fail to get channel 获取子频道失败(可重试) |
| 501000~501999 | 公告错误 |
| 501001 | 参数校验失败 |
| 501002 | 创建子频道公告失败(可重试) |
| 501003 | 删除子频道公告失败(可重试) |
| 501004 | 获取频道信息失败(可重试) |
| 501005 | MessageID 错误 |
| 501006 | 创建频道全局公告失败(可重试) |
| 501007 | 删除频道全局公告失败(可重试) |
| 501008 | MessageID 不存在 |
| 501009 | MessageID 解析失败 |
| 501010 | 此条消息非子频道内消息 |
| 501011 | 创建精华消息失败(可重试) |
| 501012 | 删除精华消息失败(可重试) |
| 501013 | 精华消息超过最大数量 |
| 501014 | 安全打击 |
| 501015 | 此消息不允许设置 |
| 501016 | 频道公告子频道推荐超过最大数量 |
| 501017 | 非频道主或管理员 |
| 501018 | 推荐子频道 ID 无效 |
| 501019 | 公告类型错误 |
| 501020 | 创建推荐子频道类型频道公告失败 |
| 502000~502099 | 禁言相关错误 |
| 502001 | 频道 id 无效 |
| 502002 | 频道 id 为空 |
| 502003 | 用户 id 无效 |
| 502004 | 用户 id 为空 |
| 502005 | timestamp 不合法 |
| 502006 | timestamp 无效 |
| 502007 | 参数转换错误 |
| 502008 | rpc 调用失败 |
| 502009 | 安全打击 |
| 502010 | 请求头错误 |
| 503001 | 频道 id 无效 |
| 503002 | 频道 id 为空 |
| 503003 | 获取子频道信息失败 |
| 503004 | 超出发布帖子的频次限制 |
| 503005 | 帖子标题为空 |
| 503006 | 帖子内容为空 |
| 503007 | 帖子ID为空 |
| 503008 | 获取X-Uin失败 |
| 503009 | 帖子ID无效或不合法 |
| 503010 | 通过Uin获取TinyID失败 |
| 503011 | 帖子ID里面的时间戳无效或不合法 |
| 503012 | 帖子不存在或已删除 |
| 503013 | 服务器内部错误 |
| 503014 | 帖子JSON内容解析失败 |
| 503015 | 帖子内容转换失败 |
| 503016 | 链接数量超过限制 |
| 503017 | 字数超过限制 |
| 503018 | 图片数量超过限制 |
| 503019 | 视频数量超过限制 |
| 503020 | 标题长度超过限制 |
| 504000~504999 | 消息频率相关错误 |
| 504001 | 请求参数无效错误 |
| 504002 | 获取 HTTP 头失败 |
| 504003 | 获取 BOT UIN 错误 |
| 504004 | 获取消息频率设置信息错误 |
| 610000-619999 | 频道权限错误                                                                                             ~~ |
| 610001 | 获取频道 ID 失败 |
| 610002 | 获取 HTTP 头失败 |
| 610003 | 获取机器人号码失败 |
| 610004 | 获取机器人角色失败 |
| 610005 | 获取机器人角色内部错误 |
| 610006 | 拉取机器人权限列表失败 |
| 610007 | 机器人不在频道内 |
| 610008 | 无效参数 |
| 610009 | 获取 API 接口详情失败 |
| 610010 | API 接口已授权 |
| 610011 | 获取机器人信息失败 |
| 610012 | 限频失败 |
| 610013 | 已限频 |
| 610014 | api 授权链接发送失败 |
| 620001-629999 | 表情表态错误 |
| 620001 | 表情表态无效参数 |
| 620002 | 已经达到表情反应的类型数量上限 |
| 620003 | 已经设置过该表情表态 |
| 620004 | 没有设置过该表情表态 |
| 620005 | 没有权限设置表情表态 |
| 620006 | 操作限频 |
| 620007 | 表情表态操作失败，请重试 |
| 630001-639999 | 互动回调数据更新 |
| 630001 | 互动回调数据更新无效参数 |
| 630002 | 互动回调数据更新获取AppID失败 |
| 630003 | 互动回调数据AppID不匹配 |
| 630004 | 互动回调数据更新内部存储错误 |
| 630005 | 互动回调数据更新内部存储读取错误 |
| 630006 | 互动回调数据更新读取请求AppID失败 |
| 630007 | 互动回调数据太大 |
| 1000000~2999999 | 发消息错误 |
| 1100100 | 安全打击：消息被限频 |
| 1100101 | 安全打击：内容涉及敏感，请返回修改 |
| 1100102 | 安全打击：抱歉，暂未获得新功能体验资格 |
| 1100103 | 安全打击 |
| 1100104 | 安全打击：该群已失效或当前群已不存在 |
| 1100300 | 系统内部错误 |
| 1100301 | 调用方不是群成员 |
| 1100302 | 获取指定频道名称失败 |
| 1100303 | 主页频道非管理员不允许发消息 |
| 1100304 | @次数鉴权失败 |
| 1100305 | TinyId 转换 Uin 失败 |
| 1100306 | 非私有频道成员 |
| 1100307 | 非白名单应用子频道 |
| 1100308 | 触发频道内限频 |
| 1100499 | 其他错误 |
| 3000000~3999999 | 编辑消息错误 |
| 3300006 | 安全打击 |

#### 全链路追踪

平台的链路追踪 `TraceID` 可通过两种方式获取：

* **HTTP 响应头**：`X-Tps-trace-ID` 字段
* **响应 Body**：返回体中的 `trace_id` 字段

如果开发者有无法自行定位的问题，需要找平台协助时，可提取该 ID 提交给平台方，方便查询相关日志。

#### WebSocket 错误码

| 值 | 含义 | 是否可以重试 RESUME | 是否可以重试 IDENTIFY |
| --- | --- | --- | --- |
| 4001 | 无效的 opcode | 否 | 否 |
| 4002 | 无效的 payload | 否 | 否 |
| 4007 | seq 错误 | 否 | 是 |
| 4006 | 无效的 session id，无法继续 resume，请 identify | 否 | 是 |
| 4008 | 发送 payload 过快，请重新连接，并遵守连接后返回的频控信息 | 是 | 是 |
| 4009 | 连接过期，请重连并执行 resume 进行重新连接 | 是 | 是 |
| 4010 | 无效的 shard | 否 | 否 |
| 4011 | 连接需要处理的 guild 过多，请进行合理的分片 | 否 | 否 |
| 4012 | 无效的 version | 否 | 否 |
| 4013 | 无效的 intent | 否 | 否 |
| 4014 | intent 无权限 | 否 | 否 |
| 4900~4913 | 内部错误，请重连 | 否 | 是 |
| 4914 | 机器人已下架,只允许连接沙箱环境,请断开连接,检验当前连接环境 | 否 | 否 |
| 4915 | 机器人已封禁,不允许连接,请断开连接,申请解封后再连接 | 否 | 否 |

针对 WebSocket 错误码的简单处理逻辑：

* 4009 可以重新发起 resume
* 4914，4915 不可以连接，请联系官方解封
* 其他错误，请重新发起 identify

<a id="page-90"></a>

### 删除频道成员（openapi/member/delete_member.html）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/openapi/member/delete_member.html

##### 接口

```http
DELETE /guilds/{guild_id}/members/{user_id}
```

##### 功能描述

用于删除 `guild_id` 指定的频道下的成员 `user_id`。

* 需要使用的 `token` 对应的用户具备踢人权限。如果是机器人，要求被添加为管理员。
* 操作成功后，会触发**频道成员删除事件**。
* 无法移除身份为管理员的成员

注意

* 公域机器人暂不支持申请，仅私域机器人可用，选择私域机器人后默认开通。
* 注意: 开通后需要先将机器人从频道移除，然后重新添加，方可生效。

##### Content-Type

```http
application/json
```

##### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| add_blacklist | bool | 删除成员的同时，将该用户添加到频道黑名单中 |
| delete_history_msg_days | int | 删除成员的同时，撤回该成员的消息，可以指定撤回消息的时间范围 |

注：消息撤回时间范围仅支持固定的天数：`3`，`7`，`15`，`30`。 特殊的时间范围：`-1: 撤回全部消息`。默认值为`0`不撤回任何消息。

##### 返回

成功返回 HTTP 状态码 `204`。

##### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

##### 示例

请求数据包

```shell
DELETE /guilds/123456/members/112233
{
    "add_blacklist": true,
    "delete_history_msg_days": -1
}
```

<a id="page-94"></a>

### 获取成员详情

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/openapi/member/get_member.html

#### 接口

```http
GET /guilds/{guild_id}/members/{user_id}
```

#### 功能描述

用于获取 `guild_id` 指定的频道中 `user_id` 对应成员的详细信息。

#### Content-Type

```http
application/json
```

#### 返回

返回[Member](https://bot.q.qq.com/wiki/develop/api-v2/openapi/member/model.html#member) 成员对象。

#### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

#### 示例

请求数据包

```shell
GET /guilds/123456/members/112233
```

响应数据包

```json
{
  "user": {
    "id": "2823701233424295228",
    "username": "xxx",
    "avatar": "https://qqchannel-profile-1251316161.file.myqcloud.com/xxxxxxx",
    "bot": false,
    "union_openid": "",
    "union_user_account": ""
  },
  "nick": "",
  "roles": [
    "1"
  ],
  "joined_at": "2021-12-05T14:08:29+08:00"
}
```

<a id="page-92"></a>

### 获取频道成员列表（openapi/member/get_members.html）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/openapi/member/get_members.html

##### 接口

```http
GET /guilds/{guild_id}/members
```

##### 功能描述

用于获取 `guild_id` 指定的频道中所有成员的详情列表，支持分页。

注意

* 公域机器人暂不支持申请，仅私域机器人可用，选择私域机器人后默认开通。
* 注意: 开通后需要先将机器人从频道移除，然后重新添加，方可生效。

##### Content-Type

```http
application/json
```

##### 参数

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| after | string | 上一次回包中最后一个 member 的 user id， 如果是第一次请求填 0，默认为 0 |
| limit | uint32 | 分页大小，1-400，默认是 1。成员较多的频道尽量使用较大的 limit 值，以减少请求数 |

##### 返回

返回 [Member](https://bot.q.qq.com/wiki/develop/api-v2/openapi/member/model.html#member) 对象数组。

##### 有关返回结果的说明

1. 在每次翻页的过程中，可能会返回上一次请求已经返回过的`member`信息，需要调用方自己根据`user id`来进行去重。

2. 每次返回的`member`数量与`limit`不一定完全相等。翻页请使用最后一个`member`的`user id`作为下一次请求的after参数，直到回包为空，拉取结束。

##### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

##### 示例

请求

```shell
GET /guilds/123456/members?limit=2
```

响应数据包

```json
[
  {
    "user": {
      "id": "xxxxxx",
      "username": "xxxx",
      "avatar": "xxxxxx",
      "bot": false,
      "public_flags": 0,
      "system": false,
      "union_openid": "xxxxxx",
      "union_user_account": ""
    },
    "nick": "",
    "roles": ["1"],
    "joined_at": "2021-12-09T15:53:41+08:00",
    "deaf": false,
    "mute": false,
    "pending": false
  },
  {
    "user": {
      "id": "xxxxxx",
      "username": "秦时明月",
      "avatar": "xxxxxx",
      "bot": false,
      "public_flags": 0,
      "system": false,
      "union_openid": "xxxxxx",
      "union_user_account": ""
    },
    "nick": "",
    "roles": ["4"],
    "joined_at": "2021-12-02T15:19:00+08:00",
    "deaf": false,
    "mute": false,
    "pending": false
  }
]
```

<a id="page-95"></a>

### 成员对象(Member)（openapi/member/model.html）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/openapi/member/model.html

##### Member

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| user | User | 用户的频道基础信息，只有成员相关接口中会填充此信息 |
| nick | string | 用户的昵称 |
| roles | string 数组 | 用户在频道内的身份组ID, 默认值可参考 DefaultRoles |
| joined_at | ISO8601 timestamp | 用户加入频道的时间 |

##### MemberWithGuildID

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| guild_id | string | 频道id |
| user | User | 用户的频道基础信息 |
| nick | string | 用户的昵称 |
| roles | string 数组 | 用户在频道内的身份 |
| joined_at | ISO8601 timestamp | 用户加入频道的时间 |

<a id="page-93"></a>

### 表情表态对象

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/openapi/reaction/model.html

##### MessageReaction

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| user_id | string | 用户ID |
| guild_id | string | 频道ID |
| channel_id | string | 子频道ID |
| target | ReactionTarget | 表态对象 |
| emoji | Emoji | 表态所用表情 |

##### ReactionTarget

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 表态对象ID |
| type | ReactionTargetType | 表态对象类型，参考 ReactionTargetType |

##### ReactionTargetType

| 值 | 描述 |
| --- | --- |
| 0 | 消息 |
| 1 | 帖子 |
| 2 | 评论 |
| 3 | 回复 |

<a id="page-96"></a>

### 获取用户频道列表

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/openapi/user/guilds.html

##### 接口

```http
GET /users/@me/guilds
```

##### 功能描述

用于获取当前用户（机器人）所加入的频道列表，支持分页。

当 `HTTP Authorization` 中填入 `Bot Token` 是获取机器人的数据，填入 `Bearer Token` 则获取用户的数据。 [票据说明](https://bot.q.qq.com/wiki/develop/api-v2/#票据)。

##### Content-Type

```http
application/json
```

##### 参数

| 字段名 | 类型 | 描述 | 要求 |
| --- | --- | --- | --- |
| before | string | 读此 guild id 之前的数据 | before 设置时， 先反序，再分页 |
| after | string | 读此 guild id 之后的数据 | after 和 before 同时设置时， after 参数无效 |
| limit | int | 每次拉取多少条数据 | 默认 100, 最大 100 |

##### 返回

返回 [Guild](https://bot.q.qq.com/wiki/develop/api-v2/openapi/guild/model.html#guild) 对象数组。

##### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

##### 示例

响应数据包

```json
[{
    "id": "696527283900292399",
    "name": "鹅们的萌宠啦咔咔啦",
    "icon": "https://groupprohead-76292.picgzc.qpic.cn/482231626508223/100?t=1626508224633",
    "owner_id": "4828365788198541698",
    "owner": false,
    "joined_at": "2021-12-08T16:12:31+08:00",
    "member_count": 17,
    "max_members": 300,
    "description": "123"
}]
```

<a id="page-97"></a>

### 获取用户详情

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/openapi/user/me.html

##### 接口

```http
GET /users/@me
```

##### 功能描述

用于获取当前用户（机器人）详情。

##### Content-Type

```http
application/json
```

##### 返回

返回 [User](https://bot.q.qq.com/wiki/develop/api-v2/openapi/user/model.html#user) 对象。

##### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

##### 示例

响应数据包

```json
{
  "id": "11586990140073229091",
  "username": "gitsub",
  "avatar": "https://thirdqq.qlogo.cn/g?b=oidb&k=M5TibpXicS7Jt4z89BZxiamAA&s=100&t=1641802698",
  "union_openid": "74F138F7F3AF68C4B8E8325013FCA295",
  "union_user_account": ""
}
```

<a id="page-99"></a>

### 用户对象(User)（openapi/user/model.html）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/openapi/user/model.html

用户对象中所涉及的 ID 类数据，都仅在机器人场景流通，与真实的 ID 无关。请不要理解为真实的 ID

##### User

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| id | string | 用户 id |
| username | string | 用户名 |
| avatar | string | 用户头像地址 |
| bot | bool | 是否是机器人 |
| union_openid | string | 特殊关联应用的 openid，需要特殊申请并配置后才会返回。如需申请，请联系平台运营人员。 |
| union_user_account | string | 机器人关联的互联应用的用户信息，与union_openid关联的应用是同一个。如需申请，请联系平台运营人员。 |

##### 提示

`union_openid` 与 `union_user_account` 只有在单独拉取 member 信息的时候才会提供，在其他的事件中所携带的 user 对象，均无这两个字段的内容。

<a id="page-98"></a>

### 获取带分片 WSS 接入点

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/openapi/wss/shard_url_get.html

##### 接口

```http
GET /gateway/bot
```

##### 功能描述

用于获取 WSS 接入地址及相关信息，通过该地址可建立 `websocket` 长连接。相关信息包括：

* 建议的分片数。
* 目前连接数使用情况。

##### Content-Type

```http
application/json
```

##### 返回

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| url | string | WebSocket 的连接地址 |
| shards | int | 建议的 shard 数 |
| session_start_limit | SessionStartLimit | 创建 Session 限制信息 |

##### SessionStartLimit

| 字段名 | 类型 | 描述 |
| --- | --- | --- |
| total | int | 每 24 小时可创建 Session 数 |
| remaining | int | 目前还可以创建的 Session 数 |
| reset_after | int | 重置计数的剩余时间(ms) |
| max_concurrency | int | 每 5s 可以创建的 Session 数 |

##### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

##### 示例

```json
{
  "wss://api.bot.qq.com/websocket/",
  "shards": 9,
  "session_start_limit": {
    "total": 1000,
    "remaining": 999,
    "reset_after": 14400000,
    "max_concurrency": 1
  }
}
```

<a id="page-100"></a>

### 获取通用 WSS 接入点（openapi/wss/url_get.html）

> 原文：https://bot.q.qq.com/wiki/develop/api-v2/openapi/wss/url_get.html

##### 接口

```http
GET /gateway
```

##### 功能描述

用于获取 WSS 接入地址，通过该地址可建立 `websocket` 长连接。

##### Content-Type

```http
application/json
```

##### 返回

返回一个用于连接 `websocket` 的地址。

##### 错误码

详见[错误码](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html)。

##### 示例

响应数据包

```json
{
  "url": "wss://api.bot.qq.com/websocket/"
}
```