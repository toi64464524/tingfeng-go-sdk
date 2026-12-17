# 听风商户 SDK · Go

适用 OpenAPI v1，SDK 版本 v1.0.0。用于商户服务端管理一个应用的监控地址、接收 Webhook。首次接入先运行只读示例，看到本应用的 `app_` 编号后再添加地址。

[在线接口手册](API.md) · [六链事件字典](API.md#5-六链完整事件码) · [交易类型筛选](#按交易类型筛选)

## 1. 接入准备

Go 1.21+，仅使用标准库。在业务项目的 Go 模块目录执行以下命令。

以下命令固定到支持交易类型筛选的源码提交。旧版同名标签 `v1.0.0` 不包含本次更新。

```bash
go get github.com/toi64464524/tingfeng-go-sdk@e24c5392f2ff0d0737fe7203d12761ff6371f3f0
```

在 Go 文件中使用 `import tf "github.com/toi64464524/tingfeng-go-sdk"`。

在商户中心创建并启用应用，选择链和监听事件，配置服务器出口 IP 白名单和 HTTPS 回调地址。每个应用属于一条链，同一个 EVM 地址在 ETH 与 BSC 上需要两套应用配置。

环境变量 | 到哪里取 | 用途
---|---|---
`TF_BASE_URL` | 正式环境 `https://tingfeng-api.te-dd.com` | 只填根域名，SDK 自动加 `/api/v1`
`TF_API_KEY_ID` | 应用详情中的 OpenAPI Key ID | 请求身份
`TF_API_SECRET` | 同一应用的 API Secret | 发送请求时计算签名
`TF_WEBHOOK_KEY_ID` | 同一应用的 Webhook Key ID | 接收回调时核对身份
`TF_WEBHOOK_SECRET` | 同一应用的 Webhook Secret | 校验回调正文

只读查询需要前三项。服务端进程通过环境变量读取配置。`.env.example` 仅列出变量名，SDK 不自动加载文件。以下是临时终端的示意写法，请替换占位符。部署时通过服务端密钥管理注入，避免写入 Git、客户端或日志。

```bash
export TF_BASE_URL='https://tingfeng-api.te-dd.com'
export TF_API_KEY_ID='<OpenAPI Key ID>'
export TF_API_SECRET='<API Secret>'
export TF_WEBHOOK_KEY_ID='<Webhook Key ID>'
export TF_WEBHOOK_SECRET='<Webhook Secret>'
```

Windows PowerShell 使用 `$env:TF_BASE_URL = 'https://tingfeng-api.te-dd.com'`，其余四项同理。

## 2. 第一次请求

在本目录运行 `go run ./cmd/example`。示例只查应用信息，不修改监控地址。

```go
package main

import (
 "context"
 "fmt"
 "log"
 "os"
 tf "github.com/toi64464524/tingfeng-go-sdk"
)

func main(){
 client,err:=tf.New(os.Getenv("TF_BASE_URL"),os.Getenv("TF_API_KEY_ID"),os.Getenv("TF_API_SECRET"))
 if err!=nil{log.Fatal(err)}
 ctx:=context.Background()
 result,err:=client.App(ctx)
 if err!=nil{log.Fatal(err)}
 fmt.Println(result["app"].(tf.Data)["id"])
}
```

正常输出为本应用的业务编号，例如 `app_demo`。SDK 已解开最外层 `data`，无需再取一次。Go 返回 `tf.Data` 和 `error`，JSON 数字按 `json.Number` 解码。

## 3. 接口速查

方法 | HTTP 路径 | 参数与成功结果
---|---|---
`App` | `GET /api/v1/app` | 无参数，返回 `app`，含 `id`、`chain`、`remaining_count`、`event_codes` 等
`Events` | `GET /api/v1/events` | 无参数，返回 `implemented_enabled_event_codes`。当前此接口仅返回 TRON 平台启用目录，六链应用实际选项请用 `app.event_codes`
`Addresses` | `GET /api/v1/addresses` | `limit` 取 1–100，首页游标为空。返回 `items`、`next_after_id`
`Address` | `GET /api/v1/addresses/{id}` | 传 `monitor_` 业务编号，返回 `monitor`
`CreateAddress` | `POST /api/v1/addresses` | 传创建对象，201 返回 `monitor`
`UpdateAddress` | `PATCH /api/v1/addresses/{id}` | 传编号及修改对象，返回新版本 `monitor`
`DeleteAddress` | `DELETE /api/v1/addresses/{id}` | 传编号及删除对象，返回 `monitor` 删除结果

## 4. 新增、分页、暂停与删除

下面是**会写入并删除地址**的流程示例，只在专用测试应用中使用。以下函数接收客户端、上下文和两个字符串参数。 使用前先填所选链的真实测试地址，并选择生效高度。SDK 不查询链头。仅需长期监控时，在创建成功后保存 `monitor.id` 和 `rule_version`，省略暂停和删除部分。

```go
func example(ctx context.Context, client *tf.Client, address, height string) error {
    if _, err := client.Events(ctx); err != nil { return err }
    page, err := client.Addresses(ctx, 25, "")
    if err != nil { return err }
    if next, ok := page["next_after_id"].(string); ok && next != "" {
        if _, err := client.Addresses(ctx, 25, next); err != nil { return err }
    }
    basis := tf.Data{"height": height}
    created, err := client.CreateAddress(ctx, tf.Data{"address": address, "effective_basis": basis, "custom_reference": "客户-42"})
    if err != nil { return err }
    key := created["monitor"].(tf.Data)["id"].(string)
    detail, err := client.Address(ctx, key)
    if err != nil { return err }
    paused, err := client.UpdateAddress(ctx, key, tf.Data{
        "rule_version": detail["monitor"].(tf.Data)["rule_version"],
        "own_state": "paused", "effective_basis": basis,
    })
    if err != nil { return err }
    _, err = client.DeleteAddress(ctx, key, tf.Data{
        "rule_version": paused["monitor"].(tf.Data)["rule_version"], "effective_basis": basis,
    })
    return err
}
```

- 列表续页时将上一页 `next_after_id` 原样传入，直到值为 null。不要传内部数字主键。
- 新增必填 `address` 和 `effective_basis`。BTC、TRON、TON 请使用主网地址，SOL 使用解码为 32 字节的 Base58 公钥。ETH/BSC 使用 0x 加 40 位十六进制，混合大小写需符合 EIP-55。
- 所有写操作均需 `effective_basis`，只含 `height`。它是非负十进制字符串，除 0 外不可有前导零。SOL 使用槽位，TON 使用主链高度。修改时高度不能倒退。新增不会自动回放历史交易。
- `rule_mode` 默认 `inherit`，继承应用事件。指定 `custom` 时传入 `event_codes` 及 `event_options`。例如 ETH 应用已开启 USDT 转入时，可以在创建参数中加入以下字段，金额门槛按最小单位传字符串。

```json
{
  "rule_mode": "custom",
  "event_codes": ["ethereum.usdt.income"],
  "event_options": {"ethereum.usdt.income": {"min_amount_units": "1000000"}}
}
```

- `custom_reference` 可传不超过 512 字符的业务标记。到期时间 `expires_at` 使用未来 UTC 毫秒时间，如 `2030-01-01T00:00:00.000Z`，传 null 清除。
- 修改需要最新字符串 `rule_version` 和至少一个变更字段。暂停用 `own_state=paused`，恢复用 `active`。删除只带版本和生效高度。当前同应用删除后不能重新添加同一地址，需要恢复时请使用暂停。

## 5. 接收 Webhook

把下面的验签代码放入商户的 HTTP POST 处理器。`headers` 使用 `r.Header`，先用 `io.ReadAll(r.Body)` 获取 `body` 并处理读取错误。以下片段放在返回 `error` 的函数中。 不要先把 JSON 解析再序列化。网关或框架应拒绝重复的签名头。

```go
batch, err := tf.VerifyWebhook(os.Getenv("TF_WEBHOOK_KEY_ID"), os.Getenv("TF_WEBHOOK_SECRET"), headers, body)
if err != nil { return err }
_ = batch // 按 notification_id 入库去重
```

验签使用独立的 Webhook 凭证。SDK 检查 Key ID、时间戳与本机相差不超过 300 秒、nonce、HMAC 和批次编号。请同步服务器时钟。验签失败或正文无效时拒绝请求，切勿执行业务。

1. 核对 `batch.app_id` 与本地应用一致。批次的 `request_id` 用于跟踪一次投递。
2. 遍历 `notifications`，按应用和 `notification_id` 建唯一约束。写入通知与业务变更应使用同一事务，重复事件跳过。同笔交易可能同时有转入和转出，不能只用交易哈希去重。
3. 批次全部可靠落库或写入持久队列后返回 HTTP 204。暂时无法保存时返回 5xx。SDK 不保存 nonce 或业务去重记录。

## 6. 排错

使用 `var e *tf.APIError` 和 `errors.As(err, &e)` 读取 `e.Status`、`e.Message`。保留 `ctx` 取消和超时错误。 请求超时设置为 10 秒，SDK 不自动重试写操作。遇到超时先查询是否已经生效。

状态 | 检查项
---|---
401 | 应用与商户状态、出口 IP 白名单、API 密钥是否匹配、服务器时钟
404 | 地址编号和所属应用是否一致，地址是否已删除
409 | 地址重复、地址名额不足或版本冲突。版本冲突时先查详情
422 | 核对地址校验码、所属链、生效高度字符串、事件和版本
429 | 降低请求频率，重试时重新调用 SDK 生成新签名
5xx | 保存错误时间及状态码，稍后核实写入结果。不要记录密钥

## 7. 本地自测

测试工具需要 Python 3.10+ 和当前语言运行环境。进入本目录执行下列命令，Windows 可把 `python` 换成 `py -3`。工具使用本机回环地址、临时密钥和合成数据，不需要商户账号。

```bash
python tests/mock.py go test -count=1 ./...
```

看到 `PASS` 即通过。覆盖七个接口、第二页游标、404、随机 nonce、原始正文签名、Webhook 正常及篡改验证。更多事件对象和签名样例见 [接口手册](API.md)。

## 按交易类型筛选

商户后台先在应用的事件设置中勾选允许的交易类型和事件。OpenAPI 管理地址规则，不能借此放宽应用限制。继承应用时省略 `event_codes` 和 `event_options`。

创建或更新地址时，使用 `rule_mode: custom`，传入完整的 `event_codes` 和生效高度，更新时还需当前 `rule_version`。以下代码在已有请求参数中设置只收普通交易，保留其他事件参数。其中 options 是已有的可写事件参数映射。

```go
options["transaction_types"] = []string{tf.TransactionNormal}
data["event_options"] = options
```

仅收内部交易时改用 `tf.TransactionInternal`。两种都收可省略该字段，或同时传两个值。不要传空数组或 `mixed`。

验签后逐条读取 `notifications[].transaction_type`。同笔 TON 交易可同时有普通 NFT 转移或上架拍卖和内部 GRAM 转账，只选普通交易仍能收到已订阅的 NFT 事件。按 `notification_id` 去重。详见 [接口手册](API.md)。

## 地址有效期、最低收款与回调美元估值

过期时间与最低收款金额仅在地址设置。下例继承应用的事件选择，对该地址单独启用 0.10 USD 收款门槛，并在指定时间停止监控。创建时请补充地址和生效高度，修改时带上当前规则版本和生效高度。

~~~json
{
  "rule_mode": "inherit",
  "expires_at": "2030-01-01T00:00:00.000Z",
  "event_options": {"min_income_usd": "0.10"}
}
~~~

- `expires_at` 使用未来 UTC 毫秒时间，传 `null` 清除有效期。创建时省略表示长期监控。
- `event_options.min_income_usd` 使用非负十进制字符串，整数最多 12 位，小数最多 8 位。创建时省略或设为 `"0"` 表示不限。修改时省略整个 `event_options` 保留原门槛。传入该对象会替换选项，请一并提交要保留的条件。
- 自定义事件用 `custom`，同时提供 `event_codes`，美元门槛与 `transaction_types` 并列放入 `event_options`。只有可估值的收款严格低于门槛时才过滤。等于门槛仍通知。转出、授权、冻结、NFT 和资源操作不受美元门槛影响。过期后该地址停止接收所有新事件。
- 验签通过后逐条读取 `notifications[].event.amount_usd`，例如 `"0.123456"`。这是交易原币数量乘以匹配时美元单价，使用十进制字符串，最多 36 位小数。Core 每分钟刷新，行情中断时沿用最后有效报价。无报价或不适用时为 `null`，历史通知可能缺少字段。首次无估值时保留通知。估值仅供筛选和展示，入账以原币最小单位为准。

完整调用与验签断言见 [client_test.go](client_test.go)。
