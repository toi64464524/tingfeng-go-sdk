# BSC · Webhook 通知示例

以下为独立的模拟回调正文。示例地址、编号和估值仅供解析测试。实际投递可合并多条通知，验签请使用收到的原始字节。

[返回事件目录](../API.md#bsc)

## bsc-bnb-income

**BNB转入**　`bsc.bnb.income`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_caa27462c6b21f8bce85cb9da4b7aeb9",
  "request_id": "88ffcfbd78d6c86d7f7d4eae22462bff4d03880d283879de1021b30ba7444940",
  "notifications": [
    {
      "notification_id": "3e6925c35a66b1be36d5578202249f3b56c17e73ca2eed8756d3b5951e68f89c",
      "event_code": "bsc.bnb.income",
      "transaction_type": "normal",
      "monitor_id": "monitor_8b1f83ef9bd2f45b89f0cfbccf03da97",
      "matched_address": "0x2222222222222222222222222222222222222222",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "1000000000000000000",
        "amount_usd": "600",
        "asset_code": "bsc.bnb",
        "block_hash": "0xb11070b470ba93c608d3a70db274edb9422ef21b4ee905db7fd4a8ea62569a6c",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "bsc",
        "decimals": 18,
        "event_data": {
          "transfer_kind": "external"
        },
        "event_id": "32adb3cd3b8e2603a1d0fee2ec9d5b6f57a464eb52e6a3e3a1c468f197a42463",
        "event_index": "tx:value",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0xa4ca9c5c19deb11cc997672e71151a253bbf65d2c6a5e7bf0194279b9b6e9b2a"
      }
    }
  ]
}
```

## bsc-bnb-expense

**BNB转出**　`bsc.bnb.expense`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_caa27462c6b21f8bce85cb9da4b7aeb9",
  "request_id": "602857259bfac613faf1d7e8be5bcd2715c80df9e36ceb8189060427e1167196",
  "notifications": [
    {
      "notification_id": "a12157be200fa98fa7201a34c448163d645fa1f38d0f4d48257f169d6cab6eaf",
      "event_code": "bsc.bnb.expense",
      "transaction_type": "normal",
      "monitor_id": "monitor_f6a9af5ca1943209ba85fa32955b2d57",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "1000000000000000000",
        "amount_usd": "600",
        "asset_code": "bsc.bnb",
        "block_hash": "0xeb6e91a86a6aada8a94e85638a37bb9e193056b69c8371a5c8a5eba52eb26add",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "bsc",
        "decimals": 18,
        "event_data": {
          "transfer_kind": "external"
        },
        "event_id": "ec0b3fd23b49132b5af6287443663891bfb99d791722a8a2f0c0939474cd9b40",
        "event_index": "tx:value",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0xfcd334da38b22457210ef0b9c71026bbe4c07f72e37c7aae25ec67d621185ac9"
      }
    }
  ]
}
```

## bsc-usdt-approval

**USDT · 持有人**　`bsc.usdt.approval`

[授权判定与 transferFrom 过滤规则](../API.md#approval-rules)

**发起授权 · approve**　额度设为 100 USDT。

```json
{
  "schema_version": 1,
  "app_id": "app_caa27462c6b21f8bce85cb9da4b7aeb9",
  "request_id": "bfde0aa62aab450a9fc6e2b4cc96520f1dd5ef6bc56e6eb90a318e406acc5790",
  "notifications": [
    {
      "notification_id": "884b4726f4cbcd5884ddee83833365302d7f2795efd37ce67138dbbc18f07dfc",
      "event_code": "bsc.usdt.approval",
      "transaction_type": "normal",
      "monitor_id": "monitor_f6a9af5ca1943209ba85fa32955b2d57",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "100000000000000000000",
        "amount_usd": null,
        "asset_code": "bsc.usdt",
        "block_hash": "0x8bd6d53a2f98c724fbe73d4404a7e00713fe83e561e945a290f894d837d137f6",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "bsc",
        "decimals": 18,
        "event_data": {
          "contract": "0x55d398326f99059ff775485246999027b3197955",
          "action": "approve"
        },
        "event_id": "73ba0c4380a4aa728a3df87be80393bcee39d85e507bacd74eb5121a4876367a",
        "event_index": "log:1",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x3333333333333333333333333333333333333333",
        "transaction_id": "0x74d651c26c2420e2884e785d6b55e2061d3b5fa5f225750000edc1451f258f9f"
      }
    }
  ]
}
```

**撤销授权 · revoke**　额度设为 0 USDT。

```json
{
  "schema_version": 1,
  "app_id": "app_caa27462c6b21f8bce85cb9da4b7aeb9",
  "request_id": "0b4d2e2d24438d1d8dc1e19d90e91659ef8b7f2f7bb5f1c0ea20c5f7731d2e36",
  "notifications": [
    {
      "notification_id": "22cfb13905de856fbca9f1b1359a52d0f710b4002a9a44eba494c57cd246df0a",
      "event_code": "bsc.usdt.approval",
      "transaction_type": "normal",
      "monitor_id": "monitor_f6a9af5ca1943209ba85fa32955b2d57",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "0",
        "amount_usd": null,
        "asset_code": "bsc.usdt",
        "block_hash": "0x8bd6d53a2f98c724fbe73d4404a7e00713fe83e561e945a290f894d837d137f6",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "bsc",
        "decimals": 18,
        "event_data": {
          "contract": "0x55d398326f99059ff775485246999027b3197955",
          "action": "revoke"
        },
        "event_id": "4ff43df85b5fbef66484927ad958253763dc80cd6dfea18130da34ee7a16d2f9",
        "event_index": "log:1",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x3333333333333333333333333333333333333333",
        "transaction_id": "0x54ef2b3d1a2a0c796384047262d69462a09d89898c4e72061d27e234b5cd9d15"
      }
    }
  ]
}
```

## bsc-usdt-approval_received

**USDT · 被授权方**　`bsc.usdt.approval_received`

[授权判定与 transferFrom 过滤规则](../API.md#approval-rules)

**接受授权 · approve**　额度设为 100 USDT。

```json
{
  "schema_version": 1,
  "app_id": "app_caa27462c6b21f8bce85cb9da4b7aeb9",
  "request_id": "9c1cc4bf86315ef3f1d43476a69920961a805b24032f8fd1c168c2981cc8c21a",
  "notifications": [
    {
      "notification_id": "a88bb04e803f42487751f1d54fb5cad6c2e963cda0e9f1b754831aed9dba9dfb",
      "event_code": "bsc.usdt.approval_received",
      "transaction_type": "normal",
      "monitor_id": "monitor_3e709c2492eafa919a113503fed4b329",
      "matched_address": "0x3333333333333333333333333333333333333333",
      "match_role": "spender",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "100000000000000000000",
        "amount_usd": null,
        "asset_code": "bsc.usdt",
        "block_hash": "0x8bd6d53a2f98c724fbe73d4404a7e00713fe83e561e945a290f894d837d137f6",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "bsc",
        "decimals": 18,
        "event_data": {
          "contract": "0x55d398326f99059ff775485246999027b3197955",
          "action": "approve"
        },
        "event_id": "73ba0c4380a4aa728a3df87be80393bcee39d85e507bacd74eb5121a4876367a",
        "event_index": "log:1",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x3333333333333333333333333333333333333333",
        "transaction_id": "0x74d651c26c2420e2884e785d6b55e2061d3b5fa5f225750000edc1451f258f9f"
      }
    }
  ]
}
```

**授权被撤销 · revoke**　额度设为 0 USDT。

```json
{
  "schema_version": 1,
  "app_id": "app_caa27462c6b21f8bce85cb9da4b7aeb9",
  "request_id": "d50eb1061e32f33aea8e7d6f299b24dcd581484178bdc00f0164a078bc3dc2af",
  "notifications": [
    {
      "notification_id": "02d9cf08338facc12b097e679ba400b2d1802071fc697ddcf5e9932b972c3f2d",
      "event_code": "bsc.usdt.approval_received",
      "transaction_type": "normal",
      "monitor_id": "monitor_3e709c2492eafa919a113503fed4b329",
      "matched_address": "0x3333333333333333333333333333333333333333",
      "match_role": "spender",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "0",
        "amount_usd": null,
        "asset_code": "bsc.usdt",
        "block_hash": "0x8bd6d53a2f98c724fbe73d4404a7e00713fe83e561e945a290f894d837d137f6",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "bsc",
        "decimals": 18,
        "event_data": {
          "contract": "0x55d398326f99059ff775485246999027b3197955",
          "action": "revoke"
        },
        "event_id": "c3f71b6b7fbffe4ef4aefcb41cb7de17f0e63ba31c70abd712c7407e6049c3d1",
        "event_index": "log:1",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x3333333333333333333333333333333333333333",
        "transaction_id": "0x7a7d7fee0fcfde92bf5f518b4a820eeed6d37e9ce0002a8254b539ab46a2a114"
      }
    }
  ]
}
```

## bsc-usdt-income

**USDT转入**　`bsc.usdt.income`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_caa27462c6b21f8bce85cb9da4b7aeb9",
  "request_id": "99f28a0b84aee6304b4255db4c65a6d143e7d18d33d083ad297d7326c243983a",
  "notifications": [
    {
      "notification_id": "31a7d846ce0a00e48c5cf36cd8c32417e2a64d3ed7c97b8f6a47a3e58dd0279f",
      "event_code": "bsc.usdt.income",
      "transaction_type": "normal",
      "monitor_id": "monitor_8b1f83ef9bd2f45b89f0cfbccf03da97",
      "matched_address": "0x2222222222222222222222222222222222222222",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "12500000000000000000",
        "amount_usd": "12.5",
        "asset_code": "bsc.usdt",
        "block_hash": "0xfaee26bb790066e0ff462cfa30ca7ae237f36a34fac48ee35ce5f38ef159314b",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "bsc",
        "decimals": 18,
        "event_data": {
          "contract": "0x55d398326f99059ff775485246999027b3197955"
        },
        "event_id": "8bcb29b59303ed8ba81c8be435a414909d14a3e48ce81d53593a627ce2739ba5",
        "event_index": "log:0",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0x106c699a639d1c7c95591c9b089a73e31c54c2d65291bb55548ce2f08e0c8a98"
      }
    }
  ]
}
```

## bsc-usdt-expense

**USDT转出**　`bsc.usdt.expense`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_caa27462c6b21f8bce85cb9da4b7aeb9",
  "request_id": "45e32c2ba4c1d0614d470e4bbbea009c8410508d3d9151b0129d8622fc9b6169",
  "notifications": [
    {
      "notification_id": "e624f3ddbdfb1bd7a57f399fdffad2caa847cc3bf436ef6fbac6916ab18dde98",
      "event_code": "bsc.usdt.expense",
      "transaction_type": "normal",
      "monitor_id": "monitor_f6a9af5ca1943209ba85fa32955b2d57",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "12500000000000000000",
        "amount_usd": "12.5",
        "asset_code": "bsc.usdt",
        "block_hash": "0x6f96d970c1ffc562adaf1dc8c62dd6a9fd5df8b0c80bb4d1e9da78c327c25e5d",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "bsc",
        "decimals": 18,
        "event_data": {
          "contract": "0x55d398326f99059ff775485246999027b3197955"
        },
        "event_id": "3409c1df25d3ead15a55cf72c328d1822c36af8b665bbca7077f4d72b97ea66a",
        "event_index": "log:0",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0xd729063f6358721abd0dcbce97196b26074558f318f441b7bb4bf423aefa4d4c"
      }
    }
  ]
}
```

## bsc-usdc-approval

**USDC · 持有人**　`bsc.usdc.approval`

[授权判定与 transferFrom 过滤规则](../API.md#approval-rules)

**发起授权 · approve**　额度设为 100 USDC。

```json
{
  "schema_version": 1,
  "app_id": "app_caa27462c6b21f8bce85cb9da4b7aeb9",
  "request_id": "b4f0ad76338a6af2f7a4e67d34c80e1038c40a03f6cb9594ae61eda660f1ade7",
  "notifications": [
    {
      "notification_id": "45e4106e9bf198a99106e77eb0c9450517b0de14223346d7ca59adc38feabc5a",
      "event_code": "bsc.usdc.approval",
      "transaction_type": "normal",
      "monitor_id": "monitor_f6a9af5ca1943209ba85fa32955b2d57",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "100000000000000000000",
        "amount_usd": null,
        "asset_code": "bsc.usdc",
        "block_hash": "0x5631cff325e264978390d54b1a05eaf0392eeffee0983a83926806a744076203",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "bsc",
        "decimals": 18,
        "event_data": {
          "contract": "0x8ac76a51cc950d9822d68b83fe1ad97b32cd580d",
          "action": "approve"
        },
        "event_id": "b67345c991db848a60f7dca67a445e72e82861b875978862b57c3619ad9a4f97",
        "event_index": "log:0",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0x1608eb69ee483dfad9cec9b00abd45e8c8122ad8ffd17e670b0be910b56c357c"
      }
    }
  ]
}
```

**撤销授权 · revoke**　额度设为 0 USDC。

```json
{
  "schema_version": 1,
  "app_id": "app_caa27462c6b21f8bce85cb9da4b7aeb9",
  "request_id": "aae8dbf8fe01a29debf97534c2de994fa324cf4f4221fe7b9ef13de8d671adbb",
  "notifications": [
    {
      "notification_id": "ab074d609a566ba888adbff9b9ec493bb8464727f2b620bbcb10abec94743833",
      "event_code": "bsc.usdc.approval",
      "transaction_type": "normal",
      "monitor_id": "monitor_f6a9af5ca1943209ba85fa32955b2d57",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "0",
        "amount_usd": null,
        "asset_code": "bsc.usdc",
        "block_hash": "0x5631cff325e264978390d54b1a05eaf0392eeffee0983a83926806a744076203",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "bsc",
        "decimals": 18,
        "event_data": {
          "contract": "0x8ac76a51cc950d9822d68b83fe1ad97b32cd580d",
          "action": "revoke"
        },
        "event_id": "250d6995abf7fe54aa9bed3bdb872f9efd1eaa8e1c8a85401add0ec67da655c9",
        "event_index": "log:0",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0x403e98cb6f9f1d35f5ae9bfa7bbffea5564bfcd85df6d3972a5762271561f20a"
      }
    }
  ]
}
```

## bsc-usdc-approval_received

**USDC · 被授权方**　`bsc.usdc.approval_received`

[授权判定与 transferFrom 过滤规则](../API.md#approval-rules)

**接受授权 · approve**　额度设为 100 USDC。

```json
{
  "schema_version": 1,
  "app_id": "app_caa27462c6b21f8bce85cb9da4b7aeb9",
  "request_id": "ec004eb6e58f8dc8b74ae45cf0354b16799eaeab292cb4b2d87d8e4e2d444b0a",
  "notifications": [
    {
      "notification_id": "a310aa733a583a395787cd01a3959b9de839618dc506734e5ef78ed95f0937c6",
      "event_code": "bsc.usdc.approval_received",
      "transaction_type": "normal",
      "monitor_id": "monitor_8b1f83ef9bd2f45b89f0cfbccf03da97",
      "matched_address": "0x2222222222222222222222222222222222222222",
      "match_role": "spender",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "100000000000000000000",
        "amount_usd": null,
        "asset_code": "bsc.usdc",
        "block_hash": "0x5631cff325e264978390d54b1a05eaf0392eeffee0983a83926806a744076203",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "bsc",
        "decimals": 18,
        "event_data": {
          "contract": "0x8ac76a51cc950d9822d68b83fe1ad97b32cd580d",
          "action": "approve"
        },
        "event_id": "b67345c991db848a60f7dca67a445e72e82861b875978862b57c3619ad9a4f97",
        "event_index": "log:0",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0x1608eb69ee483dfad9cec9b00abd45e8c8122ad8ffd17e670b0be910b56c357c"
      }
    }
  ]
}
```

**授权被撤销 · revoke**　额度设为 0 USDC。

```json
{
  "schema_version": 1,
  "app_id": "app_caa27462c6b21f8bce85cb9da4b7aeb9",
  "request_id": "bb2a6136a98b44314d56323d5cf7587dd5761f71ac5cc03064bce355fadf685d",
  "notifications": [
    {
      "notification_id": "4233bad0fb2252721571f99483e55bda6ac133cd93eeb47a3b1f4fa1dab27027",
      "event_code": "bsc.usdc.approval_received",
      "transaction_type": "normal",
      "monitor_id": "monitor_8b1f83ef9bd2f45b89f0cfbccf03da97",
      "matched_address": "0x2222222222222222222222222222222222222222",
      "match_role": "spender",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "0",
        "amount_usd": null,
        "asset_code": "bsc.usdc",
        "block_hash": "0x5631cff325e264978390d54b1a05eaf0392eeffee0983a83926806a744076203",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "bsc",
        "decimals": 18,
        "event_data": {
          "contract": "0x8ac76a51cc950d9822d68b83fe1ad97b32cd580d",
          "action": "revoke"
        },
        "event_id": "8b19e3cacc2ececf8c9b8e6c32a835b6eb52d7977ae8de4842c3f978ab9a099b",
        "event_index": "log:0",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0x212400dc3e82717d7542cfd78825f0a645695eb3fec7d0b4080c661bfa0ae647"
      }
    }
  ]
}
```

## bsc-usdc-income

**USDC转入**　`bsc.usdc.income`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_caa27462c6b21f8bce85cb9da4b7aeb9",
  "request_id": "6f46152a68f7063cb830c77e9bffef77861a1d81f51b58801fda11a6d21d6b6f",
  "notifications": [
    {
      "notification_id": "fd6fa0b552928f06741d1782c942a1ca8185f5195176cf9bccb0d74fed3cf01e",
      "event_code": "bsc.usdc.income",
      "transaction_type": "normal",
      "monitor_id": "monitor_8b1f83ef9bd2f45b89f0cfbccf03da97",
      "matched_address": "0x2222222222222222222222222222222222222222",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "12500000000000000000",
        "amount_usd": "12.5",
        "asset_code": "bsc.usdc",
        "block_hash": "0x084056836a9e77a11c3ca4035bc7bc2b8c7b4d420af7de60b512d5e91973b10d",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "bsc",
        "decimals": 18,
        "event_data": {
          "contract": "0x8ac76a51cc950d9822d68b83fe1ad97b32cd580d"
        },
        "event_id": "d850204aa088f2ecffb53737eec9b38152b8de9d52ea803108da1dd2a1ea94a3",
        "event_index": "log:1",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0xd6461055ac541947c4d853659189cab0df61ab8ae9577e7f5ec903f807712268"
      }
    }
  ]
}
```

## bsc-usdc-expense

**USDC转出**　`bsc.usdc.expense`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_caa27462c6b21f8bce85cb9da4b7aeb9",
  "request_id": "c255f3a556c66c3cb7aa8e8fb2ac846577f01864144a7c138a21e7932b3943ea",
  "notifications": [
    {
      "notification_id": "882dcebc263e85caf3f0b7251f6f6192df4acebed9b1e73358dc74f411ebc6f7",
      "event_code": "bsc.usdc.expense",
      "transaction_type": "normal",
      "monitor_id": "monitor_f6a9af5ca1943209ba85fa32955b2d57",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "12500000000000000000",
        "amount_usd": "12.5",
        "asset_code": "bsc.usdc",
        "block_hash": "0xd0bae523aeb272533874b10ec36d61dd9ac1369107c13e01594b1543672865d1",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "bsc",
        "decimals": 18,
        "event_data": {
          "contract": "0x8ac76a51cc950d9822d68b83fe1ad97b32cd580d"
        },
        "event_id": "7a26d92eac98fc35618497a56038a58ade93fc6efd1a7ce2e846c4ee77e8a88c",
        "event_index": "log:1",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0xe7bd05ee6228e2c6485deb3c6f343c7fbcef0bfaa0a32eb64090de39351e5f6e"
      }
    }
  ]
}
```
