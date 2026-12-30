# ETHEREUM · Webhook 通知示例

以下为独立的模拟回调正文。示例地址、编号和估值仅供解析测试。实际投递可合并多条通知，验签请使用收到的原始字节。

[返回事件目录](../API.md#ethereum)

## ethereum-eth-income

**ETH转入**　`ethereum.eth.income`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "06ccbb8b92847712341b93905bd71f44e42a61db97abca966574370ad09d543d",
  "notifications": [
    {
      "notification_id": "958cc91485f9f32e8f04d4af7296aa4151cfc310b0be6827603a1a03b307e75e",
      "event_code": "ethereum.eth.income",
      "transaction_type": "normal",
      "monitor_id": "monitor_1efcae164adaf382ad80e27af682ca44",
      "matched_address": "0x2222222222222222222222222222222222222222",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "1000000000000000000",
        "amount_usd": "3000",
        "asset_code": "ethereum.eth",
        "block_hash": "0x9427add9cc6e5a8cf4f389088bbed804ccb4a6dcc3b3cd12e637d4b5749b6f9e",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": 18,
        "event_data": {
          "transfer_kind": "external"
        },
        "event_id": "f636cbbf475addeb350b2cdf0490b7fc9fa41b0309416576a479872d8f15cec7",
        "event_index": "tx:value",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0x2081a48cc7b19ff4607dabf848a24934a6e470994438a616eee22d8f4ed76f76"
      }
    }
  ]
}
```

## ethereum-eth-expense

**ETH转出**　`ethereum.eth.expense`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "56705d887e6e0caffc6ac2258fc04c5eecacf3707bccdf7e59ee3f559fc0bf34",
  "notifications": [
    {
      "notification_id": "b06ad0798041c964db309ba697b8b62f6d7b7fafbaa5d06bdfacf8ce6719deee",
      "event_code": "ethereum.eth.expense",
      "transaction_type": "normal",
      "monitor_id": "monitor_87f0dcfe7b542b7d191d41fa3c9ecbe5",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "1000000000000000000",
        "amount_usd": "3000",
        "asset_code": "ethereum.eth",
        "block_hash": "0x309b43ad08754610adbcaa786d585e8f72c9ea97f6429aac6139dd8e4e434604",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": 18,
        "event_data": {
          "transfer_kind": "external"
        },
        "event_id": "10249a364c19e7d4ac467ab01a5fdc40714f97089c6c42161b259a820e7d3b28",
        "event_index": "tx:value",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0x688e7797bc8a261e2716f0035a6e0956210f56148a9553ea39c27cb75da0811d"
      }
    }
  ]
}
```

## ethereum-usdt-approval

**USDT · 持有人**　`ethereum.usdt.approval`

[授权判定与 transferFrom 过滤规则](../API.md#approval-rules)

**发起授权 · approve**　额度设为 100 USDT。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "47f80aa0107722d2cb5b27d9e184100805ea40b78259fadf81564ad84202ae28",
  "notifications": [
    {
      "notification_id": "b432631c1a060736660c7985972a52c891426037ca0c6d950a8b4967f56807f3",
      "event_code": "ethereum.usdt.approval",
      "transaction_type": "normal",
      "monitor_id": "monitor_87f0dcfe7b542b7d191d41fa3c9ecbe5",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "100000000",
        "amount_usd": null,
        "asset_code": "ethereum.usdt",
        "block_hash": "0xbcadddc9f6cfe6f231705f75762186e9c952b82f367ebd8f668f8d2550b42408",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": 6,
        "event_data": {
          "contract": "0xdac17f958d2ee523a2206206994597c13d831ec7",
          "action": "approve"
        },
        "event_id": "a38ed695bce4dfb31e7bf0121e1099dc20c16391415c96a73cf962b46ce51c8b",
        "event_index": "log:1",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x3333333333333333333333333333333333333333",
        "transaction_id": "0x7c02dca44ea11f6560795ddf051f2d89ad49a16b93414f08a0cb29fdda6e5a2d"
      }
    }
  ]
}
```

**撤销授权 · revoke**　额度设为 0 USDT。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "d550f56f65d4c9a4b0f6a7e7699407c3658b13d892f60e8aa9b9331f516d6e0f",
  "notifications": [
    {
      "notification_id": "5acab862d11ed8c10d6ca4364cc8b9c4bbec8e2564a6bf4aa3b7312030ad8010",
      "event_code": "ethereum.usdt.approval",
      "transaction_type": "normal",
      "monitor_id": "monitor_87f0dcfe7b542b7d191d41fa3c9ecbe5",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "0",
        "amount_usd": null,
        "asset_code": "ethereum.usdt",
        "block_hash": "0xbcadddc9f6cfe6f231705f75762186e9c952b82f367ebd8f668f8d2550b42408",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": 6,
        "event_data": {
          "contract": "0xdac17f958d2ee523a2206206994597c13d831ec7",
          "action": "revoke"
        },
        "event_id": "03014e28be643a31ffbc5518c6cf4f7538cda5304b51d50e73376f2ea03c85ec",
        "event_index": "log:1",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x3333333333333333333333333333333333333333",
        "transaction_id": "0x6fdd68a85055224320eed1ca4c9405f9965c8e7e0757713e19829bc1d36d5361"
      }
    }
  ]
}
```

## ethereum-usdt-approval_received

**USDT · 被授权方**　`ethereum.usdt.approval_received`

[授权判定与 transferFrom 过滤规则](../API.md#approval-rules)

**接受授权 · approve**　额度设为 100 USDT。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "d65af8f3f5b0982c526f0532cee36bce1670ecb99d1e845d081a00df101d9233",
  "notifications": [
    {
      "notification_id": "931ef79c5cd44a854e611b9fbf6e6ac0b503f95da7af2ef6f424dcb9c35fd637",
      "event_code": "ethereum.usdt.approval_received",
      "transaction_type": "normal",
      "monitor_id": "monitor_5e3500fbe467a5550a153fbe46351e5b",
      "matched_address": "0x3333333333333333333333333333333333333333",
      "match_role": "spender",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "100000000",
        "amount_usd": null,
        "asset_code": "ethereum.usdt",
        "block_hash": "0xbcadddc9f6cfe6f231705f75762186e9c952b82f367ebd8f668f8d2550b42408",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": 6,
        "event_data": {
          "contract": "0xdac17f958d2ee523a2206206994597c13d831ec7",
          "action": "approve"
        },
        "event_id": "a38ed695bce4dfb31e7bf0121e1099dc20c16391415c96a73cf962b46ce51c8b",
        "event_index": "log:1",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x3333333333333333333333333333333333333333",
        "transaction_id": "0x7c02dca44ea11f6560795ddf051f2d89ad49a16b93414f08a0cb29fdda6e5a2d"
      }
    }
  ]
}
```

**授权被撤销 · revoke**　额度设为 0 USDT。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "7d5e4f830e83709382213936bba04e97606903bb63c862cf0fa51cf098ba225b",
  "notifications": [
    {
      "notification_id": "fc9e00a6d11668b8e25194d2414d629e805b227ce4b1045b15e9fb3084a59bab",
      "event_code": "ethereum.usdt.approval_received",
      "transaction_type": "normal",
      "monitor_id": "monitor_5e3500fbe467a5550a153fbe46351e5b",
      "matched_address": "0x3333333333333333333333333333333333333333",
      "match_role": "spender",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "0",
        "amount_usd": null,
        "asset_code": "ethereum.usdt",
        "block_hash": "0xbcadddc9f6cfe6f231705f75762186e9c952b82f367ebd8f668f8d2550b42408",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": 6,
        "event_data": {
          "contract": "0xdac17f958d2ee523a2206206994597c13d831ec7",
          "action": "revoke"
        },
        "event_id": "1c1b081b59eb5c38be91396732aaedcae27f4a85fa7c293dd86d2395bc014e87",
        "event_index": "log:1",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x3333333333333333333333333333333333333333",
        "transaction_id": "0x4e1ef1c821cd53f857235073ab7e29d96ced1f51a6d94efafa71b17c2e4f9ca0"
      }
    }
  ]
}
```

## ethereum-usdt-freeze-lock

**USDT · 冻结**　`ethereum.usdt.freeze`

读取 `event.event_data.action`，本例为 `blacklisted`。`matched_address` 是受影响的地址。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "3212db21a082a796a5695d3f18226bc3e7c7bd31a1fca3944dbcf643d1bce66d",
  "notifications": [
    {
      "notification_id": "24c54f430993a030eb4b7816b9205c9ff7162b7ee1171ee96d0562942b3c0125",
      "event_code": "ethereum.usdt.freeze",
      "transaction_type": "normal",
      "monitor_id": "monitor_87f0dcfe7b542b7d191d41fa3c9ecbe5",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "subject",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "ethereum.usdt",
        "block_hash": "0xaa667fb06bce7ef64efc5414a3ba0dbd0e1f28ea9ab707f02b2fb61d26a5b33e",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": 6,
        "event_data": {
          "action": "blacklisted",
          "contract": "0xdac17f958d2ee523a2206206994597c13d831ec7"
        },
        "event_id": "001076fc1c9afc7f3925c20571d2c1de3a689789f2c4b7fef3518127c33aad62",
        "event_index": "log:2",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "0xaca99b80280b818dc402610c3e27deb12c398e8cf54c7dda69f718f758a3ef7d"
      }
    }
  ]
}
```

## ethereum-usdt-freeze-unlock

**USDT · 解冻**　`ethereum.usdt.freeze`

读取 `event.event_data.action`，本例为 `unblacklisted`。`matched_address` 是受影响的地址。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "20f126eaa991d6571a47f755f93326c2d1ae6fa0ca58ca234140ff8be48f244f",
  "notifications": [
    {
      "notification_id": "ddfd3a845ed95b1b06533b41231b674756058a273d6b127cb61ec9edf3227bba",
      "event_code": "ethereum.usdt.freeze",
      "transaction_type": "normal",
      "monitor_id": "monitor_87f0dcfe7b542b7d191d41fa3c9ecbe5",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "subject",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "ethereum.usdt",
        "block_hash": "0xa63c07aa0b58477335e714e00a5d6c7e6b054d2477e623ede20a75a9096679da",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": 6,
        "event_data": {
          "action": "unblacklisted",
          "contract": "0xdac17f958d2ee523a2206206994597c13d831ec7"
        },
        "event_id": "b187375b79ee016ad17de272dbf5d4d52996e65652e3c20b277a4d9bae53ae0b",
        "event_index": "log:2",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "0xda3fb95ece053a3ebae76056ac1e32fd91dcc1c3f434d75672c0ea4d0f20b504"
      }
    }
  ]
}
```

## ethereum-usdt-income

**USDT转入**　`ethereum.usdt.income`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "83925627a1e6cf2229397073dcd01dcadee4cc5b7b642c6185f6cbc9c76e5d3b",
  "notifications": [
    {
      "notification_id": "7ef814f837364cb58ad7334930136c7aa04a63a2c3c17876feae97484cfa919c",
      "event_code": "ethereum.usdt.income",
      "transaction_type": "normal",
      "monitor_id": "monitor_1efcae164adaf382ad80e27af682ca44",
      "matched_address": "0x2222222222222222222222222222222222222222",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "12500000",
        "amount_usd": "12.5",
        "asset_code": "ethereum.usdt",
        "block_hash": "0x0e7f6af50816f9df1d1c24c868072c698f258dc8e10a0cad3b0e81e9d5968044",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": 6,
        "event_data": {
          "contract": "0xdac17f958d2ee523a2206206994597c13d831ec7"
        },
        "event_id": "5dbc74d816557fe89791b03472baf76797e2c30917884ef5227548d6dbc47595",
        "event_index": "log:0",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0xa616f70a5512e702f4ea8f27bbcf0783d0ce0bd8f61627c78f706efb2b1645e4"
      }
    }
  ]
}
```

## ethereum-usdt-expense

**USDT转出**　`ethereum.usdt.expense`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "63f480b5f5b16414e0db1ac87be8ff7a753205a944640f7484e6c0b05ae7ae64",
  "notifications": [
    {
      "notification_id": "055e6c4dbba7ce87c8671ef6f7f965fa9fcca3e803d721d03cab8540c5e567e1",
      "event_code": "ethereum.usdt.expense",
      "transaction_type": "normal",
      "monitor_id": "monitor_87f0dcfe7b542b7d191d41fa3c9ecbe5",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "12500000",
        "amount_usd": "12.5",
        "asset_code": "ethereum.usdt",
        "block_hash": "0xb7d7d9e7278556fba3b1932d9cfa07aa4fc93c965af57a62042b79c9f90e47ce",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": 6,
        "event_data": {
          "contract": "0xdac17f958d2ee523a2206206994597c13d831ec7"
        },
        "event_id": "d1930b74127da6a5401345d99c6157520fa8213e244864e4620139cafb69300d",
        "event_index": "log:0",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0x8297eafaa6e340710fb715558d30a52841fcd34e25cec744df3580f39935ebee"
      }
    }
  ]
}
```

## ethereum-usdc-approval

**USDC · 持有人**　`ethereum.usdc.approval`

[授权判定与 transferFrom 过滤规则](../API.md#approval-rules)

**发起授权 · approve**　额度设为 100 USDC。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "d0859595bb8c8fee7cf3172bf7b88b961a76c35be69b59b3ccc5afce03d0876b",
  "notifications": [
    {
      "notification_id": "354d68be31c0d8f60002481e1e89f7347368584425da0c201005a50ecf1989f8",
      "event_code": "ethereum.usdc.approval",
      "transaction_type": "normal",
      "monitor_id": "monitor_87f0dcfe7b542b7d191d41fa3c9ecbe5",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "100000000",
        "amount_usd": null,
        "asset_code": "ethereum.usdc",
        "block_hash": "0x1417ecaec75039599f2a8deab60fb620c8e078e5a6555db16d46e440450707bf",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": 6,
        "event_data": {
          "contract": "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
          "action": "approve"
        },
        "event_id": "d494de4bc281b34efd5504355f6895447f5a54c1e433910fb57d12f1c7d5a6ce",
        "event_index": "log:0",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0x378f117e002fffd7d4533ad8a90f5d0c60eecd05f9fc2360e12bb177bec69c4f"
      }
    }
  ]
}
```

**撤销授权 · revoke**　额度设为 0 USDC。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "84d392b58c3419f49cf01d93038e20ccee82d394a42d8d97dd6504eb39f64def",
  "notifications": [
    {
      "notification_id": "983541e8f2fc23b2630af9957e88bfa95c35844a6928bf5400a536974aee3ef2",
      "event_code": "ethereum.usdc.approval",
      "transaction_type": "normal",
      "monitor_id": "monitor_87f0dcfe7b542b7d191d41fa3c9ecbe5",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "0",
        "amount_usd": null,
        "asset_code": "ethereum.usdc",
        "block_hash": "0x1417ecaec75039599f2a8deab60fb620c8e078e5a6555db16d46e440450707bf",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": 6,
        "event_data": {
          "contract": "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
          "action": "revoke"
        },
        "event_id": "869acf76d9d18592d310834be4b89d74fe70ac6f9ac964793b72a1ddf7865937",
        "event_index": "log:0",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0x3e30f90e21b8c3065361638d80f932b62e649f804f204afa3e51d92c08623f62"
      }
    }
  ]
}
```

## ethereum-usdc-approval_received

**USDC · 被授权方**　`ethereum.usdc.approval_received`

[授权判定与 transferFrom 过滤规则](../API.md#approval-rules)

**接受授权 · approve**　额度设为 100 USDC。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "556f05654aa2c54e7297fa0736400749e1056b93bd5757fb26234fcaaadff178",
  "notifications": [
    {
      "notification_id": "ecece935864a37ae162aa23d6ae666f69a3bc217bd00adada5a4309d551f67e7",
      "event_code": "ethereum.usdc.approval_received",
      "transaction_type": "normal",
      "monitor_id": "monitor_1efcae164adaf382ad80e27af682ca44",
      "matched_address": "0x2222222222222222222222222222222222222222",
      "match_role": "spender",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "100000000",
        "amount_usd": null,
        "asset_code": "ethereum.usdc",
        "block_hash": "0x1417ecaec75039599f2a8deab60fb620c8e078e5a6555db16d46e440450707bf",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": 6,
        "event_data": {
          "contract": "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
          "action": "approve"
        },
        "event_id": "d494de4bc281b34efd5504355f6895447f5a54c1e433910fb57d12f1c7d5a6ce",
        "event_index": "log:0",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0x378f117e002fffd7d4533ad8a90f5d0c60eecd05f9fc2360e12bb177bec69c4f"
      }
    }
  ]
}
```

**授权被撤销 · revoke**　额度设为 0 USDC。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "366a7122103cb71c9d74984293bb8d468fe1930e41f65f2d2f8be87531ebad16",
  "notifications": [
    {
      "notification_id": "0f58ea10e6b1c9bd92e995982cdb5b0b921cab8810f801a17ae46dba6a25408a",
      "event_code": "ethereum.usdc.approval_received",
      "transaction_type": "normal",
      "monitor_id": "monitor_1efcae164adaf382ad80e27af682ca44",
      "matched_address": "0x2222222222222222222222222222222222222222",
      "match_role": "spender",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "0",
        "amount_usd": null,
        "asset_code": "ethereum.usdc",
        "block_hash": "0x1417ecaec75039599f2a8deab60fb620c8e078e5a6555db16d46e440450707bf",
        "block_height": "19",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": 6,
        "event_data": {
          "contract": "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
          "action": "revoke"
        },
        "event_id": "fdad27d1ae41345a817a727108d80f3c66c5b83dc942806a34a79d8a11eb1f08",
        "event_index": "log:0",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0x730ec4de136821adac7dbbea266ed8c7d015e0b669ee8440a19182a402eef960"
      }
    }
  ]
}
```

## ethereum-usdc-freeze-lock

**USDC · 冻结**　`ethereum.usdc.freeze`

读取 `event.event_data.action`，本例为 `blacklisted`。`matched_address` 是受影响的地址。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "87df7e0785e0665be1248f60383204b44cb0645d0cc1a89615ca03f76aba8e31",
  "notifications": [
    {
      "notification_id": "4ef7698515b7f5ebc8f157fd30bf3bba53ad288fa07f63f1c9ff89f80303efe9",
      "event_code": "ethereum.usdc.freeze",
      "transaction_type": "normal",
      "monitor_id": "monitor_87f0dcfe7b542b7d191d41fa3c9ecbe5",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "subject",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "ethereum.usdc",
        "block_hash": "0x13e300ddb29c99b80098c88060ea2f6c6b014b6d0cd8c0e1ce3115f0835573fd",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": null,
        "event_data": {
          "action": "blacklisted",
          "contract": "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48"
        },
        "event_id": "5aba4346ecc91f4862d5fb3605090f5609db465b521e3acda494dace936be2fb",
        "event_index": "log:1",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "0xca4c21ce3c9a1429e660e8c7b46457674912ac5ca1b5d79bd96116ae26b80619"
      }
    }
  ]
}
```

## ethereum-usdc-freeze-unlock

**USDC · 解冻**　`ethereum.usdc.freeze`

读取 `event.event_data.action`，本例为 `unblacklisted`。`matched_address` 是受影响的地址。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "fdad8f98efb8da37627649073090ac14467b30245b71202c08fad937afe45223",
  "notifications": [
    {
      "notification_id": "184c1d9b4fd9a8a11275b457831eac5fce034cf6cc4cb7849894b32db813d3b0",
      "event_code": "ethereum.usdc.freeze",
      "transaction_type": "normal",
      "monitor_id": "monitor_87f0dcfe7b542b7d191d41fa3c9ecbe5",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "subject",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "ethereum.usdc",
        "block_hash": "0x31834d504ac48ba245858f213b3dbc4195d8928e3954d80edf34a6eeeea756c2",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": null,
        "event_data": {
          "action": "unblacklisted",
          "contract": "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48"
        },
        "event_id": "a8dfa542d999af765dae8564c098a9ce2571779e41ffa34d88d469801c052a97",
        "event_index": "log:1",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "0xaf6c1d2eef74925b0f4e4484f640e1f4401e38302ec9d9f2c4cf46895cafd878"
      }
    }
  ]
}
```

## ethereum-usdc-income

**USDC转入**　`ethereum.usdc.income`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "9d1c1281b270ff53daf3d9e097217787f3a11fa2e9369ae13b2e5c2530f4c2a3",
  "notifications": [
    {
      "notification_id": "698e1fbf56e247a8151a4086159637c827fe1c3b45766c3c77dfba0d9340e0dd",
      "event_code": "ethereum.usdc.income",
      "transaction_type": "normal",
      "monitor_id": "monitor_1efcae164adaf382ad80e27af682ca44",
      "matched_address": "0x2222222222222222222222222222222222222222",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "12500000",
        "amount_usd": "12.5",
        "asset_code": "ethereum.usdc",
        "block_hash": "0x8cb291efd31b73353030149fec107c31c6d50bce9853d8d40ef19c4f5a64083a",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": 6,
        "event_data": {
          "contract": "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48"
        },
        "event_id": "77f846bdd21267b12a02a66d2192a065f30570ab05b78cd97b472af7e55d0d9b",
        "event_index": "log:1",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0x27343cb938dbb1de37a2f05424e28ee98a645ac19c57fae9bcde6c4c00cfe277"
      }
    }
  ]
}
```

## ethereum-usdc-expense

**USDC转出**　`ethereum.usdc.expense`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_ec3cd8705c36add1d5edaa9a23bce606",
  "request_id": "b0d2c8c2f2a3598c65e14ccd92a543dfd11a990ea7387ac06fd32c79e2526227",
  "notifications": [
    {
      "notification_id": "64379b50d4d5c9e07ca4d568fe46798cdd0dd722cef30f47b427befcf89e9d2e",
      "event_code": "ethereum.usdc.expense",
      "transaction_type": "normal",
      "monitor_id": "monitor_87f0dcfe7b542b7d191d41fa3c9ecbe5",
      "matched_address": "0x1111111111111111111111111111111111111111",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "12500000",
        "amount_usd": "12.5",
        "asset_code": "ethereum.usdc",
        "block_hash": "0x5fe5ddf668e95a146c4c6067671a786b977744e14bfe090b46af8e4a51856a7e",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ethereum",
        "decimals": 6,
        "event_data": {
          "contract": "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48"
        },
        "event_id": "7659bb4ffea29fa740f0c2f246aacb39846e9be405bbc9ae1b0a6eda72523f29",
        "event_index": "log:1",
        "from_address": "0x1111111111111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "0x2222222222222222222222222222222222222222",
        "transaction_id": "0x3d6c5ac4e564009dcff75793fe5d53472baebdff71a4f9a27841e32b2b75bda5"
      }
    }
  ]
}
```
