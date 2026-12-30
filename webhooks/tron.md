# TRON · Webhook 通知示例

以下为独立的模拟回调正文。示例地址、编号和估值仅供解析测试。实际投递可合并多条通知，验签请使用收到的原始字节。

[返回事件目录](../API.md#tron)

## tron-account-activate

**账户激活**　`tron.account.activate`

同一个 `tron.account.activate` 覆盖两个方向。按每条通知的 `match_role` 判断，`direction` 仍为 `null`。

| match_role | 匹配地址 | 提示 | 激活费用 |
|---|---|---|---|
| `sender` | `event.from_address` | 发起激活 | `event.event_data.activation_fee_sun`，以 SUN 表示的十进制字符串 |
| `subject` | `event.to_address` | 被激活 | 不返回该字段 |

1 TRX = 1,000,000 SUN。激活费不包含转账金额及带宽燃烧费。费用无法可靠拆分时省略字段，缺失不代表零。带宽费见 `tron.resource.consume` 的 `burned_sun`。两端都匹配时，两条通知共享 `event.event_id`。

**如何核对付款方的实际支出**

以一笔向新地址转入 1 TRX 的普通交易为例。假设付款方已订阅下列三项且都满足通知条件，收到的金额按下表分别记账。

| 事件 | 读取位置 | 原始值（SUN） | 折合 TRX |
|---|---|---:|---:|
| 转账本金 `tron.trx.expense` | `event.amount_units` | `"1000000"` | 1 |
| 发起激活 `tron.account.activate` | `event.event_data.activation_fee_sun` | `"1000000"` | 1 |
| 带宽燃烧 `tron.resource.consume` | `event.event_data.burned_sun`，`resource` 为 `BANDWIDTH` | `"100000"` | 0.1 |

这笔交易的手续费合计 1.1 TRX，连同本金共支出 **2.1 TRX**。不要再加一次回执总手续费。新账户收到 1 TRX，激活费由发起方承担。上述金额仅为示例，请按实际字段值处理，勿将激活费固定为 1 TRX。

**兼容旧订阅**

TRON 仍有 17 个订阅项。已有激活订阅无需修改。若业务只处理新账户，请筛选 `match_role == "subject"`。同一激活事件的两条通知可能分批送达，按 `app_id` 和 `notification_id` 去重。显式创建账户可以确认激活动作，但含多签或备注等额外费用时可能不返回激活费。普通转账仅在回执能可靠识别激活时才产生激活通知。

下面只展示同一笔激活的两个匹配结果，转账和资源消费另有独立事件。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "4cac78884ff40305725682a13d50aefe45ca2b95eb4451c42aff1fd42781c6c0",
  "notifications": [
    {
      "notification_id": "f24aa4a1f13d05c48cf8e66fc06e22a62b93fddb3a6b02ee1461efb1b8b96cff",
      "event_code": "tron.account.activate",
      "transaction_type": "normal",
      "monitor_id": "monitor_909002a2ef0f0ec96b93371ae8ec9c06",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "sender",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": null,
        "block_hash": "e9107e8d4f2bc1048905cb5cf3d1e170f69031c7683129f5f0df034e9f51f543",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": null,
        "event_data": {
          "contract_type": "TransferContract",
          "activation_fee_sun": "1000000"
        },
        "event_id": "b300d4a5b744dc8b25ab113b78257500e41639ace744659454b4a6f3cf392dc5",
        "event_index": "contract:0:activate",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
        "transaction_id": "3ec0ba19c99b61024c618d33522fecc72c31a8f08028bca05530500fcb7c8227"
      }
    },
    {
      "notification_id": "c389ed4b1ece03582f9fd0692681d2c9f71baeeef0bb080d4f5bd94fa85f8273",
      "event_code": "tron.account.activate",
      "transaction_type": "normal",
      "monitor_id": "monitor_4d8960a91ec6c95e1f682a7026ed3e3b",
      "matched_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
      "match_role": "subject",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": null,
        "block_hash": "e9107e8d4f2bc1048905cb5cf3d1e170f69031c7683129f5f0df034e9f51f543",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": null,
        "event_data": {
          "contract_type": "TransferContract"
        },
        "event_id": "b300d4a5b744dc8b25ab113b78257500e41639ace744659454b4a6f3cf392dc5",
        "event_index": "contract:0:activate",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
        "transaction_id": "3ec0ba19c99b61024c618d33522fecc72c31a8f08028bca05530500fcb7c8227"
      }
    }
  ]
}
```

## tron-permission-update

**权限变化**　`tron.permission.update`

按 `notification_id` 去重，按 `event.transaction_id` 关联交易。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "149924c24b568d76828669e4c7442b8bc0032e925317c485ca2ede33e443e86c",
  "notifications": [
    {
      "notification_id": "b0a1022dc44edbb533bf0c70bcd407775a9b50169916955e43914d229ba5a1e4",
      "event_code": "tron.permission.update",
      "transaction_type": "normal",
      "monitor_id": "monitor_c1286d14f21dd3c63c37058817f80216",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": null,
        "block_hash": "c23f6852bba78b5e7eb0527069b382197d7dc7751fac242353ff9d087bec3a27",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": null,
        "event_data": {
          "actives": [],
          "owner": {
            "keys": [
              {
                "address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
                "weight": 1
              }
            ],
            "threshold": 1
          },
          "witness": null
        },
        "event_id": "428a1c4406c6d9ec25442454593000dc5cd4d8c06327eae4cee14e88952df758",
        "event_index": "contract:0",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "36cc6abbd1e835e44968fc8aa06d6358276df36131f06b9a19a1fe514032ba3d"
      }
    }
  ]
}
```

## tron-resource-delegate-owner

**资源代理 · 委托方**　`tron.resource.delegate`

按 `notification_id` 去重，按 `event.transaction_id` 关联交易。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "5d13a7fc4ee167ee7b7c27fe2105cbfb6639fb8fb833cbb94ef03c16696f0403",
  "notifications": [
    {
      "notification_id": "9ea35dbe61ecb918d645bb438558f6baa94cc3543737a57eba48481a511e6477",
      "event_code": "tron.resource.delegate",
      "transaction_type": "normal",
      "monitor_id": "monitor_c1286d14f21dd3c63c37058817f80216",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "200",
        "amount_usd": null,
        "asset_code": "tron.trx",
        "block_hash": "3e437363595b9fd704e4776d7417c1408d54401a2db65469b08c4a484ddb206a",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "contract_type": "DelegateResourceContract",
          "resource": "ENERGY"
        },
        "event_id": "dc15997bae0d03af69609aeb5c3081cd8e88606056567c77be664523cbbe5f88",
        "event_index": "contract:0:delegate",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
        "transaction_id": "825c5a1534278f5181e8878f9ef72ee33d429dffc536ccce849770b804e35ec7"
      }
    }
  ]
}
```

## tron-resource-delegate-receiver

**资源代理 · 接收方**　`tron.resource.delegate`

按 `notification_id` 去重，按 `event.transaction_id` 关联交易。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "b9c4d4e2db16cfa9693f8f79c26b5f391c3298c194cd2a31dc432eafb0dc3cd9",
  "notifications": [
    {
      "notification_id": "824d7ace637b512ac0673add86d2c32456a07c5188739c85655e537bf340658c",
      "event_code": "tron.resource.delegate",
      "transaction_type": "normal",
      "monitor_id": "monitor_4d8960a91ec6c95e1f682a7026ed3e3b",
      "matched_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
      "match_role": "receiver",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "200",
        "amount_usd": null,
        "asset_code": "tron.trx",
        "block_hash": "396b0f1a891ab0131c41bd2e0c7d26f27b06ee28dab069f8647c10c383bc436f",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "contract_type": "DelegateResourceContract",
          "resource": "ENERGY"
        },
        "event_id": "fbfa780094c31140be3318e30a10b8e795a7ba4a67d5b34e26c1ced8fecda99c",
        "event_index": "contract:0:delegate",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
        "transaction_id": "9fb02671bb749615555da558a59a449e44c85dc2e177d1a405efb63684e52d80"
      }
    }
  ]
}
```

## tron-resource-reclaim-owner

**资源回收 · 委托方**　`tron.resource.reclaim`

按 `notification_id` 去重，按 `event.transaction_id` 关联交易。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "60930d9231c36013f254bbe46d94fc6a25bf1fee1e4702821d66fdcc31e55f14",
  "notifications": [
    {
      "notification_id": "7157a4797ff8914b6964eaeeb916c7629e6a084f6dca349dc2ef432416d9c791",
      "event_code": "tron.resource.reclaim",
      "transaction_type": "normal",
      "monitor_id": "monitor_c1286d14f21dd3c63c37058817f80216",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "200",
        "amount_usd": null,
        "asset_code": "tron.trx",
        "block_hash": "562b2cc65e66964de283ebcb1d2ef5a1daab8717ccc4eff2641cecd4291ef4ce",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "contract_type": "UnDelegateResourceContract",
          "resource": "BANDWIDTH"
        },
        "event_id": "e58068fc518a2850d57c4b7a65624bc7fdb78f7cce9135a586badea90d9640f9",
        "event_index": "contract:0:reclaim",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
        "transaction_id": "305dbf326087802e5f24da99ec98a08707272d07eba4e04be08930b249544430"
      }
    }
  ]
}
```

## tron-resource-reclaim-receiver

**资源回收 · 接收方**　`tron.resource.reclaim`

按 `notification_id` 去重，按 `event.transaction_id` 关联交易。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "72ddda7ea537af819b9f549d7254fb255154018d71d8d1e59fc90e6f6923a93c",
  "notifications": [
    {
      "notification_id": "6c52fb6532ab2fd7e31b233d668bb0250813bf82d6d9dc56583838008ff896ec",
      "event_code": "tron.resource.reclaim",
      "transaction_type": "normal",
      "monitor_id": "monitor_4d8960a91ec6c95e1f682a7026ed3e3b",
      "matched_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
      "match_role": "receiver",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "200",
        "amount_usd": null,
        "asset_code": "tron.trx",
        "block_hash": "e6423b7c959d6b7a128aa32b4969ebe19ffae8b22a3ad44d912e17e9f8610a59",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "contract_type": "UnDelegateResourceContract",
          "resource": "BANDWIDTH"
        },
        "event_id": "058f0c5bdc41d91cd2bf53410d403205be93b16d80450a568e480a866e37527c",
        "event_index": "contract:0:reclaim",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
        "transaction_id": "44f71473b0f63582956d20298db9a3a242713432c612811638b78ad30cf4eb11"
      }
    }
  ]
}
```

## tron-resource-consume-bandwidth

**资源消费 · 带宽**　`tron.resource.consume`

同一笔交易可能分别产生带宽和能量两条通知。以下是 `event_data` 的三种示例。数量和费用均为十进制字符串，请分别判断是否大于零。

| 情况 | event_data | 建议展示 |
| --- | --- | --- |
| 只列出资源数量 | `{"resource":"BANDWIDTH","receipt_units":"283","burned_sun":"0"}` | 资源数量：283 |
| 只列出燃烧费用 | `{"resource":"BANDWIDTH","receipt_units":"0","burned_sun":"342000"}` | 燃烧费用：0.342 TRX |
| 数量和费用都有 | `{"resource":"ENERGY","receipt_units":"130285","burned_sun":"3028500"}` | 资源数量：130285<br>燃烧费用：3.0285 TRX |

- 带宽数量取回执的 `net_usage`，缺失时返回 `"0"`。有 `net_fee` 时仍返回燃烧费用，不能仅凭数量为零忽略这条通知。
- 能量数量优先取 `energy_usage_total` 减去合约方承担的 `origin_energy_usage`，没有总量时取 `energy_usage`。总量可能已包含燃烧购买的能量，不能再次折算相加。仅凭两个正值无法判断自有能量消耗了多少。
- `burned_sun` 分别取带宽的 `net_fee` 或能量的 `energy_fee`，只对应本项资源。用十进制定点数除以 1,000,000 得到 TRX。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "4da83169656b57a90039d23f05096eaf4229a2bb25e273c3cbd399cf5167461d",
  "notifications": [
    {
      "notification_id": "c532ec0aca6c75bae53549e2d8454cb64c251eb662e27e0439ee535528170da3",
      "event_code": "tron.resource.consume",
      "transaction_type": "normal",
      "monitor_id": "monitor_c1286d14f21dd3c63c37058817f80216",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "sender",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": null,
        "block_hash": "efcd0de69396531d7eba7fe299ce6efa38c10327587cd5887bfd10a4c7bdb0d5",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": null,
        "event_data": {
          "burned_sun": "0",
          "receipt_units": "283",
          "resource": "BANDWIDTH"
        },
        "event_id": "c40974f2e51256391e65b93b01fc8a3655c9d8d34ec00e44fc86ce413b7eb277",
        "event_index": "receipt:resource:bandwidth",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "bd2e206e6aee905054be409abb9161a2242473c4df5c886f1c5a08caec207e4d"
      }
    }
  ]
}
```

## tron-resource-consume-energy

**资源消费 · 能量**　`tron.resource.consume`

能量与带宽分开发送。[查看资源数量、燃烧费用及三种展示示例](#tron-resource-consume-bandwidth)。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "63ed8ddf62f7e183c78aa2ab5668dbb73a9fb1c244ce781252ee36d799cbc1b2",
  "notifications": [
    {
      "notification_id": "6e4306898f0ac7fb9012936a78e0834c74e0903eab9a95d41bbfc1af4124076b",
      "event_code": "tron.resource.consume",
      "transaction_type": "normal",
      "monitor_id": "monitor_c1286d14f21dd3c63c37058817f80216",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "sender",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": null,
        "block_hash": "f90e3fa3a1534b17caaddc3a99c9a864ed3796ddf8cb91a7bc3864097fb6607a",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": null,
        "event_data": {
          "burned_sun": "0",
          "receipt_units": "40",
          "resource": "ENERGY"
        },
        "event_id": "5253cdb259eddc9dac726d5c9452620add50049edcc0b2b69d088e6beae1183c",
        "event_index": "receipt:resource:energy",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "121f8b3ab736a3f0b674cabfe290186f333c11900e857c9f30ba2d06769d825c"
      }
    }
  ]
}
```

## tron-staking-stake

**TRX质押**　`tron.staking.stake`

按 `notification_id` 去重，按 `event.transaction_id` 关联交易。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "c974fa6379a21ed53ec3bbf65e7ae455f94cb9b4382b53d4b7e9d59a2937f87e",
  "notifications": [
    {
      "notification_id": "f72409b79bc4c7bd22c3f17fa2fe0b77b4ff0c3374c12c45a18736fbfa8122df",
      "event_code": "tron.staking.stake",
      "transaction_type": "normal",
      "monitor_id": "monitor_c1286d14f21dd3c63c37058817f80216",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "300",
        "amount_usd": null,
        "asset_code": "tron.trx",
        "block_hash": "13ccd6355eb48755eca1a04b25e9f4efb7764f01ce532a606c5e4a04e62efab4",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "contract_type": "FreezeBalanceContract",
          "resource": "BANDWIDTH"
        },
        "event_id": "c780689051d0c57592c31b03b27d41f98e2ac127c985aa2b39e0b07b52561e70",
        "event_index": "contract:0:stake",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "a71906071f09f24b12eb8cb9f259905c9d7e4ce464c561ec913bcd3e4f85a9f5"
      }
    }
  ]
}
```

## tron-staking-unstake

**TRX解押**　`tron.staking.unstake`

按 `notification_id` 去重，按 `event.transaction_id` 关联交易。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "3b609f96e1e0e2ab1b0ab203134d43628d9f0414925cd81ef870fec156ca059e",
  "notifications": [
    {
      "notification_id": "13fe7763ece85dd75015d02e75e7c177282769fe67b2191e49a5824b1102dc16",
      "event_code": "tron.staking.unstake",
      "transaction_type": "normal",
      "monitor_id": "monitor_c1286d14f21dd3c63c37058817f80216",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "300",
        "amount_usd": null,
        "asset_code": "tron.trx",
        "block_hash": "db6981a15dc658a9f81a92c0dd2fa9cc4ed7c1de97c89129d457f2be43a6a0f7",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "contract_type": "UnfreezeBalanceContract",
          "resource": "BANDWIDTH"
        },
        "event_id": "c70733b457fb9344c9bd4328323f170027b0d94f21f4239b1888567243dd59a1",
        "event_index": "contract:0:unstake",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "353755996ca66be0c43aa2a7a82306635bdf399a87103989859c1f9fd567a7bf"
      }
    }
  ]
}
```

## tron-staking-withdraw

**TRX提取**　`tron.staking.withdraw`

已订阅 `tron.staking.withdraw` 的地址无需新增事件。交易类型和金额过滤条件仍然生效。两者均匹配操作账户（`match_role=owner`）。读取 `event.event_data.withdraw_type` 区分类型，金额取 `event.amount_units`，单位 SUN，除以 1,000,000 得到 TRX。不要使用浮点数处理原始金额。

| withdraw_type | 含义 | 原生合约 | 金额来源 |
|---|---|---|---|
| `principal` | 提取到期本金 | `WithdrawExpireUnfreezeContract`、`UnfreezeBalanceV2Contract`、`CancelAllUnfreezeV2Contract` | `withdraw_expire_amount` |
| `reward` | 领取投票奖励 | `WithdrawBalanceContract` | `withdraw_amount` |

只对成功且相应金额大于零的操作生成提取事件。旧版的本金回调可能缺少该字段，可按上述本金合约识别。其他未知值请保留原始事件。同一交易还可能有带宽消费或解押通知，请按 `notification_id` 去重，勿按交易哈希合并。

以下两个示例使用模拟标识。金额是十进制整数字符串，示例中的 `amount_usd: null` 表示没有美元估值。

### 提取本金示例（2,000,000 TRX）

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "6133c86a44df30c4760266223da78b7c053d580111b77fd337d6fd593292e6b8",
  "notifications": [
    {
      "notification_id": "2a2f75fa30c039db7cbd1efd787dd7667f17b03cce33f7e6af22f04c554d3ab6",
      "event_code": "tron.staking.withdraw",
      "transaction_type": "normal",
      "monitor_id": "monitor_c1286d14f21dd3c63c37058817f80216",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "2000000000000",
        "amount_usd": null,
        "asset_code": "tron.trx",
        "block_hash": "21c1aab66a36ce701525ebefab1812031bc5d2d8d321fb39b96ae4b982eda067",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "contract_type": "WithdrawExpireUnfreezeContract",
          "withdraw_type": "principal"
        },
        "event_id": "36a964eb047a0d68fd50ab51d23cf458c85540419cd52872b7ba04bcb84f8685",
        "event_index": "contract:0:withdraw",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "3f9c0005adc46d8c79e5222cb0a406896a9d609021b8b9ccbd4a32af55745479"
      }
    }
  ]
}
```

### 领取奖励示例（26,954.855371 TRX）

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "0d165febbfbc97b684ce404e55184c79815aa01ab93d2122dd658a1beea56c0a",
  "notifications": [
    {
      "notification_id": "2c07c80b346046e1c81943f0ae9c4e13659ba99eaabef99018f74278bdd66064",
      "event_code": "tron.staking.withdraw",
      "transaction_type": "normal",
      "monitor_id": "monitor_c1286d14f21dd3c63c37058817f80216",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "26954855371",
        "amount_usd": null,
        "asset_code": "tron.trx",
        "block_hash": "21c1aab66a36ce701525ebefab1812031bc5d2d8d321fb39b96ae4b982eda067",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "contract_type": "WithdrawBalanceContract",
          "withdraw_type": "reward"
        },
        "event_id": "3c65ad242f709212b165a35c78c8d1788845964e80465ec79e8c3afb38b3b009",
        "event_index": "contract:0:withdraw",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "b1e59d384e44403e6c3bdd4cae63eb2bbf6da22bab123083dcdf80ad2fc2f72c"
      }
    }
  ]
}
```

## tron-trx-income

**TRX转入**　`tron.trx.income`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "c5dea514ca10f51973e893274a074c2ea4616b9bbd4e8ff77fe1020708e8af9b",
  "notifications": [
    {
      "notification_id": "7d75feb162a709775d56511c4529c874715fb0b1b2db0b702fd23c9b9a69b6b9",
      "event_code": "tron.trx.income",
      "transaction_type": "normal",
      "monitor_id": "monitor_4d8960a91ec6c95e1f682a7026ed3e3b",
      "matched_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "500",
        "amount_usd": "0.0001",
        "asset_code": "tron.trx",
        "block_hash": "558e1de0b0933e75ec990c98bbb1b2f6b2258994a15e391d80003cc8ac277d34",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "transfer_kind": "TransferContract"
        },
        "event_id": "8fce4f3a39621f2635ace22a40695262b7b6244e0293059bd519ac7f83dd1753",
        "event_index": "contract:0",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
        "transaction_id": "a5a24e7c5f4dbc7dc4c1939624d5ef7e43eb7f906dd7b81ae9316b071edc27a4"
      }
    }
  ]
}
```

## tron-trx-expense

**TRX转出**　`tron.trx.expense`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "fad4044d11fa08161f2c73cde07af62014a7b38ce61bb37e91fd0c04c51c4c11",
  "notifications": [
    {
      "notification_id": "58c1668558089a7ed743883a82229d78e90cf397270761cea5e3b48291b96f21",
      "event_code": "tron.trx.expense",
      "transaction_type": "normal",
      "monitor_id": "monitor_c1286d14f21dd3c63c37058817f80216",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "500",
        "amount_usd": "0.0001",
        "asset_code": "tron.trx",
        "block_hash": "2b7b487e95b2d415798ca7f0fb7d454040af9eb3bd054b8e8880073e8ed9eb1d",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "transfer_kind": "TransferContract"
        },
        "event_id": "277a6a7338141f269dc53626ecc3fb2cfc8eeee8ecd004a4d3c8a4fbb876f4b6",
        "event_index": "contract:0",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
        "transaction_id": "5aef4f242b635b1054da8e8f948cd741802eec6b599c078c00edb5c20a63dac3"
      }
    }
  ]
}
```

## tron-usdt-approval

**USDT · 持有人**　`tron.usdt.approval`

[授权判定与 transferFrom 过滤规则](../API.md#approval-rules)

**发起授权 · approve**　额度设为 100 USDT。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "e1b098fb5f67029a60c0dc6dc73db64be2c378fdda98cc5ddb51f867a1cef248",
  "notifications": [
    {
      "notification_id": "f21f2b8238dffe2823e424126878b77f11b9873404f3a693662524336fffe9b3",
      "event_code": "tron.usdt.approval",
      "transaction_type": "normal",
      "monitor_id": "monitor_c1286d14f21dd3c63c37058817f80216",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "100000000",
        "amount_usd": null,
        "asset_code": "tron.usdt",
        "block_hash": "5549bb1d126fc9d3f7b0731499bd8e1b6ef4128fc4e6c80476ce26072d8a4a2f",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "contract": "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
          "action": "approve"
        },
        "event_id": "bd88cb367a34513a641032b6f9ccfa917cbc249a4e1c94079e97259d2852e709",
        "event_index": "log:0",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
        "transaction_id": "58193e844a76f0ff7efb7c134c89484db67cbe333ed6c4271268ba3dc5ff79df"
      }
    }
  ]
}
```

**撤销授权 · revoke**　额度设为 0 USDT。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "417df32e3d2fd3cd7615a2bc0e5e017b27e31dcbf9cf8006b0e39041c531f245",
  "notifications": [
    {
      "notification_id": "96825781aae9cbfbc178f6e72b8409fa6c980e77491369b6e3a69056496d6045",
      "event_code": "tron.usdt.approval",
      "transaction_type": "normal",
      "monitor_id": "monitor_c1286d14f21dd3c63c37058817f80216",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "0",
        "amount_usd": null,
        "asset_code": "tron.usdt",
        "block_hash": "5549bb1d126fc9d3f7b0731499bd8e1b6ef4128fc4e6c80476ce26072d8a4a2f",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "contract": "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
          "action": "revoke"
        },
        "event_id": "9b4c90c6b5ee4da84cb12319891656d69a42281687fb558e7097b1cd9d3918c8",
        "event_index": "log:0",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
        "transaction_id": "a255d760632a94a857e25ae6714bf00ff04a23225a4207ba87a00ecbaada9d76"
      }
    }
  ]
}
```

## tron-usdt-approval_received

**USDT · 被授权方**　`tron.usdt.approval_received`

[授权判定与 transferFrom 过滤规则](../API.md#approval-rules)

**接受授权 · approve**　额度设为 100 USDT。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "cf908282d9a213fc190ec52689c543a83e96d04dca68a157774a21bbdddb38c8",
  "notifications": [
    {
      "notification_id": "4904ae07ecc873c8d4adc1f0c1fa485b6658a7bff44728952e54c2c90b39b77c",
      "event_code": "tron.usdt.approval_received",
      "transaction_type": "normal",
      "monitor_id": "monitor_4d8960a91ec6c95e1f682a7026ed3e3b",
      "matched_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
      "match_role": "spender",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "100000000",
        "amount_usd": null,
        "asset_code": "tron.usdt",
        "block_hash": "5549bb1d126fc9d3f7b0731499bd8e1b6ef4128fc4e6c80476ce26072d8a4a2f",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "contract": "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
          "action": "approve"
        },
        "event_id": "bd88cb367a34513a641032b6f9ccfa917cbc249a4e1c94079e97259d2852e709",
        "event_index": "log:0",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
        "transaction_id": "58193e844a76f0ff7efb7c134c89484db67cbe333ed6c4271268ba3dc5ff79df"
      }
    }
  ]
}
```

**授权被撤销 · revoke**　额度设为 0 USDT。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "be2cf58e96e78fe6d32c359b78eb48f6a85a0da12c6eae3707a45b9a568519cb",
  "notifications": [
    {
      "notification_id": "939b66288f416dc686cd6998e7add460acf6c65a1e7f45930630ceb5ab29b725",
      "event_code": "tron.usdt.approval_received",
      "transaction_type": "normal",
      "monitor_id": "monitor_4d8960a91ec6c95e1f682a7026ed3e3b",
      "matched_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
      "match_role": "spender",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "0",
        "amount_usd": null,
        "asset_code": "tron.usdt",
        "block_hash": "5549bb1d126fc9d3f7b0731499bd8e1b6ef4128fc4e6c80476ce26072d8a4a2f",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "contract": "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
          "action": "revoke"
        },
        "event_id": "32333c050ba14da1cc933c7b301dcde73351a7f4a14fd34af2bed2138cf24c1e",
        "event_index": "log:0",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
        "transaction_id": "9dcaa9639791189d0314e7c4758c0e057340e57843b44f0a441b8bef907f8d0b"
      }
    }
  ]
}
```

## tron-usdt-freeze-lock

**USDT · 冻结**　`tron.usdt.freeze`

读取 `event.event_data.action`，本例为 `blacklisted`。`matched_address` 是受影响的地址。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "d5b9511c95a8eef1cef3fbcfd777262fd35c627275a01f474fa3580b309276a5",
  "notifications": [
    {
      "notification_id": "eafca1b48921f0a86738c1da39da958761700d2179a0d26fedf7b6ab4cc7fed1",
      "event_code": "tron.usdt.freeze",
      "transaction_type": "normal",
      "monitor_id": "monitor_c1286d14f21dd3c63c37058817f80216",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "subject",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "tron.usdt",
        "block_hash": "f1a4ba94df22de875ae40c4acdf04b15d50352ae78b62af11ebb1a9eac173372",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "action": "blacklisted",
          "contract": "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"
        },
        "event_id": "e9391712d134b0625dcbc3f3501cdf9ea93caa1d997f11020ff978fea73e16bf",
        "event_index": "log:0",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "97c9a6569a296a0f998308658390bf6100191243f9b77b5342fc0a8391edf36c"
      }
    }
  ]
}
```

## tron-usdt-freeze-unlock

**USDT · 解冻**　`tron.usdt.freeze`

读取 `event.event_data.action`，本例为 `unblacklisted`。`matched_address` 是受影响的地址。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "f2187abe612f7ed6ad57fd739ad3ae6e0aa5c83382968add3aa1ad7d87674bef",
  "notifications": [
    {
      "notification_id": "5f1e08360b853b8e8af35079bdab844e637dbfbf63b03ce2ee6f15735bf00606",
      "event_code": "tron.usdt.freeze",
      "transaction_type": "normal",
      "monitor_id": "monitor_c1286d14f21dd3c63c37058817f80216",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "subject",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "tron.usdt",
        "block_hash": "2bf1a7dfcd838323ca63586a0b8fe698ada346a4e8a37ae214cf7ecb9497aced",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "action": "unblacklisted",
          "contract": "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"
        },
        "event_id": "67280a9ac2169a1ce6e5c10e4d9ba2cb8b6ae631a8ee96956c974f6c8e0c0a74",
        "event_index": "log:0",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "5a91570839bd9b13a2f0e25bf7c455b6c3a7eece6ae76cf139c991c44808613a"
      }
    }
  ]
}
```

## tron-usdt-income

**USDT转入**　`tron.usdt.income`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "8106fb379ddc0bac13ddc4177473d7511beae72036ba46429f36fce2626257bb",
  "notifications": [
    {
      "notification_id": "00ca966d05f4ee4cb6fd152dae5c372e6736fb7062d3fc50613fb4bcf7ec6dd8",
      "event_code": "tron.usdt.income",
      "transaction_type": "normal",
      "monitor_id": "monitor_4d8960a91ec6c95e1f682a7026ed3e3b",
      "matched_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "100",
        "amount_usd": "0.0001",
        "asset_code": "tron.usdt",
        "block_hash": "e69a44638f3a2eb7208ca6b5ae98bb8c59aa78bc17334f38369f2414122d1fc9",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "contract": "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"
        },
        "event_id": "c223ae39b92d5b262622c814a7c346de1404c82862a0fb85870e851ec86775d6",
        "event_index": "log:0",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
        "transaction_id": "1b42b1ed8041c6fdf37940125e73aa527bc1e4684282b6730846575f4d0c4e10"
      }
    }
  ]
}
```

## tron-usdt-expense

**USDT转出**　`tron.usdt.expense`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "252183706c5559ae03781818391d7a74105335d024765d979a79cc38480c747d",
  "notifications": [
    {
      "notification_id": "56ae71d68e11fc588914dfc5b0f5f7ad74e229e326c4a9f6e5aecd228ab605fb",
      "event_code": "tron.usdt.expense",
      "transaction_type": "normal",
      "monitor_id": "monitor_c1286d14f21dd3c63c37058817f80216",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "100",
        "amount_usd": "0.0001",
        "asset_code": "tron.usdt",
        "block_hash": "1d66736dc4a68f531f4b97381761baf8e9a38b343d217a8f1819014eed234fac",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 6,
        "event_data": {
          "contract": "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"
        },
        "event_id": "3db537df1621f792f39844ae29143d4d277d2cf3521c3615cd01354103e0bcd9",
        "event_index": "log:0",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
        "transaction_id": "0e3f6493dd934d2b7c7ee7272996e7f14388a55a5187cb66137ab8069846997e"
      }
    }
  ]
}
```

## tron-usdd-income

**USDD转入**　`tron.usdd.income`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "ba2530240e813bdc92d4795ef3246c17792d4967a0a0a8666960b106c7acf636",
  "notifications": [
    {
      "notification_id": "6e1dde8334e5971ed1374676d329ea4d3bcb6ea1326ffd3e705fcccc15f952b1",
      "event_code": "tron.usdd.income",
      "transaction_type": "normal",
      "monitor_id": "monitor_4d8960a91ec6c95e1f682a7026ed3e3b",
      "matched_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "1000000000000000000",
        "amount_usd": "1",
        "asset_code": "tron.usdd",
        "block_hash": "70fbe0b1c6f6937d4f15a29a2bfc09cab7f247018400399eabced6f6c80f2910",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 18,
        "event_data": {
          "contract": "TXDk8mbtRbXeYuMNS83CfKPaYYT8XWv9Hz"
        },
        "event_id": "44144e82b45f98b0c4287b820e0a886db39cc72cf0f665fab3f04624d34f0234",
        "event_index": "log:0",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
        "transaction_id": "4f17d89b586c2e56eab773b91c5b7204c77cb1bff2352813a14f98492d89a84e"
      }
    }
  ]
}
```

## tron-usdd-expense

**USDD转出**　`tron.usdd.expense`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_5f8384e928dd06f8ced15fc1c86d989d",
  "request_id": "7343b45442963526c50b369a3e9c4683571ca4dfe32705252651b65628c47a02",
  "notifications": [
    {
      "notification_id": "c8c1eb86adecf834374e305277a3ebc8331c8ea5f0b75b277c157db499d64ebe",
      "event_code": "tron.usdd.expense",
      "transaction_type": "normal",
      "monitor_id": "monitor_c1286d14f21dd3c63c37058817f80216",
      "matched_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "1000000000000000000",
        "amount_usd": "1",
        "asset_code": "tron.usdd",
        "block_hash": "3e909667c3f27360560d7907ef429d49ea348ee9bc1f3a11b81dc6bd1ee65713",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "tron",
        "decimals": 18,
        "event_data": {
          "contract": "TXDk8mbtRbXeYuMNS83CfKPaYYT8XWv9Hz"
        },
        "event_id": "66eaab0e832c3212bb390cece483e3b3e26c54407d2d031b8d37014a856a82fa",
        "event_index": "log:0",
        "from_address": "TBXSw8fM4jpQkGc6zZjsVABFpVN7UvXPdV",
        "network": "mainnet",
        "to_address": "TD5gsCwxykWsLN9aPrq2TAfNjByuZKYp4E",
        "transaction_id": "9e0e6e6ce32361d70332df5d74d5c555133a49a52eaa8281e477e77751dbaa7b"
      }
    }
  ]
}
```
