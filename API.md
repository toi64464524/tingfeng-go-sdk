# 听风 OpenAPI 与 Webhook 接入手册

**v1.0.0**　服务地址 `https://tingfeng-api.te-dd.com`

[快速接入](#1-快速接入) · [请求签名](#2-请求签名) · [接口参数](#3-接口参数) · [批量操作](#批量操作) · [Webhook 验签](#4-webhook-验签与处理) · [事件字典](#5-六链完整事件码) · [错误与重试](#6-错误与重试)

使用 SDK 时，直接按对应语言的 README 安装并发起第一次请求。自行发送 HTTP 请求时，请先阅读第 2 节。

**选择 SDK**　[PHP](https://github.com/toi64464524/tingfeng-php-sdk#readme) · [Go](https://github.com/toi64464524/tingfeng-go-sdk#readme) · [Python](https://github.com/toi64464524/tingfeng-py-sdk#readme) · [Node.js](https://github.com/toi64464524/tingfeng-nodejs-sdk#readme)

## 1. 快速接入

在商户中心创建应用，选择链和事件，填写接收 Webhook 的 HTTPS 地址。平台开启 IP 白名单校验时，请先在应用里允许发起请求的服务器出口 IP。平台关闭校验时，应用的 IP 限制不生效，签名及防重放校验仍然有效。一个应用对应一条链。同一地址要同时监听 ETH 和 BSC，请分别使用两个应用。

| 使用场景 | 使用哪组凭证 | 用途 |
|---|---|---|
| 商户请求听风 | OpenAPI Key ID 和 Secret | 查询应用、添加和管理地址 |
| 听风向商户发送通知 | Webhook Key ID 和 Secret | 在接收端核验通知来源 |

Secret 只保存在服务端，不要放进请求头、前端代码或日志。

1. **验证连接**　调用 `GET /api/v1/app`，确认 `data.app.id` 和 `data.app.chain` 对应目标应用。
2. **添加地址**　调用 `POST /api/v1/addresses`。以下是 ETH 应用的最小请求正文，请替换成实际地址。

```json
{"address":"0x1111111111111111111111111111111111111111"}
```

3. **保存编号**　收到 HTTP 201 后，保存 `data.monitor.id`。修改、暂停和删除都使用这个 `monitor_` 编号。
4. **接收通知**　从当前链头开始监听。收到回调后先验签，遍历 `notifications`，按 `app_id` 和 `notification_id` 去重。整批可靠保存后返回 HTTP 204。

## 2. 请求签名

每个请求都带下列四个头，各出现一次。GET 和无正文 DELETE 按零字节正文签名，可省略 `Content-Type`。POST、PATCH 以及带正文的 DELETE 使用 `Content-Type: application/json`。

| 请求头 | 值 |
|---|---|
| X-Tingfeng-Key-Id | API 密钥编号，1–64 位字母、数字、下划线或连字符 |
| X-Tingfeng-Timestamp | 当前 Unix 秒，十进制字符串 |
| X-Tingfeng-Nonce | 每次请求重新生成的随机串，16–128 位，允许字母、数字、下划线、连字符 |
| X-Tingfeng-Signature | HMAC-SHA256 小写十六进制，64 位 |

### 生成 X-Tingfeng-Signature

1. 计算实际发送的正文的 SHA-256，转成小写十六进制。JSON 只序列化一次，签名和发送使用同一份字节。
2. 按下列顺序用 LF（`\n`）连接七行，最后一行末尾不加换行。路径从 `/api/v1/` 开始，保留查询串的原始顺序和编码，不含协议和域名。
3. 使用 OpenAPI Secret 对签名原文计算 HMAC-SHA256。将 64 位小写十六进制结果直接写入 `X-Tingfeng-Signature`，不加前缀。

```text
TINGFENG-API-V1
<Key ID>
<Unix 秒级时间戳>
<Nonce>
<大写 HTTP 方法>
<路径和查询串>
<正文 SHA-256>
```

### GET 和无正文 DELETE

**没有正文就对空字符串（0 字节）计算 SHA-256。** 七行仍然完整保留。下面是删除地址的签名原文示例，实际请求请替换编号、时间戳和随机串。

```text
TINGFENG-API-V1
api_demo
1797500000
abcdef1234567890
DELETE
/api/v1/addresses/monitor_demo
e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
```

最后一行是固定的空正文摘要。请求头仍要填写**对全部七行计算出的 HMAC**。发送 `{}`、`null`、空格或换行都会改变摘要。

**本地核对**　使用上面的七行原文和示例密钥 `demo-only`，应算出以下请求头。示例仅用于本地比对。

```http
X-Tingfeng-Key-Id: api_demo
X-Tingfeng-Timestamp: 1797500000
X-Tingfeng-Nonce: abcdef1234567890
X-Tingfeng-Signature: f9735743114adcb3408426ec34200406d6f28e9739d761fe118462602c6c2ce7
```

### Python 示例 · 查询当前应用

设置环境变量 `TF_API_KEY_ID` 和 `TF_API_SECRET` 后运行。以下示例只查询应用，不修改地址。

```python
import hashlib, hmac, json, os, secrets, time
from urllib.request import Request, urlopen

def call(method, target, data=None):
    key = os.environ["TF_API_KEY_ID"]
    secret = os.environ["TF_API_SECRET"].encode()
    body = b"" if data is None else json.dumps(data, ensure_ascii=False, separators=(",", ":")).encode()
    ts, nonce = str(int(time.time())), secrets.token_hex(16)
    text = "\n".join(["TINGFENG-API-V1", key, ts, nonce, method, target, hashlib.sha256(body).hexdigest()])
    headers = {"X-Tingfeng-Key-Id": key, "X-Tingfeng-Timestamp": ts, "X-Tingfeng-Nonce": nonce,
               "X-Tingfeng-Signature": hmac.new(secret, text.encode(), hashlib.sha256).hexdigest()}
    if data is not None:
        headers["Content-Type"] = "application/json"
    req = Request("https://tingfeng-api.te-dd.com" + target,
                  data=None if data is None else body, headers=headers, method=method)
    with urlopen(req, timeout=15) as response:
        return json.load(response)["data"]

print(call("GET", "/api/v1/app"))
```

每次重试都要重新生成时间戳、随机串和签名。写请求超时时，先查询当前状态，确认是否已经生效。

## 3. 接口参数

请求路径中的 `{id}` 一律用该应用返回的地址业务编号。应用身份由密钥确定。成功响应统一包在 `data` 中，下表列出该对象的内容。

| 方法及路径                         | 请求参数                                                    | 成功响应                                                |
| ----------------------------- | ------------------------------------------------------- | --------------------------------------------------- |
| GET /api/v1/app               | 无                                                       | 200，`app` 对象                                        |
| GET /api/v1/events            | 无                                                       | 200，`implemented_enabled_event_codes: string[]`     |
| GET /api/v1/addresses         | 查询串 `limit`、`after_id` 均可选                              | 200，`items: Monitor[]`、`next_after_id: string或null` |
| POST /api/v1/addresses        | JSON，必填 `address`，其余见下表               | 201，`monitor` 对象                                    |
| GET /api/v1/addresses/{id}    | 路径 `id`                                                 | 200，`monitor` 对象                                    |
| PATCH /api/v1/addresses/{id}  | 路径 `id`；至少一个变更字段，`rule_version` 可选 | 200，更新后的 `monitor`                                  |
| DELETE /api/v1/addresses/{id} | 路径 `id`；默认无正文，可选传 `rule_version`         | 200，`monitor: {id, deleted: true, rule_version}`    |
| POST /api/v1/addresses/batch | `action` 和 `items` | 200，逐项结果，见[批量操作](#批量操作) |

调用 `GET /api/v1/events` 查询本应用所在链、平台当前启用且应用已选的事件码。

### 添加地址

向 `POST /api/v1/addresses` 发送以下 JSON。只需填写 `address`，链由签名密钥所属的应用决定。示例使用 ETH 应用，请替换为你的主网地址。

```json
{"address":"0x1111111111111111111111111111111111111111"}
```

返回 201 后保存 `data.monitor.id`。默认跟随应用监听、长期有效、没有最低收支限制。所有写操作从当前链头生效，系统自动读取高度，不回放历史交易。链头缺失或超过 30 秒未更新时返回 503，不写入地址。

地址最多 128 字节，创建后不能换链或改地址。ETH/BSC 使用 0x 加 40 位十六进制，混合大小写遵守 EIP-55。Solana 使用解码后 32 字节的 Base58 地址。BTC 使用主网地址，TRON 推荐 Base58，TON 可用主网友好地址或原始工作链与哈希。

### 只接收指定的收款

下面是另一种创建方式。假设应用已开启 ETH 链的 USDT 转入，只关注普通交易中估值至少 1 美元的转入，并关联商户自己的客户编号。

```json
{
  "address": "0x2222222222222222222222222222222222222222",
  "event_codes": ["ethereum.usdt.income"],
  "transaction_types": ["normal"],
  "min_income_usd": "1",
  "custom_reference": "customer-42",
  "expires_at": 1893456000
}
```

| 可选字段 | 怎么填 | 创建时省略 |
|---|---|---|
| `event_codes` | 从应用的 `event_codes` 选择，传不重复的字符串数组。空数组 `[]` 表示不监听任何事件 | 跟随应用 |
| `transaction_types` | 普通交易 `["normal"]`、内部交易 `["internal"]` 或两者，不能重复或为空 | 不额外限制 |
| `min_income_usd` | 最低收款。非负十进制字符串，整数最多 12 位，小数最多 8 位。`"0"` 取消门槛 | 不限 |
| `min_expense_usd` | 最低支出。非负十进制字符串，整数最多 12 位，小数最多 8 位。`"0"` 取消门槛 | 不限 |
| `custom_reference` | 最多 512 字符，原样带入通知。传 `null` 清除 | 无 |
| `expires_at` | 未来的 Unix **秒级整数**。示例对应 UTC 2030-01-01 00:00:00。传 `null` 或 `""` 表示永不过期，不要传毫秒 | 永不过期 |

**事件和筛选条件可以分别设置。** 只传 `address` 时，事件跟随应用，收款金额不限，交易类型跟随应用。只想限制金额，无需列出事件。

```json
{
  "address": "0x3333333333333333333333333333333333333333",
  "min_income_usd": "1"
}
```

修改时只传要改变的字段。传 `{"transaction_types":null,"min_income_usd":"0"}` 恢复跟随应用的交易类型并取消收款门槛，支出门槛不变，原有事件选择不变。

**一个应用能同时监控多少个地址？**

系统基础额度、管理员给该应用设置的额度、该应用最后一次成功购买套餐时的地址额度，三者取最大值，不累加。未设置或未购买的项不参与比较。自动续购成功也会更新套餐额度。例如系统给 10 个，管理员设 50 个，最近购买的套餐给 30 个，应用就能同时监控 50 个地址。

只统计该应用中已开启、未删除且未过期的地址。降级后，已开启的地址继续监控。若已用数量达到或超过上限，新增或恢复地址会返回 HTTP 409。请先腾出足够的名额或提高额度。批量请求要逐项检查 `status`，只重试失败项。地址名额和通知次数分别计算。

**应用决定可选的监听范围。** 保存时，选择的事件或交易类型超出应用范围会返回 422。生效范围取应用和地址的交集。跟随应用的地址会自动纳入新增事件。自选地址只会恢复原先选过且应用重新开放的事件。应用关闭转出后，已有地址也不会再匹配新的转出，即使地址原来选过转出。已入队的通知可能仍会送达。

### 收支门槛与回调估值

例如 PATCH 只传 `{"min_expense_usd":"2.50"}`，保留原有收款门槛。传 `{"min_expense_usd":"0"}` 取消支出限制。创建时省略任一方向表示该方向不限。

转入和转出分别判断，普通交易和内部交易都适用。只有未舍入的美元估值严格低于对应门槛才过滤，等于门槛仍通知。授权、冻结、NFT 和资源操作不受该金额限制。地址过期后停止接收所有新事件。

验签后读取 `notifications[].event.amount_usd`。金额为十进制字符串，最多 36 位小数。报价每分钟刷新，中断时沿用上次有效价格。无报价或不适用时为 `null`。首次无报价时保留通知。入账以原币最小单位为准。

每条通知的 `transaction_type` 表示普通交易或内部交易。同一笔 TON 交易可同时包含普通 NFT 转移、上架拍卖和内部 GRAM 转账。按 `notification_id` 去重。

### 地址设置与实际监听范围

创建、修改、查询详情返回的 `data.monitor` 与列表的 `data.items[]` 都会显示以下字段。

| 字段 | 含义 |
|---|---|
| `event_codes` | 原来选的事件，`null` 表示跟随应用，`[]` 表示未选任何事件 |
| `transaction_types` | 地址选定的交易类型，`null` 表示跟随应用 |
| `min_income_usd` | 地址最低收款美元金额，字符串 `"0"` 表示不限 |
| `min_expense_usd` | 地址最低支出美元金额，字符串 `"0"` 表示不限 |
| `effective_event_codes` | 按当前应用和地址规则取交集后的事件 |
| `effective_transaction_types` | 按当前应用和地址规则取交集后的交易类型 |

例如地址选择了转入和转出，后来应用只允许转入。此时原选择保留两项，实际范围只含转入。应用再次允许转出后，无需重新添加地址。以上两个交集只描述规则，暂停、过期、额度和平台开关仍会影响投递。

### 修改、暂停和恢复

直接调用 HTTP 和使用 SDK 均可省略 `rule_version`。更新时只传要改的字段，无需先查详情。以下示例暂停地址。

```http
PATCH /api/v1/addresses/{id}
Content-Type: application/json

{"own_state":"paused"}
```

示例省略签名头，实际请求仍需签名。恢复请传 `{"own_state":"active"}`。取消到期限制并恢复跟随应用的事件选择可传 `{"expires_at":null,"event_codes":null}`。

**何时需要版本号？** 服务端在事务内读取当前版本，成功修改或删除后递增。省略版本时，并发修改不同字段可分别保留，同一字段以后提交成功的值为准。若希望在他人改过后阻止提交，请使用打开编辑页时的 `data.monitor.rule_version`，例如 `{"rule_version":"3","own_state":"paused"}`。版本必须是正整数字符串，不能用 `null` 代替省略。版本不匹配返回 409，先重新读取并核对。

- 省略的字段保留原值。修改最低金额不会重置交易类型。
- 暂停传 `"own_state":"paused"`，恢复传 `"own_state":"active"`。恢复时受地址名额限制。
- 遇到版本冲突请重新读取、核对后再决定，SDK 不会自动覆盖。传 `"transaction_types": null` 恢复跟随应用的交易类型，保留最低收款和最低支出金额。

### 删除地址

只需地址业务编号，默认不发送正文。请求仍需四个签名头。

```http
DELETE /api/v1/addresses/{id}
```

无正文时签名中的正文 SHA-256 为 `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`。不要用 `{}`、空格或换行代替零字节。若只允许删除指定版本，则发送 JSON 正文 `{"rule_version":"3"}` 并按实际字节签名。成功返回 `data.monitor.deleted=true` 和新版本。重复删除返回 404。同应用删除后不能重新创建相同地址，日后还需要监听请使用暂停。

### 查询与翻页

`app` 包含 `id, name, chain, config_version, remaining_count, quota_mode, quota_version, event_codes, transaction_types`。版本和剩余次数以字符串返回；剩余次数可为负。

`monitor` 包含地址编号 `id`、归属 `app_id/merchant_id`、`chain/network`、规范化地址 `normalized_address`、程序地址 `program_address`、展示地址 `display_address`、上述规则与状态字段，以及创建、更新时间。客户界面优先用 `display_address`；需要防止覆盖时保留 `rule_version`。

第一页请求 `/api/v1/addresses?limit=25`。默认 25、范围 1–100，按业务编号升序。将 `next_after_id` 原样作为下一页的 `after_id`，为 null 时结束。未传游标从第一页开始。列表排除已删除记录。

### 批量操作

[批量添加](#批量添加) · [批量修改](#批量修改) · [批量删除](#批量删除) · [批量查询](#批量查询)

`POST /api/v1/addresses/batch` · `Content-Type: application/json`

每批只传一个 `action` 和一个 `items` 数组，对完整 JSON 签名一次。操作名无效、项数越界或验签失败时整批拒绝。批量删除同样使用 POST 并签名请求正文。

每个请求只操作同一应用的 **1–50 项**，按输入顺序独立执行。下面四个例子互相独立，使用前请将 `monitor_A`、`monitor_B` 换成创建时返回的监控编号。返回示例只展示相关字段。

**先检查 `failed`，再逐项读取 `results`。** `index` 从 0 开始，对应提交的列表位置。添加成功为 201，其他成功为 200。成功项含 `monitor`，失败项含 `message`。即使 HTTP 为 200，也可能只有部分成功。成功项会保留，请只重试需要处理的失败项。超时或遇到 503 时，先核对地址状态。

| 操作 | action | PHP / Node.js | Python | Go |
|---|---|---|---|---|
| [批量添加](#批量添加) | `create` | `batchCreateAddresses` | `batch_create_addresses` | `BatchCreateAddresses` |
| [批量修改](#批量修改) | `update` | `batchUpdateAddresses` | `batch_update_addresses` | `BatchUpdateAddresses` |
| [批量删除](#批量删除) | `delete` | `batchDeleteAddresses` | `batch_delete_addresses` | `BatchDeleteAddresses` |
| [批量查询](#批量查询) | `query` | `batchQueryAddresses` | `batch_query_addresses` | `BatchQueryAddresses` |

以下为 HTTP 响应。四个 SDK 的独立方法会自动填入 `action`，直接返回 `data` 内的对象。Go 还会返回 `error`。

#### 批量添加

每项只需提供链上地址。第二项额外设置最低收款 5 美元、最低支出 2.50 美元。请保存成功项返回的 `monitor.id`，后续操作使用该编号。

**请求正文**

```json
{
  "action": "create",
  "items": [
    {"address": "0x1111111111111111111111111111111111111111"},
    {"address": "0x2222222222222222222222222222222222222222", "min_income_usd": "5", "min_expense_usd": "2.50"}
  ]
}
```

**HTTP 200 返回示例**

```json
{
  "data": {
    "succeeded": 2,
    "failed": 0,
    "results": [
      {"index": 0, "status": 201, "monitor": {"id": "monitor_A", "rule_version": "1"}},
      {"index": 1, "status": 201, "monitor": {"id": "monitor_B", "rule_version": "1"}}
    ]
  }
}
```

#### 批量修改

每项传 `id` 和至少一个修改字段。示例暂停 A，恢复 B 并将最低收款改为 1 美元、最低支出改为 2.50 美元。可为每项传 `rule_version` 防止覆盖并发修改。

**请求正文**

```json
{
  "action": "update",
  "items": [
    {"id": "monitor_A", "own_state": "paused"},
    {"id": "monitor_B", "own_state": "active", "min_income_usd": "1", "min_expense_usd": "2.50"}
  ]
}
```

**HTTP 200 返回示例**

```json
{
  "data": {
    "succeeded": 2,
    "failed": 0,
    "results": [
      {"index": 0, "status": 200, "monitor": {"id": "monitor_A", "own_state": "paused", "rule_version": "2"}},
      {"index": 1, "status": 200, "monitor": {"id": "monitor_B", "own_state": "active", "rule_version": "3"}}
    ]
  }
}
```

#### 批量删除

**删除不可恢复。** 需要日后恢复时请用批量修改暂停。每项传 `id`，可选 `rule_version`。本例 A 已删除，B 未找到，请核对 B 的编号和所属应用，勿重复删除 A。

**请求正文**

```json
{
  "action": "delete",
  "items": [
    {"id": "monitor_A"},
    {"id": "monitor_B"}
  ]
}
```

**HTTP 200 返回示例**

```json
{
  "data": {
    "succeeded": 1,
    "failed": 1,
    "results": [
      {"index": 0, "status": 200, "monitor": {"id": "monitor_A", "deleted": true, "rule_version": "2"}},
      {"index": 1, "status": 404, "message": "监控地址不存在"}
    ]
  }
}
```

#### 批量查询

每项只传 `id`。返回地址详情，按 `index` 对应原列表。需要版本校验时，使用本次读到的 `rule_version`。

**请求正文**

```json
{
  "action": "query",
  "items": [
    {"id": "monitor_A"},
    {"id": "monitor_B"}
  ]
}
```

**HTTP 200 返回示例**

```json
{
  "data": {
    "succeeded": 2,
    "failed": 0,
    "results": [
      {"index": 0, "status": 200, "monitor": {"id": "monitor_A", "own_state": "active", "rule_version": "1", "display_address": "0x1111111111111111111111111111111111111111"}},
      {"index": 1, "status": 200, "monitor": {"id": "monitor_B", "own_state": "paused", "rule_version": "2", "display_address": "0x2222222222222222222222222222222222222222"}}
    ]
  }
}
```

## 4. Webhook 验签与处理

回调以 HTTP POST 发送。使用 SDK 时调用对应语言的验签方法。自行验签时，请保留收到的原始正文，验签前不要重新序列化 JSON。

| 检查项 | 商户请求 OpenAPI | 接收 Webhook |
|---|---|---|
| 密钥 | OpenAPI Secret | Webhook Secret |
| 签名原文 | 第 2 节的七行 | `v1`、时间戳、Nonce、正文 SHA-256 共四行，用 LF 连接 |
| 签名头 | 64 位小写十六进制 | `v1=` 加 64 位小写十六进制 |

以下函数只校验签名。`raw_body` 和 `webhook_secret` 均为字节串，`headers` 为请求头。缺少必要请求头时应拒绝请求。

```python
import hashlib, hmac

def verify_callback(headers, raw_body, webhook_secret):
    ts = headers["X-Tingfeng-Timestamp"]
    nonce = headers["X-Tingfeng-Nonce"]
    signed = "\n".join(["v1", ts, nonce, hashlib.sha256(raw_body).hexdigest()]).encode()
    expected = "v1=" + hmac.new(webhook_secret, signed, hashlib.sha256).hexdigest()
    return hmac.compare_digest(expected, headers["X-Tingfeng-Signature"])
```

### 接收与去重

1. 按 `X-Tingfeng-Key-Id` 查找 Webhook 密钥，检查时间戳是否在允许窗口内并验签。失败时拒绝请求，勿执行业务操作。
2. 验签通过后解析 JSON。根对象含 `schema_version`（整数 1）、`app_id`、`request_id` 和 `notifications` 数组。确认应用归属正确，且 `request_id` 与 `X-Tingfeng-Request-Id` 一致。
3. 遍历每条通知，使用 `(app_id, notification_id)` 作为唯一键。写入通知与业务变更应在同一事务内完成。**不要只按交易哈希去重**，一笔兑换可能同时产生转入、转出和授权。
4. 整批已保存或已进入持久队列后返回 HTTP 204。重复通知跳过处理并返回成功。暂时无法保存时返回 5xx。

### 通知字段

| notifications[] 字段              | 含义                                                         |
| ------------------------------- | ---------------------------------------------------------- |
| notification_id                 | 本条通知的幂等标识                                                  |
| monitor_id / matched_address    | 命中的监控编号和地址                                                 |
| transaction_type | `normal` 普通交易，`internal` 内部交易。逐条通知判断。 |
| event_code / match_role         | 精确事件类型和匹配角色，例如 `bsc.usdt.approval_received`、`spender`      |
| direction                       | `incoming`、`outgoing` 或 null；授权方向读 event_code 和 match_role |
| rule_version / custom_reference | 命中时的地址规则版本和客户自定义标识                                         |
| created_at / event              | 通知生成时间与链上事件对象。计算链上到接收的时差应使用 event.block_time               |

同笔交易中的每个操作单独分类。BTC 直接转账归为普通交易。ETH、BSC 和 TRON 根据内部调用轨迹或代币日志合约与入口合约的差异识别内部操作。Solana 根据内部指令识别。TON Fragment 匿名号码和匿名用户名的 NFT 转入、转出、上架拍卖属于普通交易。随附的 GRAM 资金转移、退款和手续费如产生通知，属于内部交易。普通钱包转账和文字备注不会仅因使用 TON 内部消息就归为内部交易。分类依据可用的链上数据，无法还原完整的合约调用关系。该字段不影响去重和计费。

TON 新增监控时，`display_address` 和 `matched_address` 保留提交时的 EQ/UQ 格式。原始地址默认用可弹回格式展示。比较地址请解码为工作链与账户哈希，避免把同一账户的不同格式认成不同地址。`event.from_address` 与 `event.to_address` 为链上事件的统一展示值。

| event 字段 | 类型与语义 |
|---|---|
| event_id / transaction_id / event_index | 字符串。依次为事件标识、链上交易标识、交易内定位符。授权双方可共享 event_id，但各有 notification_id |
| network / chain | `mainnet` 和链代码 |
| block_height / block_hash / block_time | 高度字符串、块哈希与链上时间 |
| from_address / to_address | 字符串或 null，含义取决于事件。如 BTC 多输入交易可能没有单一对方地址 |
| amount_usd | 折算美元金额，十进制字符串或 null |
| amount_units / decimals / asset_code | 最小单位整数字符串、小数位数、资产代码；不适用时字段可为空。用十进制运算，例如 `"24900500000"`、6 表示 24,900.5 |
| event_data | 对应事件的扩展对象。依事件类型解析，容许增加字段 |

### 如何解析不同事件对象

| 对象 | 命中及扩展字段 |
|---|---|
| 原生币、代币转入／转出 | 分别匹配收款方、付款方。EVM 原生币可含 `event_data.transfer_kind`；代币日志可含 `contract`。同笔交易各条日志独立 |
| Bitcoin 收支 | 转入匹配输出，`event_data.vout_index` 是输出序号；转出匹配被花费的输入，读 `vin_index, prev_txid, prev_vout`。支出 1 BTC 并找零 0.7999 BTC 到原地址时，可收到支出 1 和收入 0.7999 两条 |
| USDT / USDC 授权 | `.approval` 匹配发起方 owner，`.approval_received` 匹配接受方 spender。from_address 为持有人，to_address 为被授权地址，ETH、BSC、TRON 通过 [action 区分授权与撤销](#approval-rules)。Solana 可另有 `event_data.delegate` |
| 冻结／解冻 | 匹配被操作地址，角色 subject。EVM/TRON 使用 `event_data.action` 的 blacklisted / unblacklisted；Solana 使用 frozen / thawed，并含 token_account、authority、mint。TON USDT 的 status、send_locked、receive_locked 表示钱包限制 |
| TRON 账户 | 激活按 `match_role` 区分 `sender`（发起方）和 `subject`（新账户）。仅发起方可能返回 `event.event_data.activation_fee_sun`，缺失代表金额未知。[查看费用拆分和双向回调](webhooks/tron.md#tron-account-activate)。`event_data.contract_type` 标识合约操作。权限变化匹配 owner，event_data 含 owner、actives、witness，保留原权限结构 |
| TRON 资源代理／回收、质押／解押／提取 | event_data.contract_type 表示操作，适用时 resource 为 BANDWIDTH、ENERGY 等；抵押或返还的 TRX 金额读 amount_units。代理／回收可分别命中委托方和接收方 |
| TRON 资源消费 | 同笔交易的带宽与能量分别通知。`receipt_units` 为回执资源数量，`burned_sun` 为该资源燃烧的 SUN，均为十进制字符串。数量为 `"0"` 仍可能产生费用，能量总数可能已含燃烧部分。[三种示例及字段说明](webhooks/tron.md#tron-resource-consume-bandwidth) |
| Solana 指令 | event_data 可含 program_id、mint、outer_index、inner_index、batch_index。区分主指令和内部指令；代币冻结匹配 token account 的持有人 |
| TON 原生币及 Jetton | 原生币事件码使用 gram，展示币为 TON。原生币可含 bounced、logical_time；USDT 可含 jetton_master、jetton_wallet、query_id、logical_time |
| TON Fragment | 收藏品的接收、转出或开始拍卖。event_data 含 collection_address、nft_item_address、nft_index、name、quantity、query_id、logical_time；拍卖含 action=auction_start。用 NFT 地址或索引标识物品 |

### Webhook 完整批次示例

<a id="approval-rules"></a>
### 如何区分授权、撤销与代扣

适用于 Ethereum 和 BSC 的 USDT、USDC，以及 TRON 的 USDT。原有订阅事件码不变。先用 `event_code` 和 `match_role` 判断监听哪一方，再读 `event.event_data.action`。两种动作的 `direction` 都是 null。

| 事件码后缀 | 监听角色 | `approve`（正额度） | `revoke`（零额度） |
|---|---|---|---|
| `.approval` | `owner`，对应 `event.from_address` | 发起授权 | 撤销授权 |
| `.approval_received` | `spender`，对应 `event.to_address` | 接受授权 | 授权被撤销 |

`event.amount_units` 是本次设置的额度，以最小单位的十进制字符串返回。按 `decimals` 换算，避免浮点数精度损失。授权本身不计入收支。显式设置为零即归类为撤销，不保证此前有非零额度。历史回调若缺少 `action`，保留为未知，不能凭零值判定主动撤销。双方都匹配时分别处理各自的 `notification_id`。

**哪些 Approval 日志会被过滤？**

- 交易必须成功。成功的 `approve(spender, value)` 或可识别的 EIP-2612 `permit(owner, spender, value, …)` 必须与日志的代币合约、持有人、被授权方、额度完全一致。一次调用最多匹配一条日志。
- Ethereum 和 BSC 也检查成功调用路径中的内部 `CALL`。合约钱包调用 approve 时，持有人是调用代币合约的钱包。permit 的持有人取自参数，提交交易的人可以是代付者。TRON 只核对顶层 `TriggerSmartContract`，不根据缺少调用参数的内部记录推断授权。
- 例如代扣前额度为 100，`transferFrom` 划走 100 后合约附带 `Approval(owner, spender, 0)`。该日志不产生授权或撤销通知，也不单独扣次。剩余额度非零时同样过滤。符合监听条件的实际转账仍按收支处理。零金额代扣本身不产生收支通知。
- 同一交易还包含独立且匹配的显式授权调用时，仍处理该授权。不能因为出现 transferFrom 就丢弃整笔交易。

完整回调示例（每个链接均含授权与撤销两份 JSON）

| 链和币种 | 持有人 | 被授权方 |
|---|---|---|
| ETHEREUM USDT | [发起与撤销](webhooks/ethereum.md#ethereum-usdt-approval) | [接受与被撤销](webhooks/ethereum.md#ethereum-usdt-approval_received) |
| ETHEREUM USDC | [发起与撤销](webhooks/ethereum.md#ethereum-usdc-approval) | [接受与被撤销](webhooks/ethereum.md#ethereum-usdc-approval_received) |
| BSC USDT | [发起与撤销](webhooks/bsc.md#bsc-usdt-approval) | [接受与被撤销](webhooks/bsc.md#bsc-usdt-approval_received) |
| BSC USDC | [发起与撤销](webhooks/bsc.md#bsc-usdc-approval) | [接受与被撤销](webhooks/bsc.md#bsc-usdc-approval_received) |
| TRON USDT | [发起与撤销](webhooks/tron.md#tron-usdt-approval) | [接受与被撤销](webhooks/tron.md#tron-usdt-approval_received) |

以下是 BSC 被授权方收到的撤销通知，标识和地址已简写。事件码仍为 `bsc.usdt.approval_received`，动作是 `revoke`。

```json
{
  "schema_version": 1,
  "app_id": "app_demo",
  "request_id": "request_demo",
  "notifications": [
    {
      "notification_id": "<通知标识>",
      "monitor_id": "monitor_<业务编号>",
      "matched_address": "<被授权地址>",
      "match_role": "spender",
      "event_code": "bsc.usdt.approval_received",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-11T00:00:01.000Z",
      "event": {
        "event_id": "<事件标识>",
        "network": "mainnet",
        "chain": "bsc",
        "transaction_id": "<交易哈希>",
        "event_index": "log:7",
        "block_height": "12345678",
        "block_hash": "<块哈希>",
        "block_time": "2026-12-11T00:00:00.000Z",
        "from_address": "<授权方>",
        "to_address": "<被授权地址>",
        "amount_units": "0",
        "decimals": 18,
        "asset_code": "bsc.usdt",
        "event_data": {
          "contract": "<代币合约>",
          "action": "revoke"
        },
        "amount_usd": null
      },
      "transaction_type": "normal"
    }
  ]
}
```

### 事件扩展对象示例

以下均为示意值。表内 JSON 是 `event.event_data`，与上一节的公共字段一起读取。

| event_code            | event_data 示例                                                                                                                                                             | 接收端处理                                      |
| --------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------ |
| bitcoin.btc.expense   | `{"vin_index":0,"prev_txid":"<前一笔交易>","prev_vout":1}`                                                                                                                     | 从公共字段取支出聪数；定位被花费输出用 prev_txid 和 prev_vout  |
| bitcoin.btc.income    | `{"vout_index":2}`                                                                                                                                                        | 同一地址在同一笔交易有多个输出时逐项处理                       |
| tron.resource.consume | `{"resource":"ENERGY","receipt_units":"130285","burned_sun":"0"}`                                                                                                         | 能量消耗 130285；带宽会另发 resource 为 BANDWIDTH 的事件 |
| tron.staking.stake    | `{"contract_type":"FreezeBalanceV2Contract","resource":"ENERGY"}`                                                                                                         | 抵押数量从公共字段 amount_units 读取，单位 SUN           |
| ethereum.usdc.freeze  | `{"contract":"<USDC 合约>","action":"unblacklisted"}`                                                                                                                       | 对 matched_address 解除限制；没有转账金额              |
| solana.usdt.freeze    | `{"action":"frozen","program_id":"<SPL 程序>","mint":"<USDT mint>","token_account":"<代币账户>","authority":"<冻结权限地址>","outer_index":1,"inner_index":null}`                     | 区分受影响的代币账户、持有人和执行冻结的 authority             |
| ton.usdt.freeze       | `{"jetton_master":"<master>","jetton_wallet":"<wallet>","query_id":"0","logical_time":"123","action":"blacklisted","status":1,"send_locked":true,"receive_locked":false}` | 根据两个布尔值区分发送和接收限制                           |

## 5. 六链完整事件码

[BTC](#bitcoin) · [ETH](#ethereum) · [TRON](#tron) · [SOL](#solana) · [BSC](#bsc) · [TON](#ton)

下表提供 64 个事件码的 73 份独立回调样例。点击最后一列查看完整 JSON，均为模拟数据。平台开关和应用选择共同决定实际可订阅范围；金额精度以该笔回调为准。

### bitcoin

| 事件代码 | 通知含义 | 完整回调示例 |
|---|---|---|
| `bitcoin.btc.income` | BTC转入 | [查看 JSON](webhooks/bitcoin.md#bitcoin-btc-income) |
| `bitcoin.btc.expense` | BTC转出 | [查看 JSON](webhooks/bitcoin.md#bitcoin-btc-expense) |

### ethereum

| 事件代码 | 通知含义 | 完整回调示例 |
|---|---|---|
| `ethereum.eth.income` | ETH转入 | [查看 JSON](webhooks/ethereum.md#ethereum-eth-income) |
| `ethereum.eth.expense` | ETH转出 | [查看 JSON](webhooks/ethereum.md#ethereum-eth-expense) |
| `ethereum.usdt.approval` | USDT发起或撤销授权 | [查看 JSON](webhooks/ethereum.md#ethereum-usdt-approval) |
| `ethereum.usdt.approval_received` | USDT接受授权或授权被撤销 | [查看 JSON](webhooks/ethereum.md#ethereum-usdt-approval_received) |
| `ethereum.usdt.freeze` | USDT冻结／解冻 | [冻结](webhooks/ethereum.md#ethereum-usdt-freeze-lock) · [解冻](webhooks/ethereum.md#ethereum-usdt-freeze-unlock) |
| `ethereum.usdt.income` | USDT转入 | [查看 JSON](webhooks/ethereum.md#ethereum-usdt-income) |
| `ethereum.usdt.expense` | USDT转出 | [查看 JSON](webhooks/ethereum.md#ethereum-usdt-expense) |
| `ethereum.usdc.approval` | USDC发起或撤销授权 | [查看 JSON](webhooks/ethereum.md#ethereum-usdc-approval) |
| `ethereum.usdc.approval_received` | USDC接受授权或授权被撤销 | [查看 JSON](webhooks/ethereum.md#ethereum-usdc-approval_received) |
| `ethereum.usdc.freeze` | USDC冻结／解冻 | [冻结](webhooks/ethereum.md#ethereum-usdc-freeze-lock) · [解冻](webhooks/ethereum.md#ethereum-usdc-freeze-unlock) |
| `ethereum.usdc.income` | USDC转入 | [查看 JSON](webhooks/ethereum.md#ethereum-usdc-income) |
| `ethereum.usdc.expense` | USDC转出 | [查看 JSON](webhooks/ethereum.md#ethereum-usdc-expense) |

### tron

| 事件代码 | 通知含义 | 完整回调示例 |
|---|---|---|
| `tron.account.activate` | 账户激活（`match_role` 区分发起和被激活） | [查看 JSON](webhooks/tron.md#tron-account-activate) |
| `tron.permission.update` | 权限变化 | [查看 JSON](webhooks/tron.md#tron-permission-update) |
| `tron.resource.delegate` | 资源代理 | [委托方](webhooks/tron.md#tron-resource-delegate-owner) · [接收方](webhooks/tron.md#tron-resource-delegate-receiver) |
| `tron.resource.reclaim` | 资源回收 | [委托方](webhooks/tron.md#tron-resource-reclaim-owner) · [接收方](webhooks/tron.md#tron-resource-reclaim-receiver) |
| `tron.resource.consume` | 资源消费 | [带宽](webhooks/tron.md#tron-resource-consume-bandwidth) · [能量](webhooks/tron.md#tron-resource-consume-energy) |
| `tron.staking.stake` | TRX质押 | [查看 JSON](webhooks/tron.md#tron-staking-stake) |
| `tron.staking.unstake` | TRX解押 | [查看 JSON](webhooks/tron.md#tron-staking-unstake) |
| `tron.staking.withdraw` | TRX提取（本金或奖励，按 `event.event_data.withdraw_type` 区分） | [查看 JSON](webhooks/tron.md#tron-staking-withdraw) |
| `tron.trx.income` | TRX转入 | [查看 JSON](webhooks/tron.md#tron-trx-income) |
| `tron.trx.expense` | TRX转出 | [查看 JSON](webhooks/tron.md#tron-trx-expense) |
| `tron.usdt.approval` | USDT发起或撤销授权 | [查看 JSON](webhooks/tron.md#tron-usdt-approval) |
| `tron.usdt.approval_received` | USDT接受授权或授权被撤销 | [查看 JSON](webhooks/tron.md#tron-usdt-approval_received) |
| `tron.usdt.freeze` | USDT冻结／解冻 | [冻结](webhooks/tron.md#tron-usdt-freeze-lock) · [解冻](webhooks/tron.md#tron-usdt-freeze-unlock) |
| `tron.usdt.income` | USDT转入 | [查看 JSON](webhooks/tron.md#tron-usdt-income) |
| `tron.usdt.expense` | USDT转出 | [查看 JSON](webhooks/tron.md#tron-usdt-expense) |
| `tron.usdd.income` | USDD转入 | [查看 JSON](webhooks/tron.md#tron-usdd-income) |
| `tron.usdd.expense` | USDD转出 | [查看 JSON](webhooks/tron.md#tron-usdd-expense) |

### solana

| 事件代码 | 通知含义 | 完整回调示例 |
|---|---|---|
| `solana.sol.income` | SOL转入 | [查看 JSON](webhooks/solana.md#solana-sol-income) |
| `solana.sol.expense` | SOL转出 | [查看 JSON](webhooks/solana.md#solana-sol-expense) |
| `solana.usdt.approval` | USDT发起授权 | [查看 JSON](webhooks/solana.md#solana-usdt-approval) |
| `solana.usdt.approval_received` | USDT接受授权 | [查看 JSON](webhooks/solana.md#solana-usdt-approval_received) |
| `solana.usdt.freeze` | USDT冻结／解冻 | [冻结](webhooks/solana.md#solana-usdt-freeze-lock) · [解冻](webhooks/solana.md#solana-usdt-freeze-unlock) |
| `solana.usdt.income` | USDT转入 | [查看 JSON](webhooks/solana.md#solana-usdt-income) |
| `solana.usdt.expense` | USDT转出 | [查看 JSON](webhooks/solana.md#solana-usdt-expense) |
| `solana.usdc.approval` | USDC发起授权 | [查看 JSON](webhooks/solana.md#solana-usdc-approval) |
| `solana.usdc.approval_received` | USDC接受授权 | [查看 JSON](webhooks/solana.md#solana-usdc-approval_received) |
| `solana.usdc.freeze` | USDC冻结／解冻 | [冻结](webhooks/solana.md#solana-usdc-freeze-lock) · [解冻](webhooks/solana.md#solana-usdc-freeze-unlock) |
| `solana.usdc.income` | USDC转入 | [查看 JSON](webhooks/solana.md#solana-usdc-income) |
| `solana.usdc.expense` | USDC转出 | [查看 JSON](webhooks/solana.md#solana-usdc-expense) |

### bsc

| 事件代码 | 通知含义 | 完整回调示例 |
|---|---|---|
| `bsc.bnb.income` | BNB转入 | [查看 JSON](webhooks/bsc.md#bsc-bnb-income) |
| `bsc.bnb.expense` | BNB转出 | [查看 JSON](webhooks/bsc.md#bsc-bnb-expense) |
| `bsc.usdt.approval` | USDT发起或撤销授权 | [查看 JSON](webhooks/bsc.md#bsc-usdt-approval) |
| `bsc.usdt.approval_received` | USDT接受授权或授权被撤销 | [查看 JSON](webhooks/bsc.md#bsc-usdt-approval_received) |
| `bsc.usdt.income` | USDT转入 | [查看 JSON](webhooks/bsc.md#bsc-usdt-income) |
| `bsc.usdt.expense` | USDT转出 | [查看 JSON](webhooks/bsc.md#bsc-usdt-expense) |
| `bsc.usdc.approval` | USDC发起或撤销授权 | [查看 JSON](webhooks/bsc.md#bsc-usdc-approval) |
| `bsc.usdc.approval_received` | USDC接受授权或授权被撤销 | [查看 JSON](webhooks/bsc.md#bsc-usdc-approval_received) |
| `bsc.usdc.income` | USDC转入 | [查看 JSON](webhooks/bsc.md#bsc-usdc-income) |
| `bsc.usdc.expense` | USDC转出 | [查看 JSON](webhooks/bsc.md#bsc-usdc-expense) |

### ton

| 事件代码 | 通知含义 | 完整回调示例 |
|---|---|---|
| `ton.gram.income` | GRAM（TON）转入 | [查看 JSON](webhooks/ton.md#ton-gram-income) |
| `ton.gram.expense` | GRAM（TON）转出 | [查看 JSON](webhooks/ton.md#ton-gram-expense) |
| `ton.usdt.freeze` | USDT冻结／解冻 | [冻结](webhooks/ton.md#ton-usdt-freeze-lock) · [解冻](webhooks/ton.md#ton-usdt-freeze-unlock) |
| `ton.usdt.income` | USDT转入 | [查看 JSON](webhooks/ton.md#ton-usdt-income) |
| `ton.usdt.expense` | USDT转出 | [查看 JSON](webhooks/ton.md#ton-usdt-expense) |
| `ton.anonymous_phone.income` | 匿名手机号转入 | [查看 JSON](webhooks/ton.md#ton-anonymous_phone-income) |
| `ton.anonymous_phone.expense` | 匿名手机号转出 | [查看 JSON](webhooks/ton.md#ton-anonymous_phone-expense) |
| `ton.anonymous_phone.auction_start` | 匿名手机号开始上架拍卖 | [查看 JSON](webhooks/ton.md#ton-anonymous_phone-auction_start) |
| `ton.anonymous_username.income` | 匿名用户名转入 | [查看 JSON](webhooks/ton.md#ton-anonymous_username-income) |
| `ton.anonymous_username.expense` | 匿名用户名转出 | [查看 JSON](webhooks/ton.md#ton-anonymous_username-expense) |
| `ton.anonymous_username.auction_start` | 匿名用户名开始上架拍卖 | [查看 JSON](webhooks/ton.md#ton-anonymous_username-auction_start) |

## 6. 错误与重试

失败返回 HTTP 状态码及 `{"message":"原因"}`。按状态码处理，避免依赖中文文案。

| HTTP      | 应对方式                                              |
| --------- | ------------------------------------------------- |
| 401 / 403 | 检查密钥、商户和应用启用状态、来源 IP、时间和 nonce，确认实际 URL 与签名目标完全相同 |
| 404       | 地址不存在或当前应用无权读取该编号                                 |
| 409       | 冲突。额度不足时先释放地址名额或提高额度。地址重复时查询现有记录；版本冲突时重新读取详情再修改。创建超时后先查列表确认是否已创建    |
| 413 / 422 | 缩小正文，或修正字段、事件、时间、版本后重新签名                     |
| 429       | 降低同一出口 IP 的请求频率，退避后用新 nonce 签名                    |
| 503       | 服务暂不可用。稍后重试；对结果未知的写请求先查询当前状态                      |

需要追踪一笔回调时，请同时保留 app_id、monitor_id、request_id、notification_id 和 transaction_id。
