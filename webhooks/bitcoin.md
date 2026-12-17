# BITCOIN · Webhook 通知示例

以下为独立的模拟回调正文。示例地址、编号和估值仅供解析测试。实际投递可合并多条通知，验签请使用收到的原始字节。

[返回事件目录](../API.md#bitcoin)

## bitcoin-btc-income

**BTC转入**　`bitcoin.btc.income`

按 `event.event_index` 区分输入和输出。`amount_units` 单位为聪。

```json
{
  "schema_version": 1,
  "app_id": "app_12dbeb80e14a555285c851751c9f0c41",
  "request_id": "e1e1b5665e1e59760265a5f903d8641354f3ddd63b6922e61d3b9da3fe95b52e",
  "notifications": [
    {
      "notification_id": "d5043ab3fac7d403b792371b4363d1ae204a2eed8d692f2fa3108faa569c1ee1",
      "event_code": "bitcoin.btc.income",
      "transaction_type": "normal",
      "monitor_id": "monitor_8a8b7f3a5bdd84a338f9322721508cb5",
      "matched_address": "1BitcoinEaterAddressDontSendf59kuE",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "99000",
        "amount_usd": "59.4",
        "asset_code": "bitcoin.btc",
        "block_hash": "2be7d2049debeb7ef3fd025870405c7cdf8765146ffafc00cd0a43debb104ca0",
        "block_height": "91",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "bitcoin",
        "decimals": 8,
        "event_data": {
          "vout_index": 0
        },
        "event_id": "f948cd4f1041a0b20b424bf649a106d0b0703c7fed76a4d03b64968ddec120b2",
        "event_index": "vout:0",
        "from_address": null,
        "network": "mainnet",
        "to_address": "1BitcoinEaterAddressDontSendf59kuE",
        "transaction_id": "3082b0d829307755505f159e7864b109e0bef7ec35374b4eae1abda1d1eb057c"
      }
    }
  ]
}
```

## bitcoin-btc-expense

**BTC转出**　`bitcoin.btc.expense`

按 `event.event_index` 区分输入和输出。`amount_units` 单位为聪。

```json
{
  "schema_version": 1,
  "app_id": "app_12dbeb80e14a555285c851751c9f0c41",
  "request_id": "12b6c9399bb096da51291aac0fad1e331e350f5972835efeaca496d21713b9a0",
  "notifications": [
    {
      "notification_id": "d206beec9462f2c0aecb719b334a6b0fefb90d730fe67921c0b137d4220581e6",
      "event_code": "bitcoin.btc.expense",
      "transaction_type": "normal",
      "monitor_id": "monitor_015315824d8bf95c0d50f7fa03efac68",
      "matched_address": "1BoatSLRHtKNngkdXEeobR76b53LETtpyT",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "100000",
        "amount_usd": "60",
        "asset_code": "bitcoin.btc",
        "block_hash": "6ed71f735f561f1d0a8f39781d13aae3c5bf3aa3d9e1d8160e67d89a4c0f3a2f",
        "block_height": "91",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "bitcoin",
        "decimals": 8,
        "event_data": {
          "prev_txid": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
          "prev_vout": 1,
          "vin_index": 0
        },
        "event_id": "e650ffaca1935bbb09180c591677c3321d7b90b2b865a3eacf41061ac1648202",
        "event_index": "vin:0",
        "from_address": "1BoatSLRHtKNngkdXEeobR76b53LETtpyT",
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "cc1fef9b758fa16abcddd98a93c745bc4d1a338064b7774a1d270e695e422481"
      }
    }
  ]
}
```
