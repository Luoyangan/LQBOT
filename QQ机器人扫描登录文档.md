# QQ 机器人扫码登录接口

Base URL：`https://q.qq.com/lite/`

## 1. 创建绑定任务

**接口**：`POST /create_bind_task`

**请求参数（JSON）**：

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `key` | string | 是 | 本地生成的 32 字节 AES 密钥，Base64 编码，用于解密 AppSecret |

**请求示例**：

```json
{
  "key": "<AES密钥Base64>"
}
```

**响应字段**：

|字段|类型|说明|
|---|---|---|
|`retcode`|`int`|0 成功|
|`msg`|`string`|错误信息|
|`data.task_id`|`string`|绑定任务 ID，用于生成二维码和轮询|

**二维码内容**：

```text
https://q.qq.com/qqbot/openclaw/connect.html?task_id=<task_id>
```

## 2. 轮询绑定结果
**接口**：`POST /poll_bind_result`

**请求参数（JSON）**：

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `task_id` | string | 是 | 创建绑定任务返回的 task_id |

**请求示例**：

```json
{
  "task_id": "<task_id>"
}
```
**轮询间隔**：建议 2 秒一次。

**响应字段**：

|字段|类型|说明|
|---|---|---|
|`retcode`|`int`|0 成功|
|`msg`|`string`|错误信息|
|`data.status`|`int`|业务状态码|
|`data.bot_appid`|`string`|机器人 AppID，status=2 时返回|
|`data.bot_encrypt_secret`|`string`|加密的 AppSecret，status=2 时返回|
|`data.user_openid`|`string`|扫码用户 OpenID，status=2 时返回|
**status 状态码**：

|status|含义|说明|
|---|---|---|
|1|pending|等待扫码确认|
|2|completed|已确认授权，可保存凭据|
|3|expired|二维码过期，需重新创建任务|

3. AppSecret 解密
bot_encrypt_secret 为 Base64 编码，解码后布局：

```text
IV(12字节) || ciphertext || tag(16字节)
```
使用创建任务时的 key（Base64 解码后）进行 AES-256-GCM 解密，得到明文 AppSecret。

轮询到 status = 2 后停止轮询，保存 bot_appid 和解密后的 AppSecret。
