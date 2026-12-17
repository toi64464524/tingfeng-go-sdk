# SOLANA · Webhook 通知示例

以下为独立的模拟回调正文。示例地址、编号和估值仅供解析测试。实际投递可合并多条通知，验签请使用收到的原始字节。

[返回事件目录](../API.md#solana)

## solana-sol-income

**SOL转入**　`solana.sol.income`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_6cbe346ff12099be186a6046ddd73a1b",
  "request_id": "1fc2a792036595f3da35c4e932c91aa363d7d33bf6d75762cba15adfa846475c",
  "notifications": [
    {
      "notification_id": "d6d63c47c86768f4b91651e046b8cd2dbe468ce7a03c8e0c7b4d0893d2bc6d47",
      "event_code": "solana.sol.income",
      "transaction_type": "normal",
      "monitor_id": "monitor_4217ce4a17a0dfbb47805eff3d53e08d",
      "matched_address": "So11111111111111111111111111111111111111112",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "72",
        "amount_usd": "0.0000072",
        "asset_code": "solana.sol",
        "block_hash": "67nym1ZwG1QkyfPLa4wRbrXndbhpPBRspJ5AdrtQY1WA",
        "block_height": "91",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "solana",
        "decimals": 9,
        "event_data": {
          "inner_index": null,
          "mint": null,
          "outer_index": 0,
          "program_id": "11111111111111111111111111111111"
        },
        "event_id": "bdbe2f6473ab88aab275747502d311c84b4d72ca241025caaab1627b84584917",
        "event_index": "instruction:0",
        "from_address": "11111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "So11111111111111111111111111111111111111112",
        "transaction_id": "46pmikGkesRNz6uFgRinVEdxPmLgVFdwngEgf9N5jmrUQMnK5Mby8XWrUCmsJ6A7koKiGyE9FuKzfa2orN2ewr5W"
      }
    }
  ]
}
```

## solana-sol-expense

**SOL转出**　`solana.sol.expense`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_6cbe346ff12099be186a6046ddd73a1b",
  "request_id": "66438f3ff3398f0965c85037acb8a963b0ed50cdf1d31185c4ecaccba2fb6022",
  "notifications": [
    {
      "notification_id": "d65810879fad0ca4cb489e56fade6abf103561dfe618a6d4d6b8900d64c6408f",
      "event_code": "solana.sol.expense",
      "transaction_type": "normal",
      "monitor_id": "monitor_733b3d226d442887acbd52eed51b344c",
      "matched_address": "11111111111111111111111111111111",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "72",
        "amount_usd": "0.0000072",
        "asset_code": "solana.sol",
        "block_hash": "AeQUvAmTELbwusrRpToMPt9Ug9MM66Kauyjc1ZcJWKnt",
        "block_height": "91",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "solana",
        "decimals": 9,
        "event_data": {
          "inner_index": null,
          "mint": null,
          "outer_index": 0,
          "program_id": "11111111111111111111111111111111"
        },
        "event_id": "23455389dcbc949741fb302131f6da308c458224fdf4fd4adc4cc7504a87247f",
        "event_index": "instruction:0",
        "from_address": "11111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "So11111111111111111111111111111111111111112",
        "transaction_id": "3JDE8kie3c8uBNwygWYJnk5JAEB6woZd3wxutjoQUh27EXGVhNRM4rrGKDTcXJTJXAAn5UDUSkkJWpQMvxjkZVYa"
      }
    }
  ]
}
```

## solana-usdt-approval

**USDT发起授权**　`solana.usdt.approval`

监控的是持有人（发起方）。`amount_units` 是授权额度，零额度同样有效。

```json
{
  "schema_version": 1,
  "app_id": "app_6cbe346ff12099be186a6046ddd73a1b",
  "request_id": "727699104894129237588f8029e177341664f7a806a3e839153b44497b9bfe34",
  "notifications": [
    {
      "notification_id": "eb1dbb5553d20cb426a5690e06e4c255349caedc374faf1f025f3fcb2def6008",
      "event_code": "solana.usdt.approval",
      "transaction_type": "internal",
      "monitor_id": "monitor_733b3d226d442887acbd52eed51b344c",
      "matched_address": "11111111111111111111111111111111",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "0",
        "amount_usd": null,
        "asset_code": "solana.usdt",
        "block_hash": "JDskHrx3FqS75HfzGcd2ogXcg813WQJqpPYjVrWtbjfE",
        "block_height": "91",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "solana",
        "decimals": 6,
        "event_data": {
          "delegate": "So11111111111111111111111111111111111111112",
          "inner_index": 0,
          "mint": "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB",
          "outer_index": 1,
          "program_id": "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"
        },
        "event_id": "c127f255973ebb999fbe483a34a5be423fbce54e4ce526ed16dc07d5aa22bce0",
        "event_index": "instruction:1:inner:0",
        "from_address": "11111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "So11111111111111111111111111111111111111112",
        "transaction_id": "4TQoauKwngZ56XiYhmtrjavBiKnHxFBuaeZsKCoTu7WctS8891ekxoGrwRofC6yeavRPQbiJF6jB2zrHvYYyafBK"
      }
    }
  ]
}
```

## solana-usdt-approval_received

**USDT接受授权**　`solana.usdt.approval_received`

监控的是被授权的地址（接受方）。`amount_units` 是授权额度，零额度同样有效。

```json
{
  "schema_version": 1,
  "app_id": "app_6cbe346ff12099be186a6046ddd73a1b",
  "request_id": "4e78e144c4c2c2eb52b5b49978678dfe551147979cc3840bb05b5d2bf814cc74",
  "notifications": [
    {
      "notification_id": "4a1c4d890df6d2ce90eccec770fba654cd354af0c74328f9d283c0e114f32ec6",
      "event_code": "solana.usdt.approval_received",
      "transaction_type": "internal",
      "monitor_id": "monitor_4217ce4a17a0dfbb47805eff3d53e08d",
      "matched_address": "So11111111111111111111111111111111111111112",
      "match_role": "spender",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "0",
        "amount_usd": null,
        "asset_code": "solana.usdt",
        "block_hash": "JDskHrx3FqS75HfzGcd2ogXcg813WQJqpPYjVrWtbjfE",
        "block_height": "91",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "solana",
        "decimals": 6,
        "event_data": {
          "delegate": "So11111111111111111111111111111111111111112",
          "inner_index": 0,
          "mint": "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB",
          "outer_index": 1,
          "program_id": "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"
        },
        "event_id": "c127f255973ebb999fbe483a34a5be423fbce54e4ce526ed16dc07d5aa22bce0",
        "event_index": "instruction:1:inner:0",
        "from_address": "11111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "So11111111111111111111111111111111111111112",
        "transaction_id": "4TQoauKwngZ56XiYhmtrjavBiKnHxFBuaeZsKCoTu7WctS8891ekxoGrwRofC6yeavRPQbiJF6jB2zrHvYYyafBK"
      }
    }
  ]
}
```

## solana-usdt-freeze-lock

**USDT · 冻结**　`solana.usdt.freeze`

读取 `event.event_data.action`，本例为 `frozen`。`matched_address` 是受影响的地址。

```json
{
  "schema_version": 1,
  "app_id": "app_6cbe346ff12099be186a6046ddd73a1b",
  "request_id": "912807784c7e19cc27b21cc14002c20f204a439f195e68213564fe04d71cf6dd",
  "notifications": [
    {
      "notification_id": "d3537224efea63dec5ea345aa7ee5f7520ef41751b06a971ec8682205fc03d3f",
      "event_code": "solana.usdt.freeze",
      "transaction_type": "internal",
      "monitor_id": "monitor_733b3d226d442887acbd52eed51b344c",
      "matched_address": "11111111111111111111111111111111",
      "match_role": "subject",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "solana.usdt",
        "block_hash": "BedBRW22DwzCRb4mwsBo3MR3wRZqdNWNDkiQXUHKqCf1",
        "block_height": "91",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "solana",
        "decimals": null,
        "event_data": {
          "action": "frozen",
          "authority": "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB",
          "inner_index": 1,
          "mint": "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB",
          "outer_index": 2,
          "program_id": "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA",
          "token_account": "So11111111111111111111111111111111111111112"
        },
        "event_id": "48842237ace5329c60f40aff0db9ea76eb355af3b6bcd3a5ccac1e13d2dcc4ee",
        "event_index": "instruction:2:inner:1",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "2rHdDSh4u3koSsf9zg85pY8u68RCYreYDtWJx2ZLXyFC9oVZZQEc3nFt3gyGeJ2eEVh5bQRnuSrxwrNERDcyTVx9"
      }
    }
  ]
}
```

## solana-usdt-freeze-unlock

**USDT · 解冻**　`solana.usdt.freeze`

读取 `event.event_data.action`，本例为 `thawed`。`matched_address` 是受影响的地址。

```json
{
  "schema_version": 1,
  "app_id": "app_6cbe346ff12099be186a6046ddd73a1b",
  "request_id": "df73228e4340aa0be2664945d0dcf56a2538d2743fca868db86aa43687e46b67",
  "notifications": [
    {
      "notification_id": "2dbed8d311f3e1609eb54e33af7839be8d9217127f7416979806c69c8067fbbb",
      "event_code": "solana.usdt.freeze",
      "transaction_type": "internal",
      "monitor_id": "monitor_733b3d226d442887acbd52eed51b344c",
      "matched_address": "11111111111111111111111111111111",
      "match_role": "subject",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "solana.usdt",
        "block_hash": "2HyHxujxtu2fCQgYFRpR8VyRbNCPHd6QUps1ZjJDtAVg",
        "block_height": "91",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "solana",
        "decimals": null,
        "event_data": {
          "action": "thawed",
          "authority": "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB",
          "inner_index": 1,
          "mint": "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB",
          "outer_index": 2,
          "program_id": "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA",
          "token_account": "So11111111111111111111111111111111111111112"
        },
        "event_id": "e290616f84167ad1c58abf98644f6f20ce1f1d9041385ca6bd8622fdf4eb0f88",
        "event_index": "instruction:2:inner:1",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "2dsQdxVLqAUfk5nADpQ1de2o2ghV5CEhYCzEDXmGQWAVkjKX1YvKn1bsXHsAUeSHoxdNBYfywznWVd4nQHr9z3bo"
      }
    }
  ]
}
```

## solana-usdt-income

**USDT转入**　`solana.usdt.income`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_6cbe346ff12099be186a6046ddd73a1b",
  "request_id": "4eebda55626048abf3ebc1b51b3b184d7ad82f01f9e89f13c253dadae8d46462",
  "notifications": [
    {
      "notification_id": "edcc505218a6b685598c3528fa71274013d319756efeabfca1f5b22728b42e3a",
      "event_code": "solana.usdt.income",
      "transaction_type": "internal",
      "monitor_id": "monitor_4217ce4a17a0dfbb47805eff3d53e08d",
      "matched_address": "So11111111111111111111111111111111111111112",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "72",
        "amount_usd": "0.000072",
        "asset_code": "solana.usdt",
        "block_hash": "CChE2Dp1SQJqFwKZbxX4D1jNCpzjvrDyyZsTc9VkTxSM",
        "block_height": "91",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "solana",
        "decimals": 6,
        "event_data": {
          "inner_index": 0,
          "mint": "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB",
          "outer_index": 0,
          "program_id": "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"
        },
        "event_id": "816d01579c13d5222e1ebbf1e2866d3e073a4ed013a6314db6dd3eb468c931f2",
        "event_index": "instruction:0:inner:0",
        "from_address": "11111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "So11111111111111111111111111111111111111112",
        "transaction_id": "5428uVBWJnpx4NXSNtJQSwiX8iE97x6htQPP798Dghs41AdQgq4hTPcvWx5brUQLQTcxx2waB2aPyT1L9fuYSf9p"
      }
    }
  ]
}
```

## solana-usdt-expense

**USDT转出**　`solana.usdt.expense`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_6cbe346ff12099be186a6046ddd73a1b",
  "request_id": "da98915fe8fc28953ba491212e51ca443c94c17f8d0871dbd063eb56468854a8",
  "notifications": [
    {
      "notification_id": "281d95353d12987ebadd36cfc9b892b3bfa3d2d2067bc2349b3d26e00844fd36",
      "event_code": "solana.usdt.expense",
      "transaction_type": "internal",
      "monitor_id": "monitor_733b3d226d442887acbd52eed51b344c",
      "matched_address": "11111111111111111111111111111111",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "72",
        "amount_usd": "0.000072",
        "asset_code": "solana.usdt",
        "block_hash": "9JJfTRYcyj1QQ2BikygaxKohASGDeKAErDhELpwWfdEV",
        "block_height": "91",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "solana",
        "decimals": 6,
        "event_data": {
          "inner_index": 0,
          "mint": "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB",
          "outer_index": 0,
          "program_id": "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"
        },
        "event_id": "cfb2942b292a0fd61f94d1f1a0298eae924750ed4b725a95aed0d473b8053b67",
        "event_index": "instruction:0:inner:0",
        "from_address": "11111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "So11111111111111111111111111111111111111112",
        "transaction_id": "3eodq6xcLaPfJrKZ2m8Yceni2yAp6R3dS5YxrG2VEystJDZkT3w964LG91mMzTWpFJZV17b9e1XeunwtwTtMctnk"
      }
    }
  ]
}
```

## solana-usdc-approval

**USDC发起授权**　`solana.usdc.approval`

监控的是持有人（发起方）。`amount_units` 是授权额度，零额度同样有效。

```json
{
  "schema_version": 1,
  "app_id": "app_6cbe346ff12099be186a6046ddd73a1b",
  "request_id": "082b8d48c0da7b844d27789716abcd9ad66bdd51294bffa552de792c12f2ac86",
  "notifications": [
    {
      "notification_id": "6a7fe505a4bbbfb3582ac2d50ae51c9eb223ea059c537bb59d0c3582a6a3bafd",
      "event_code": "solana.usdc.approval",
      "transaction_type": "internal",
      "monitor_id": "monitor_733b3d226d442887acbd52eed51b344c",
      "matched_address": "11111111111111111111111111111111",
      "match_role": "owner",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "0",
        "amount_usd": null,
        "asset_code": "solana.usdc",
        "block_hash": "6U6J6VN82aPNCT6AbDtGr2WgZcmXHdTahfRiV5R9b8mM",
        "block_height": "91",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "solana",
        "decimals": 6,
        "event_data": {
          "delegate": "So11111111111111111111111111111111111111112",
          "inner_index": 0,
          "mint": "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
          "outer_index": 1,
          "program_id": "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"
        },
        "event_id": "a98242ee28a18f31fc5eed67d1c863467e4500204226f8057be279c0a42c7a47",
        "event_index": "instruction:1:inner:0",
        "from_address": "11111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "So11111111111111111111111111111111111111112",
        "transaction_id": "4d7z5BUPD4PoPiVTCnGJfKGyF12PP4i3QQtqZPmz7XV7jpR54FCxvHfXcyzWPN647QcYJSXJ5fQ3WFzNWgcRBcYV"
      }
    }
  ]
}
```

## solana-usdc-approval_received

**USDC接受授权**　`solana.usdc.approval_received`

监控的是被授权的地址（接受方）。`amount_units` 是授权额度，零额度同样有效。

```json
{
  "schema_version": 1,
  "app_id": "app_6cbe346ff12099be186a6046ddd73a1b",
  "request_id": "51acb45b437978b9b285f6b6f0d9888f18e1b68024552db2b0563e51d01691d4",
  "notifications": [
    {
      "notification_id": "5312514bd6d9dff98c2f94f2f96a13a21caa4768aff0e875ecfedb001f9e6b6e",
      "event_code": "solana.usdc.approval_received",
      "transaction_type": "internal",
      "monitor_id": "monitor_4217ce4a17a0dfbb47805eff3d53e08d",
      "matched_address": "So11111111111111111111111111111111111111112",
      "match_role": "spender",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "0",
        "amount_usd": null,
        "asset_code": "solana.usdc",
        "block_hash": "6U6J6VN82aPNCT6AbDtGr2WgZcmXHdTahfRiV5R9b8mM",
        "block_height": "91",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "solana",
        "decimals": 6,
        "event_data": {
          "delegate": "So11111111111111111111111111111111111111112",
          "inner_index": 0,
          "mint": "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
          "outer_index": 1,
          "program_id": "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"
        },
        "event_id": "a98242ee28a18f31fc5eed67d1c863467e4500204226f8057be279c0a42c7a47",
        "event_index": "instruction:1:inner:0",
        "from_address": "11111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "So11111111111111111111111111111111111111112",
        "transaction_id": "4d7z5BUPD4PoPiVTCnGJfKGyF12PP4i3QQtqZPmz7XV7jpR54FCxvHfXcyzWPN647QcYJSXJ5fQ3WFzNWgcRBcYV"
      }
    }
  ]
}
```

## solana-usdc-freeze-lock

**USDC · 冻结**　`solana.usdc.freeze`

读取 `event.event_data.action`，本例为 `frozen`。`matched_address` 是受影响的地址。

```json
{
  "schema_version": 1,
  "app_id": "app_6cbe346ff12099be186a6046ddd73a1b",
  "request_id": "a5ddcb1f435e04e492cb7a5750f23fda2740672b943e2d34688654affa1f599d",
  "notifications": [
    {
      "notification_id": "4fc07a2d0ac2732192203f4e9d6a80cadc2a11314d8ba6b52a8386bc42dcf1a4",
      "event_code": "solana.usdc.freeze",
      "transaction_type": "internal",
      "monitor_id": "monitor_733b3d226d442887acbd52eed51b344c",
      "matched_address": "11111111111111111111111111111111",
      "match_role": "subject",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "solana.usdc",
        "block_hash": "5KxXTzcMN4wfLjBNsaYPVLuXu4dhtSFgLHyrAFRdFW8j",
        "block_height": "91",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "solana",
        "decimals": null,
        "event_data": {
          "action": "frozen",
          "authority": "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
          "inner_index": 1,
          "mint": "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
          "outer_index": 2,
          "program_id": "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA",
          "token_account": "So11111111111111111111111111111111111111112"
        },
        "event_id": "23c83596134ad68f094f13c3c2536bf2f15e75191dff6acbbffffc65d44ac647",
        "event_index": "instruction:2:inner:1",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "46vZjY1QccBbC6o5dALPLRYdWjhzR3dNE4v1dWuffJoRzNxQvzPutvTWJHRcUqL4AgdNHsSvjjL1xLzCEk7Vj9if"
      }
    }
  ]
}
```

## solana-usdc-freeze-unlock

**USDC · 解冻**　`solana.usdc.freeze`

读取 `event.event_data.action`，本例为 `thawed`。`matched_address` 是受影响的地址。

```json
{
  "schema_version": 1,
  "app_id": "app_6cbe346ff12099be186a6046ddd73a1b",
  "request_id": "85bdc91608eef5dd9e638971074b25d24c5e244c64ccdae83f681eff158fc4b7",
  "notifications": [
    {
      "notification_id": "8cc1591db5aaaf858ece1e02a354dbf4f5abfc0e3b8471a0e7b92849734bdef0",
      "event_code": "solana.usdc.freeze",
      "transaction_type": "internal",
      "monitor_id": "monitor_733b3d226d442887acbd52eed51b344c",
      "matched_address": "11111111111111111111111111111111",
      "match_role": "subject",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "solana.usdc",
        "block_hash": "3ZtDVAGkg8t632qwmXnSsrVkMiWATWSeXPR4kT1thjsE",
        "block_height": "91",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "solana",
        "decimals": null,
        "event_data": {
          "action": "thawed",
          "authority": "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
          "inner_index": 1,
          "mint": "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
          "outer_index": 2,
          "program_id": "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA",
          "token_account": "So11111111111111111111111111111111111111112"
        },
        "event_id": "14e9c311250859d620f3d87fdff65931e68e926b66da27cd2490d2e264e47c64",
        "event_index": "instruction:2:inner:1",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "4qcjHx94mftQKgtqNa9PbAm4cU1BwrX8LWELHLvPp6jP7QviSS7uCTW4AaHJ851HnAnvaRKK98qkK98hmFDFBnW7"
      }
    }
  ]
}
```

## solana-usdc-income

**USDC转入**　`solana.usdc.income`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_6cbe346ff12099be186a6046ddd73a1b",
  "request_id": "cbf7f5d2e25000c3d6addb996ce12d0a9de1fa1981aa9ffb796ae7939f5ef005",
  "notifications": [
    {
      "notification_id": "2efb9e652dee876ccd951122d06f6b3c83557986ea33cb895537e690060ff3a3",
      "event_code": "solana.usdc.income",
      "transaction_type": "internal",
      "monitor_id": "monitor_4217ce4a17a0dfbb47805eff3d53e08d",
      "matched_address": "So11111111111111111111111111111111111111112",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "72",
        "amount_usd": "0.000072",
        "asset_code": "solana.usdc",
        "block_hash": "E6fW8H74UkCxRXwMHoctdgH9w8NfiAuSsE5A4jmtNhjR",
        "block_height": "91",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "solana",
        "decimals": 6,
        "event_data": {
          "inner_index": 0,
          "mint": "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
          "outer_index": 0,
          "program_id": "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"
        },
        "event_id": "0327c8a655166d9719825ea81763609d0cee055cc82310bd62c14da6d4a6aedd",
        "event_index": "instruction:0:inner:0",
        "from_address": "11111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "So11111111111111111111111111111111111111112",
        "transaction_id": "5Zp3K7gb1UBGigKj7ZKdjhPJQbhy4MZVn3BUy52Vozax81t4sSy8V96ADbJ7joG1K6tMPCdcB6PRj1WxiibD856H"
      }
    }
  ]
}
```

## solana-usdc-expense

**USDC转出**　`solana.usdc.expense`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_6cbe346ff12099be186a6046ddd73a1b",
  "request_id": "0d5de0cbe1d5b5ab3ee8e7e772af8641e5815c81d1e02b83e8eff31f15ea4376",
  "notifications": [
    {
      "notification_id": "e5d633c98a3d63cd1b6258ab92e1243099a94e9bc45446b27ff44a56fbda68f8",
      "event_code": "solana.usdc.expense",
      "transaction_type": "internal",
      "monitor_id": "monitor_733b3d226d442887acbd52eed51b344c",
      "matched_address": "11111111111111111111111111111111",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "72",
        "amount_usd": "0.000072",
        "asset_code": "solana.usdc",
        "block_hash": "JDyU83MN5XmboziJpu1syXLBtUJamusJN1TdLBCoLUFu",
        "block_height": "91",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "solana",
        "decimals": 6,
        "event_data": {
          "inner_index": 0,
          "mint": "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
          "outer_index": 0,
          "program_id": "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"
        },
        "event_id": "e8474115dddc5d4292808b5bc2addcf055ad5b1c3009e3decec5327806290ea3",
        "event_index": "instruction:0:inner:0",
        "from_address": "11111111111111111111111111111111",
        "network": "mainnet",
        "to_address": "So11111111111111111111111111111111111111112",
        "transaction_id": "583KxrY3umuYBe74hjswVSvLmLPaQGRPqnGS8XPL7GftTE7SsDSAyzD9yckuDaTW6B9jkEhSRKTXJAqZFYEpA6ZN"
      }
    }
  ]
}
```
