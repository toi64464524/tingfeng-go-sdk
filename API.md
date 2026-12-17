# 听风 OpenAPI 与 Webhook 接入手册

**适用版本** v1.0.0 · 正式入口为 `https://tingfeng-api.te-dd.com`。示例中写入、修改和删除地址的请求会改变应用配置。以下路径相对于该域名，所有请求均使用 HTTPS。本文面向商户服务端。

[快速接入](#1-从获取密钥到收到第一条通知) · [签名](#2-签名请求) · [接口参数](#3-七个已实现接口) · [回调验签](#4-webhook-批次通知和链上事件) · [事件字典](#5-六链完整事件码) · [错误与重试](#6-错误与重试)

**选择 SDK**　[PHP](https://github.com/toi64464524/tingfeng-php-sdk#readme) · [Go](https://github.com/toi64464524/tingfeng-go-sdk#readme) · [Python](https://github.com/toi64464524/tingfeng-py-sdk#readme) · [Node.js](https://github.com/toi64464524/tingfeng-nodejs-sdk#readme)

## 1. 从获取密钥到收到第一条通知

1. 在商户后台创建指定链的应用，配置事件、API 来源 IP、回调地址和两套密钥。请求 OpenAPI 用应用 API 密钥，接收 Webhook 用该应用的回调密钥。
2. 签名请求 `GET /api/v1/app`，记录 `data.app.id`、`chain`、`event_codes`。一个应用对应一条链；同一 EVM 地址要同时监控 ETH 和 BSC，分别使用两个应用。
3. 调用 `POST /api/v1/addresses`，保存返回的 `monitor_` 编号。默认从当前链头生效。创建地址不会主动触发历史交易回放。
4. 接收批次时先验签，再逐项处理 `notifications`，按 `notification_id` 去重。持久保存接收结果后返回成功。一次 HTTP 可以包含多条通知。

## 2. 签名请求

每个请求都带下列四个头，各出现一次。GET 和无正文 DELETE 按零字节正文签名，可省略 `Content-Type`。POST、PATCH 以及带正文的 DELETE 使用 `Content-Type: application/json`。

| 请求头 | 值 |
|---|---|
| X-Tingfeng-Key-Id | API 密钥编号，1–64 位字母、数字、下划线或连字符 |
| X-Tingfeng-Timestamp | 当前 Unix 秒，十进制字符串 |
| X-Tingfeng-Nonce | 每次请求重新生成的随机串，16–128 位，允许字母、数字、下划线、连字符 |
| X-Tingfeng-Signature | HMAC-SHA256 小写十六进制，64 位 |

以下 Python 示例可直接查询自己的应用。环境变量由调用方填写。签名串使用 LF 连接七段，末尾无换行。路径包括实际编码后的查询串，参数顺序、百分号编码和正文的每个字节都参与签名。

```python
import hashlib, hmac, json, os, secrets, time
from urllib.request import Request, urlopen

def call(method, target, data=None):
    key = os.environ["TINGFENG_API_KEY_ID"]
    secret = os.environ["TINGFENG_API_SECRET"].encode()
    body = b"" if data is None else json.dumps(data, ensure_ascii=False, separators=(",", ":")).encode()
    ts, nonce = str(int(time.time())), secrets.token_hex(16)
    text = "\n".join(["TINGFENG-API-V1", key, ts, nonce, method, target, hashlib.sha256(body).hexdigest()])
    headers = {"X-Tingfeng-Key-Id": key, "X-Tingfeng-Timestamp": ts, "X-Tingfeng-Nonce": nonce,
               "X-Tingfeng-Signature": hmac.new(secret, text.encode(), hashlib.sha256).hexdigest()}
    if data is not None:
        headers["Content-Type"] = "application/json"
    req = Request(os.environ["TINGFENG_BASE_URL"].rstrip("/") + target,
                  data=None if data is None else body, headers=headers, method=method)
    with urlopen(req, timeout=15) as response:
        return json.load(response)["data"]

print(call("GET", "/api/v1/app"))
```

测试部署当前允许时钟偏差 300 秒，每个来源 IP 每 60 秒最多 100 次鉴权尝试，正文上限 1,048,576 字节。上线环境按实际配置。首次联调还需确认出口 IP 已放行、凭证有效、商户和应用均已启用。重试请求应重新生成时间、nonce 和签名。

## 3. 七个已实现接口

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

调用 `GET /api/v1/events` 查询本应用所在链、平台当前启用且应用已选的事件码。

### 添加地址

向 `POST /api/v1/addresses` 发送以下 JSON。只需填写 `address`，链由签名密钥所属的应用决定。示例使用 ETH 应用，请替换为你的主网地址。

```json
{"address":"0x1111111111111111111111111111111111111111"}
```

返回 201 后保存 `data.monitor.id`。默认跟随应用监听、长期有效、没有最低收款限制。所有写操作从当前链头生效，系统自动读取高度，不回放历史交易。链头缺失或超过 30 秒未更新时返回 503，不写入地址。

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
| `event_options` | 可选对象。可以只传金额或交易类型，详见下例 | 金额不限、应用允许的全部交易类型 |
| `event_codes` | 从应用的 `event_codes` 选择，传不重复的字符串数组。空数组 `[]` 表示不监听任何事件 | 跟随应用 |
| `transaction_types` | 普通交易 `["normal"]`、内部交易 `["internal"]` 或两者，不能重复或为空 | 不额外限制 |
| `min_income_usd` | 非负十进制字符串，整数最多 12 位，小数最多 8 位。`"0"` 取消门槛 | 不限 |
| `custom_reference` | 最多 512 字符，原样带入通知。传 `null` 清除 | 无 |
| `expires_at` | 未来的 Unix **秒级整数**。示例对应 UTC 2030-01-01 00:00:00。传 `null` 或 `""` 表示永不过期，不要传毫秒 | 永不过期 |

**事件和筛选条件可以分别设置。** 只传 `address` 时，事件跟随应用，收款金额不限，交易类型跟随应用。只想限制金额，无需列出事件。

```json
{
  "address": "0x3333333333333333333333333333333333333333",
  "event_options": {"min_income_usd": "1"}
}
```

`event_options` 里也可放 `"transaction_types": ["normal"]`。选择嵌套对象或顶层简写中的一种。修改时省略两个字段会保留原设置，传 `"event_options": {}` 清除地址的所有额外筛选条件。

**应用决定监听上限。** 保存时，选择的事件或交易类型超出应用范围会返回 422。生效范围取应用和地址的交集。跟随应用的地址会自动纳入新增事件。自选地址只会恢复原先选过且应用重新开放的事件。应用关闭转出后，已有地址也不会再匹配新的转出，即使地址原来选过转出。已入队的通知可能仍会送达。

### 地址设置与实际监听范围

创建、修改、查询详情返回的 `data.monitor` 与列表的 `data.items[]` 都会显示以下字段。

| 字段 | 含义 |
|---|---|
| `event_codes` | 原来选的事件，`null` 表示跟随应用，`[]` 表示未选任何事件 |
| `event_options.transaction_types` | 原来选的交易类型，未设置时跟随应用 |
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

- 省略的字段保留原值。修改最低金额不会重置交易类型。更换事件时会移除已取消事件对应的原币门槛。
- 暂停传 `"own_state":"paused"`，恢复传 `"own_state":"active"`。恢复时受地址名额限制。
- 遇到版本冲突请重新读取、核对后再决定，SDK 不会自动覆盖。传 `"transaction_types": null` 恢复跟随应用的交易类型，保留最低收款金额。

### 删除地址

只需地址业务编号，默认不发送正文。请求仍需四个签名头。

```http
DELETE /api/v1/addresses/{id}
```

无正文时签名中的正文 SHA-256 为 `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`。不要用 `{}`、空格或换行代替零字节。若只允许删除指定版本，则发送 JSON 正文 `{"rule_version":"3"}` 并按实际字节签名。成功返回 `data.monitor.deleted=true` 和新版本。重复删除返回 404。同应用删除后不能重新创建相同地址，日后还需要监听请使用暂停。

### 兼容旧请求

旧版 UTC 毫秒格式的日期字符串仍可用。旧的嵌套对象 `event_options` 仍按整组替换，不可和顶层金额或交易类型混传。需要原币最小单位门槛时，可随选中的转入事件提交 `{"event_options":{"ethereum.usdt.income":{"min_amount_units":"1000000"}}}`，最小单位是最多 78 位的非负整数字符串。旧客户端传入的高度会被忽略。

### 查询与翻页

`app` 包含 `id, name, chain, config_version, remaining_count, quota_mode, quota_version, event_codes, event_options`。版本和剩余次数以字符串返回；剩余次数可为负。

`monitor` 包含地址编号 `id`、归属 `app_id/merchant_id`、`chain/network`、规范化地址 `normalized_address`、程序地址 `program_address`、展示地址 `display_address`、上述规则与状态字段，以及创建、更新时间。客户界面优先用 `display_address`；需要防止覆盖时保留 `rule_version`。

第一页请求 `/api/v1/addresses?limit=25`。默认 25、范围 1–100，按业务编号升序。将 `next_after_id` 原样作为下一页的 `after_id`，为 null 时结束。未传游标从第一页开始。列表排除已删除记录。

## 4. Webhook 批次、通知和链上事件

回调使用 HTTP POST。正文最外层含 `schema_version`（整数 1）、`app_id`、`request_id` 和 `notifications[]`。先按回调密钥验证原始字节，再解析 JSON。签名头与客户端调用的算法输入不同：

```python
def verify_callback(headers, raw_body, webhook_secret):
    ts = headers["X-Tingfeng-Timestamp"]
    nonce = headers["X-Tingfeng-Nonce"]
    signed = "\n".join(["v1", ts, nonce, hashlib.sha256(raw_body).hexdigest()]).encode()
    expected = "v1=" + hmac.new(webhook_secret, signed, hashlib.sha256).hexdigest()
    return hmac.compare_digest(expected, headers["X-Tingfeng-Signature"])
```

接收端用 `X-Tingfeng-Key-Id` 选回调密钥，并校验该密钥对应的 `app_id`、时间窗口及 `X-Tingfeng-Request-Id` 与正文一致。上例仅计算签名。业务去重可在同一事务内对 `(app_id, notification_id)` 建唯一约束并保存事件，持久化成功后返回 2xx。相同事件重投也应返回成功。不要用交易哈希去重：一笔兑换可产生多笔转移、授权或资源消费。

| notifications[] 字段              | 含义                                                         |
| ------------------------------- | ---------------------------------------------------------- |
| notification_id                 | 本条通知的幂等标识                                                  |
| monitor_id / matched_address    | 命中的监控编号和地址                                                 |
| transaction_type | `normal` 普通交易，`internal` 内部交易。逐条通知判断，历史通知可能缺少此字段。 |
| event_code / match_role         | 精确事件类型和匹配角色，例如 `bsc.usdt.approval_received`、`spender`      |
| direction                       | `incoming`、`outgoing` 或 null；授权方向读 event_code 和 match_role |
| rule_version / custom_reference | 命中时的地址规则版本和客户自定义标识                                         |
| created_at / event              | 通知生成时间与链上事件对象。计算链上到接收的时差应使用 event.block_time               |
|                                 |                                                            |

同笔交易中的每个操作单独分类。BTC 直接转账归为普通交易。ETH、BSC 和 TRON 根据内部调用轨迹或代币日志合约与入口合约的差异识别内部操作。Solana 根据内部指令识别。TON Fragment 匿名号码和匿名用户名的 NFT 转入、转出、上架拍卖属于普通交易。随附的 GRAM 资金转移、退款和手续费如产生通知，属于内部交易。普通钱包转账和文字备注不会仅因使用 TON 内部消息就归为内部交易。分类依据可用的链上数据，无法还原完整的合约调用关系。该字段不影响去重和计费。

TON 新增监控时，`display_address` 和 `matched_address` 保留提交时的 EQ/UQ 格式。原始地址默认用可弹回格式展示。比较地址请解码为工作链与账户哈希，避免把同一账户的不同格式认成不同地址。`event.from_address` 与 `event.to_address` 为链上事件的统一展示值。

| event 字段 | 类型与语义 |
|---|---|
| event_id / transaction_id / event_index | 字符串。依次为事件标识、链上交易标识、交易内定位符。授权双方可共享 event_id，但各有 notification_id |
| network / chain | `mainnet` 和链代码 |
| block_height / block_hash / block_time | 高度字符串、块哈希与链上时间 |
| from_address / to_address | 字符串或 null，含义取决于事件。如 BTC 多输入交易可能没有单一对方地址 |
| amount_usd | 折算美元金额，十进制字符串或 null，历史通知可能缺失 |
| amount_units / decimals / asset_code | 最小单位整数字符串、小数位数、资产代码；不适用时字段可为空。用十进制运算，例如 `"24900500000"`、6 表示 24,900.5 |
| event_data | 对应事件的扩展对象。依事件类型解析，容许增加字段 |

### 如何解析不同事件对象

| 对象 | 命中及扩展字段 |
|---|---|
| 原生币、代币转入／转出 | 分别匹配收款方、付款方。EVM 原生币可含 `event_data.transfer_kind`；代币日志可含 `contract`。同笔交易各条日志独立 |
| Bitcoin 收支 | 转入匹配输出，`event_data.vout_index` 是输出序号；转出匹配被花费的输入，读 `vin_index, prev_txid, prev_vout`。支出 1 BTC 并找零 0.7999 BTC 到原地址时，可收到支出 1 和收入 0.7999 两条 |
| USDT / USDC 授权 | `.approval` 匹配发起方 owner，`.approval_received` 匹配接受方 spender。from_address 为持有人，to_address 为被授权地址，amount_units 是本次授权额度，0 也有效。Solana 可另有 `event_data.delegate` |
| 冻结／解冻 | 匹配被操作地址，角色 subject。EVM/TRON 使用 `event_data.action` 的 blacklisted / unblacklisted；Solana 使用 frozen / thawed，并含 token_account、authority、mint。TON USDT 的 status、send_locked、receive_locked 表示钱包限制 |
| TRON 账户 | 激活匹配新账户，event_data.contract_type 标识合约操作；权限变化匹配 owner，event_data 含 owner、actives、witness，保留原权限结构 |
| TRON 资源代理／回收、质押／解押／提取 | event_data.contract_type 表示操作，适用时 resource 为 BANDWIDTH、ENERGY 等；抵押或返还的 TRX 金额读 amount_units。代理／回收可分别命中委托方和接收方 |
| TRON 资源消费 | 匹配主动发起地址。event_data.resource 为 ENERGY 或 BANDWIDTH；receipt_units、burned_sun 为数字字符串，后者表示燃烧的 SUN。同笔交易耗两种资源就有两条事件 |
| Solana 指令 | event_data 可含 program_id、mint、outer_index、inner_index、batch_index。区分主指令和内部指令；代币冻结匹配 token account 的持有人 |
| TON 原生币及 Jetton | 原生币事件码使用 gram，展示币为 TON。原生币可含 bounced、logical_time；USDT 可含 jetton_master、jetton_wallet、query_id、logical_time |
| TON Fragment | 收藏品的接收、转出或开始拍卖。event_data 含 collection_address、nft_item_address、nft_index、name、quantity、query_id、logical_time；拍卖含 action=auction_start。用 NFT 地址或索引标识物品 |

以下是 BSC 接受授权的单条通知示意（标识和地址缩写），位于批次的 notifications 数组中。

```json
{"notification_id":"<通知标识>","monitor_id":"monitor_<业务编号>","matched_address":"<被授权地址>","match_role":"spender","event_code":"bsc.usdt.approval_received","direction":null,"custom_reference":"customer-42","rule_version":"1","created_at":"2026-12-11T00:00:01.000Z","event":{"event_id":"<事件标识>","network":"mainnet","chain":"bsc","transaction_id":"<交易哈希>","event_index":"log:7","block_height":"12345678","block_hash":"<块哈希>","block_time":"2026-12-11T00:00:00.000Z","from_address":"<授权方>","to_address":"<被授权地址>","amount_units":"0","decimals":18,"asset_code":"bsc.usdt","event_data":{"contract":"<代币合约>"}}}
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

下表列出实现目录。平台开关和应用选择共同决定实际可订阅范围；金额精度以该笔回调为准。

### bitcoin

| 事件代码 | 通知含义 |
|---|---|
| `bitcoin.btc.income` | BTC转入 |
| `bitcoin.btc.expense` | BTC转出 |

### ethereum

| 事件代码 | 通知含义 |
|---|---|
| `ethereum.eth.income` | ETH转入 |
| `ethereum.eth.expense` | ETH转出 |
| `ethereum.usdt.approval` | USDT发起授权 |
| `ethereum.usdt.approval_received` | USDT接受授权 |
| `ethereum.usdt.freeze` | USDT权限 |
| `ethereum.usdt.income` | USDT转入 |
| `ethereum.usdt.expense` | USDT转出 |
| `ethereum.usdc.approval` | USDC发起授权 |
| `ethereum.usdc.approval_received` | USDC接受授权 |
| `ethereum.usdc.freeze` | USDC权限 |
| `ethereum.usdc.income` | USDC转入 |
| `ethereum.usdc.expense` | USDC转出 |

### tron

| 事件代码                          | 通知含义     |
| ----------------------------- | -------- |
| `tron.account.activate`       | 账户激活     |
| `tron.permission.update`      | 权限变化     |
| `tron.resource.delegate`      | 资源代理     |
| `tron.resource.reclaim`       | 资源回收     |
| `tron.resource.consume`       | 资源消费     |
| `tron.staking.stake`          | TRX质押    |
| `tron.staking.unstake`        | TRX解押    |
| `tron.staking.withdraw`       | TRX提取    |
| `tron.trx.income`             | TRX转入    |
| `tron.trx.expense`            | TRX转出    |
| `tron.usdt.approval`          | USDT发起授权 |
| `tron.usdt.approval_received` | USDT接受授权 |
| `tron.usdt.freeze`            | USDT权限   |
| `tron.usdt.income`            | USDT转入   |
| `tron.usdt.expense`           | USDT转出   |
| `tron.usdd.income`            | USDD转入   |
| `tron.usdd.expense`           | USDD转出   |

### solana

| 事件代码                            | 通知含义     |
| ------------------------------- | -------- |
| `solana.sol.income`             | SOL转入    |
| `solana.sol.expense`            | SOL转出    |
| `solana.usdt.approval`          | USDT发起授权 |
| `solana.usdt.approval_received` | USDT接受授权 |
| `solana.usdt.freeze`            | USDT权限   |
| `solana.usdt.income`            | USDT转入   |
| `solana.usdt.expense`           | USDT转出   |
| `solana.usdc.approval`          | USDC发起授权 |
| `solana.usdc.approval_received` | USDC接受授权 |
| `solana.usdc.freeze`            | USDC权限   |
| `solana.usdc.income`            | USDC转入   |
| `solana.usdc.expense`           | USDC转出   |

### bsc

| 事件代码 | 通知含义 |
|---|---|
| `bsc.bnb.income` | BNB转入 |
| `bsc.bnb.expense` | BNB转出 |
| `bsc.usdt.approval` | USDT发起授权 |
| `bsc.usdt.approval_received` | USDT接受授权 |
| `bsc.usdt.income` | USDT转入 |
| `bsc.usdt.expense` | USDT转出 |
| `bsc.usdc.approval` | USDC发起授权 |
| `bsc.usdc.approval_received` | USDC接受授权 |
| `bsc.usdc.income` | USDC转入 |
| `bsc.usdc.expense` | USDC转出 |

### ton

| 事件代码                                   | 通知含义        |
| -------------------------------------- | ----------- |
| `ton.gram.income`                      | GRAM（TON）转入 |
| `ton.gram.expense`                     | GRAM（TON）转出 |
| `ton.usdt.freeze`                      | USDT权限      |
| `ton.usdt.income`                      | USDT转入      |
| `ton.usdt.expense`                     | USDT转出      |
| `ton.anonymous_phone.income`           | 匿名手机号转入     |
| `ton.anonymous_phone.expense`          | 匿名手机号转出     |
| `ton.anonymous_phone.auction_start`    | 匿名手机号开始上架拍卖 |
| `ton.anonymous_username.income`        | 匿名用户名转入     |
| `ton.anonymous_username.expense`       | 匿名用户名转出     |
| `ton.anonymous_username.auction_start` | 匿名用户名开始上架拍卖 |

## 6. 错误与重试

失败返回 HTTP 状态码及 {"message":"原因"}。按状态码处理，避免依赖中文文案。

| HTTP      | 应对方式                                              |
| --------- | ------------------------------------------------- |
| 401 / 403 | 检查密钥、商户和应用启用状态、来源 IP、时间和 nonce，确认实际 URL 与签名目标完全相同 |
| 404       | 地址不存在或当前应用无权读取该编号                                 |
| 409       | 冲突。地址重复时查询现有记录；版本冲突时重新读取详情再修改。创建超时后先查列表确认是否已创建    |
| 413 / 422 | 缩小正文，或修正字段、事件、时间、版本后重新签名                     |
| 429       | 降低同一出口 IP 的请求频率，退避后用新 nonce 签名                    |
| 503       | 服务暂不可用。稍后重试；对结果未知的写请求先查询当前状态                      |

本版本没有按交易哈希拉取历史通知的公开接口。需要追踪一笔回调时，请同时保留 app_id、monitor_id、request_id、notification_id 和 transaction_id。

## 收款门槛与回调估值

只有能估值的收款严格低于门槛时才过滤，等于门槛仍通知。转出、授权、冻结、NFT 和资源操作不受该金额限制。地址过期后停止接收所有新事件。

验签后读取 `notifications[].event.amount_usd`。金额为十进制字符串，最多 36 位小数。报价每分钟刷新，中断时沿用上次有效价格。无报价或不适用时为 `null`，历史通知可能缺少字段。首次无报价时保留通知。入账以原币最小单位为准。

每条通知的 `transaction_type` 表示普通交易或内部交易。同一笔 TON 交易可同时包含普通 NFT 转移、上架拍卖和内部 GRAM 转账。按 `notification_id` 去重。
