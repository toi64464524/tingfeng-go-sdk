# TON · Webhook 通知示例

以下为独立的模拟回调正文。示例地址、编号和估值仅供解析测试。实际投递可合并多条通知，验签请使用收到的原始字节。

[返回事件目录](../API.md#ton)

## ton-gram-income

**GRAM（TON）转入**　`ton.gram.income`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_3cd086a86e4509865b1aeeba9a4ceb45",
  "request_id": "1fdc5232b657e54e0cde7df943fbcb2e476a23f436a1459d79deccddb10b7fb1",
  "notifications": [
    {
      "notification_id": "d5c7cf5d54c6a6ce47317fc8661d1a12defa6a0951b841f225f57cea2d4c924e",
      "event_code": "ton.gram.income",
      "transaction_type": "normal",
      "monitor_id": "monitor_4a5c1a390a939ad6c0d3377e6a23987b",
      "matched_address": "EQAiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIp3C",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "1500000000",
        "amount_usd": "3",
        "asset_code": "ton.gram",
        "block_hash": "25b0bfeed8f59e6cfc533f8fe565ce53fd76834346f0c6abcf7034d4338c8054",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ton",
        "decimals": 9,
        "event_data": {
          "bounced": false,
          "logical_time": "100000000001",
          "native_symbol": "TON"
        },
        "event_id": "9aa6e6829a2689e788b6ce660de22ee709b1a7e2618761762e6ba43b8bcaf74f",
        "event_index": "message:6666666666666666666666666666666666666666666666666666666666666666",
        "from_address": "EQAREREREREREREREREREREREREREREREREREREREREREeYT",
        "network": "mainnet",
        "to_address": "EQAiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIp3C",
        "transaction_id": "5500d9a018e143561ff9dc2ba7f405e283da5281e0fb2d4068e04f7865c71487"
      }
    }
  ]
}
```

## ton-gram-expense

**GRAM（TON）转出**　`ton.gram.expense`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_3cd086a86e4509865b1aeeba9a4ceb45",
  "request_id": "9800ca1d9221390d3f4753517c769022e6be3c31de9ac0ce6893dece4f34d23d",
  "notifications": [
    {
      "notification_id": "43bf85305e4ad927ff520ad9955092960ce46c11728059202be726cc4f85a968",
      "event_code": "ton.gram.expense",
      "transaction_type": "normal",
      "monitor_id": "monitor_fe288518016f8031d3b7decf27700c48",
      "matched_address": "EQAREREREREREREREREREREREREREREREREREREREREREeYT",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "1500000000",
        "amount_usd": "3",
        "asset_code": "ton.gram",
        "block_hash": "003d86a4d479867c8ba60a4fecd1aa9fc161f8b4b9f22f95ce54990239c7583e",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ton",
        "decimals": 9,
        "event_data": {
          "bounced": false,
          "logical_time": "100000000001",
          "native_symbol": "TON"
        },
        "event_id": "1c3fff0d34d600552e9470396682ba3e5805db4ebcd8da251574daff89149de5",
        "event_index": "message:6666666666666666666666666666666666666666666666666666666666666666",
        "from_address": "EQAREREREREREREREREREREREREREREREREREREREREREeYT",
        "network": "mainnet",
        "to_address": "EQAiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIp3C",
        "transaction_id": "b898381f19852c27c3b349b8151e357bb0a7513725acb4c328a46fda6bad7588"
      }
    }
  ]
}
```

## ton-usdt-freeze-lock

**USDT · 冻结**　`ton.usdt.freeze`

读取 `event.event_data.action`，本例为 `blacklisted`。`matched_address` 是受影响的地址。

```json
{
  "schema_version": 1,
  "app_id": "app_3cd086a86e4509865b1aeeba9a4ceb45",
  "request_id": "ce48d67f72b3db53f3d6b6a7e6da998f27a2e8a492fa89c0e70f29bb9ad3ca76",
  "notifications": [
    {
      "notification_id": "407a4b768b15905b5b375fe85fb6569d2bc18381c256666e435c89ab561bf2d9",
      "event_code": "ton.usdt.freeze",
      "transaction_type": "normal",
      "monitor_id": "monitor_4a5c1a390a939ad6c0d3377e6a23987b",
      "matched_address": "EQAiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIp3C",
      "match_role": "subject",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "ton.usdt",
        "block_hash": "cc090102fb89dd1816bcaddb31d1a80fc55a92d293a61ba6708b8209c774d2a0",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ton",
        "decimals": 6,
        "event_data": {
          "action": "blacklisted",
          "jetton_master": "EQCxE6mUtQJKFnGfaROTKOt1lZbDiiX1kCixRv7Nw2Id_sDs",
          "jetton_wallet": "EQAzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzM7SN",
          "logical_time": "100000000001",
          "query_id": "2",
          "receive_locked": true,
          "send_locked": true,
          "status": 3
        },
        "event_id": "f86910957425a0951348cbab1e4957b0706d89c3aac50edab7be2392a9946760",
        "event_index": "jetton:6666666666666666666666666666666666666666666666666666666666666666",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "980a8bc18abcdeed0aa1de3d9ec2b763431f2249465fdd1ecb20f94420d41727"
      }
    }
  ]
}
```

## ton-usdt-freeze-unlock

**USDT · 解冻**　`ton.usdt.freeze`

读取 `event.event_data.action`，本例为 `unblacklisted`。`matched_address` 是受影响的地址。

```json
{
  "schema_version": 1,
  "app_id": "app_3cd086a86e4509865b1aeeba9a4ceb45",
  "request_id": "b7ad08689c3db16a5eec78e7f37c382626113807f7a45d899eecc39765e19898",
  "notifications": [
    {
      "notification_id": "cc6a496546aaf84e8059fd5c82dffd965a4541decaa512e7059368c4e227fedc",
      "event_code": "ton.usdt.freeze",
      "transaction_type": "normal",
      "monitor_id": "monitor_4a5c1a390a939ad6c0d3377e6a23987b",
      "matched_address": "EQAiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIp3C",
      "match_role": "subject",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "ton.usdt",
        "block_hash": "51fa106f20949d15af24d98d1405e8334b856e91c7da2232e1e4fbce3674d0e1",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ton",
        "decimals": 6,
        "event_data": {
          "action": "unblacklisted",
          "jetton_master": "EQCxE6mUtQJKFnGfaROTKOt1lZbDiiX1kCixRv7Nw2Id_sDs",
          "jetton_wallet": "EQAzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzM7SN",
          "logical_time": "100000000001",
          "query_id": "2",
          "receive_locked": false,
          "send_locked": false,
          "status": 0
        },
        "event_id": "b0d2b3d22ed2ae6924129b22f609cca849cd2f95d18dcd6c807bda471275b549",
        "event_index": "jetton:6666666666666666666666666666666666666666666666666666666666666666",
        "from_address": null,
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "0602a9d0f260906a87b95a5affd5a283641fcb51096b70bae2de4cde77a6fccb"
      }
    }
  ]
}
```

## ton-usdt-income

**USDT转入**　`ton.usdt.income`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_3cd086a86e4509865b1aeeba9a4ceb45",
  "request_id": "9255f4c2d2264419e7727df9f75c62d821a0c6bdc93be9d21cc79dd49e34c3a5",
  "notifications": [
    {
      "notification_id": "6ece24b893ecd982f5920279cac29eceaf98c73a36ae00a15582b649bb2564f9",
      "event_code": "ton.usdt.income",
      "transaction_type": "internal",
      "monitor_id": "monitor_4a5c1a390a939ad6c0d3377e6a23987b",
      "matched_address": "EQAiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIp3C",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "1000000",
        "amount_usd": "1",
        "asset_code": "ton.usdt",
        "block_hash": "b03ca35047ff103f5b6595303dd34da7d068c3a1464817463b9eb4a6c748693b",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ton",
        "decimals": 6,
        "event_data": {
          "jetton_master": "EQCxE6mUtQJKFnGfaROTKOt1lZbDiiX1kCixRv7Nw2Id_sDs",
          "jetton_wallet": "EQAzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzM7SN",
          "logical_time": "100000000001",
          "query_id": "1"
        },
        "event_id": "bee741eac2e801e4345d379e60bfdf4445b3adeaeb1e8d6ad0547e18e54358fd",
        "event_index": "jetton:6666666666666666666666666666666666666666666666666666666666666666",
        "from_address": "EQAREREREREREREREREREREREREREREREREREREREREREeYT",
        "network": "mainnet",
        "to_address": "EQAiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIp3C",
        "transaction_id": "2ce2451192302a34a3c2bc1bcc6a93b6a04c7d80052056e7a6b3d7c2074cdaa9"
      }
    }
  ]
}
```

## ton-usdt-expense

**USDT转出**　`ton.usdt.expense`

用 `amount_units` 除以 10 的 `decimals` 次方得到原币数量。`amount_usd` 仅供估值。

```json
{
  "schema_version": 1,
  "app_id": "app_3cd086a86e4509865b1aeeba9a4ceb45",
  "request_id": "4a0b27f579ec9af0e5696641615beb2051cf352e61619ba925a731515ae5a6d4",
  "notifications": [
    {
      "notification_id": "22c4981e8c3a30c82da20705f6930002ae59c89982e0bd7ed638fa73471b2f51",
      "event_code": "ton.usdt.expense",
      "transaction_type": "normal",
      "monitor_id": "monitor_fe288518016f8031d3b7decf27700c48",
      "matched_address": "EQAREREREREREREREREREREREREREREREREREREREREREeYT",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": "1000000",
        "amount_usd": "1",
        "asset_code": "ton.usdt",
        "block_hash": "ab4913fad23a01323e2f6681ca7c3056f6b915a046e7989f8c628bd6a2a2b5aa",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ton",
        "decimals": 6,
        "event_data": {
          "jetton_master": "EQCxE6mUtQJKFnGfaROTKOt1lZbDiiX1kCixRv7Nw2Id_sDs",
          "jetton_wallet": "EQAzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzM7SN",
          "logical_time": "100000000001",
          "query_id": "7"
        },
        "event_id": "b7face7e1c0ca35f9e9647abc568696fb35f55c6db64e4ada88ada737ef6f750",
        "event_index": "jetton:6666666666666666666666666666666666666666666666666666666666666666",
        "from_address": "EQAREREREREREREREREREREREREREREREREREREREREREeYT",
        "network": "mainnet",
        "to_address": "EQAiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIp3C",
        "transaction_id": "35f96e822ff9f8cde0b2bfdd72d32a80e46f60050fc60e71d4783ca2b8b4cd28"
      }
    }
  ]
}
```

## ton-anonymous_phone-income

**匿名手机号转入**　`ton.anonymous_phone.income`

通过 `event.event_data.nft_item_address` 定位藏品。NFT 转移与上架拍卖属于普通交易。

```json
{
  "schema_version": 1,
  "app_id": "app_3cd086a86e4509865b1aeeba9a4ceb45",
  "request_id": "b176c364602bf12153f9247e8fffe546f9ee1fd9fdd3088bdd0b96115e779e07",
  "notifications": [
    {
      "notification_id": "a6482ca1ec2c064a0ff850d90b1c16e6f0aa199956ab3c893205037acd3270f1",
      "event_code": "ton.anonymous_phone.income",
      "transaction_type": "normal",
      "monitor_id": "monitor_4a5c1a390a939ad6c0d3377e6a23987b",
      "matched_address": "EQAiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIp3C",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "ton.anonymous_phone",
        "block_hash": "4b14b268bfe27a2d54140f5ea4537ed830746c8c3df0024f5953a80394f353be",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ton",
        "decimals": null,
        "event_data": {
          "collection_address": "EQAOQdwdw8kGftJCSFgOErM1mBjYPe4DBPq8-AhF6vr9si5N",
          "logical_time": "1001",
          "name": "88812345678",
          "nft_index": "123",
          "nft_item_address": "EQCqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqseb",
          "quantity": "1",
          "query_id": "7"
        },
        "event_id": "0a7a8d2017f8e30b631a3ac63b16df0fd5be34070f0d721a21b32c50ac9a4195",
        "event_index": "nft:transfer:6969696969696969696969696969696969696969696969696969696969696969",
        "from_address": "EQAREREREREREREREREREREREREREREREREREREREREREeYT",
        "network": "mainnet",
        "to_address": "EQAiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIp3C",
        "transaction_id": "4775b5ecb18225d672d7021506947dc9b6c84ce33c0b0a34eeca49b8b7659773"
      }
    }
  ]
}
```

## ton-anonymous_phone-expense

**匿名手机号转出**　`ton.anonymous_phone.expense`

通过 `event.event_data.nft_item_address` 定位藏品。NFT 转移与上架拍卖属于普通交易。

```json
{
  "schema_version": 1,
  "app_id": "app_3cd086a86e4509865b1aeeba9a4ceb45",
  "request_id": "10c2811eab1b76ac50cb504bda64a5a98efbfd02ca0e3a312f77bd226540e735",
  "notifications": [
    {
      "notification_id": "dbfc88d78a11b1283afb3683379784e31ab6a3cb49b695282828e11a2842b1dd",
      "event_code": "ton.anonymous_phone.expense",
      "transaction_type": "normal",
      "monitor_id": "monitor_fe288518016f8031d3b7decf27700c48",
      "matched_address": "EQAREREREREREREREREREREREREREREREREREREREREREeYT",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "ton.anonymous_phone",
        "block_hash": "5560053ca7e5044ad422eaf18088b63b08ab45f05608956bb0682e2a8d06acf4",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ton",
        "decimals": null,
        "event_data": {
          "collection_address": "EQAOQdwdw8kGftJCSFgOErM1mBjYPe4DBPq8-AhF6vr9si5N",
          "logical_time": "1001",
          "name": "88812345678",
          "nft_index": "123",
          "nft_item_address": "EQCqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqseb",
          "quantity": "1",
          "query_id": "7"
        },
        "event_id": "8b0a0b0725c3aa6b3cf9950f2f3a5008e099ab88038f92eeb9c79744bce314d9",
        "event_index": "nft:transfer:6969696969696969696969696969696969696969696969696969696969696969",
        "from_address": "EQAREREREREREREREREREREREREREREREREREREREREREeYT",
        "network": "mainnet",
        "to_address": "EQAiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIp3C",
        "transaction_id": "ae6f6990f878bfcd62eb60c5c467a774909a588a7de0a22bf622145b2af95db9"
      }
    }
  ]
}
```

## ton-anonymous_phone-auction_start

**匿名手机号开始上架拍卖**　`ton.anonymous_phone.auction_start`

通过 `event.event_data.nft_item_address` 定位藏品。NFT 转移与上架拍卖属于普通交易。

```json
{
  "schema_version": 1,
  "app_id": "app_3cd086a86e4509865b1aeeba9a4ceb45",
  "request_id": "ef9bf0dcf545fa2f42f7f7b4c052e5168e517666a7e3817b20fc71c85f04d9e7",
  "notifications": [
    {
      "notification_id": "842b8c94e2f6305959fe207c74d409a983b66b9ab0013c7f9befc698b4d94e2c",
      "event_code": "ton.anonymous_phone.auction_start",
      "transaction_type": "normal",
      "monitor_id": "monitor_fe288518016f8031d3b7decf27700c48",
      "matched_address": "EQAREREREREREREREREREREREREREREREREREREREREREeYT",
      "match_role": "subject",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "ton.anonymous_phone",
        "block_hash": "0cbd1f2a8b7ed10aa910586aa4047ce4e18f98fd3b0a9886b3be94aa39359a05",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ton",
        "decimals": null,
        "event_data": {
          "action": "auction_start",
          "collection_address": "EQAOQdwdw8kGftJCSFgOErM1mBjYPe4DBPq8-AhF6vr9si5N",
          "logical_time": "1001",
          "name": "88812345678",
          "nft_index": "123",
          "nft_item_address": "EQCqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqseb",
          "quantity": "1",
          "query_id": "12"
        },
        "event_id": "a26596891aeee924fb8173d61d5a4b8139b5c11f54421167aca397137dd648fb",
        "event_index": "nft:auction_start:6969696969696969696969696969696969696969696969696969696969696969",
        "from_address": "EQAREREREREREREREREREREREREREREREREREREREREREeYT",
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "036827ce5bb4a5040eb01d4c875faaf531ebaca1832ff88caebb1b023811f440"
      }
    }
  ]
}
```

## ton-anonymous_username-income

**匿名用户名转入**　`ton.anonymous_username.income`

通过 `event.event_data.nft_item_address` 定位藏品。NFT 转移与上架拍卖属于普通交易。

```json
{
  "schema_version": 1,
  "app_id": "app_3cd086a86e4509865b1aeeba9a4ceb45",
  "request_id": "34e3a6908103630c163d89dee87c01ae91bbb05c2c2b4ed7fb7f111b60558752",
  "notifications": [
    {
      "notification_id": "64b542ccaadbbc17418af1cd2f5d6855097b5b28fafaf346ca49056fcbd9fcb4",
      "event_code": "ton.anonymous_username.income",
      "transaction_type": "normal",
      "monitor_id": "monitor_4a5c1a390a939ad6c0d3377e6a23987b",
      "matched_address": "EQAiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIp3C",
      "match_role": "receiver",
      "direction": "incoming",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "ton.anonymous_username",
        "block_hash": "f593e42632cd2c5956f55021d60073da676a1cf2dc4b8b196ee74193b0ab94fa",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ton",
        "decimals": null,
        "event_data": {
          "collection_address": "EQCA14o1-VWhS2efqoh_9M1b_A9DtKTuoqfmkn83AbJzwnPi",
          "logical_time": "1001",
          "name": "andy_username",
          "nft_index": "123",
          "nft_item_address": "EQCqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqseb",
          "quantity": "1",
          "query_id": "7"
        },
        "event_id": "75531dd58ec045df7b355d9c82abb5c222cadd0c4663701b95fcfb17b53c3e45",
        "event_index": "nft:transfer:6969696969696969696969696969696969696969696969696969696969696969",
        "from_address": "EQAREREREREREREREREREREREREREREREREREREREREREeYT",
        "network": "mainnet",
        "to_address": "EQAiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIp3C",
        "transaction_id": "a10e9c88075482438c0f1f2e2ecece835e37427ffd3eff67b024f554e60448f8"
      }
    }
  ]
}
```

## ton-anonymous_username-expense

**匿名用户名转出**　`ton.anonymous_username.expense`

通过 `event.event_data.nft_item_address` 定位藏品。NFT 转移与上架拍卖属于普通交易。

```json
{
  "schema_version": 1,
  "app_id": "app_3cd086a86e4509865b1aeeba9a4ceb45",
  "request_id": "cf80fb7600274951c0767ec2858ee35b64469eca33c0e6acd1dd41e3e25f7a73",
  "notifications": [
    {
      "notification_id": "18a33f5deb6f7dd4a3736b27bd47644707e73cf5f68724d18bc1f68382a6ad2f",
      "event_code": "ton.anonymous_username.expense",
      "transaction_type": "normal",
      "monitor_id": "monitor_fe288518016f8031d3b7decf27700c48",
      "matched_address": "EQAREREREREREREREREREREREREREREREREREREREREREeYT",
      "match_role": "sender",
      "direction": "outgoing",
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "ton.anonymous_username",
        "block_hash": "65c442e9b72533c098ef5737e9af57579290541a4d1920741bca0620fa7f35f7",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ton",
        "decimals": null,
        "event_data": {
          "collection_address": "EQCA14o1-VWhS2efqoh_9M1b_A9DtKTuoqfmkn83AbJzwnPi",
          "logical_time": "1001",
          "name": "andy_username",
          "nft_index": "123",
          "nft_item_address": "EQCqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqseb",
          "quantity": "1",
          "query_id": "7"
        },
        "event_id": "28bc771a848c5359ed9ea38a1baeb32aba212399171f2d28fbc958723ffb0efa",
        "event_index": "nft:transfer:6969696969696969696969696969696969696969696969696969696969696969",
        "from_address": "EQAREREREREREREREREREREREREREREREREREREREREREeYT",
        "network": "mainnet",
        "to_address": "EQAiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIiIp3C",
        "transaction_id": "458c67e7910c7c4558bbb3a77287a97a942c8825bf3996415f1320001481f36d"
      }
    }
  ]
}
```

## ton-anonymous_username-auction_start

**匿名用户名开始上架拍卖**　`ton.anonymous_username.auction_start`

通过 `event.event_data.nft_item_address` 定位藏品。NFT 转移与上架拍卖属于普通交易。

```json
{
  "schema_version": 1,
  "app_id": "app_3cd086a86e4509865b1aeeba9a4ceb45",
  "request_id": "7cbaa3506a842f44fc637ab4228496454e5d9195a494deb034d391305c3ae796",
  "notifications": [
    {
      "notification_id": "f99838eac67b1355901fc12b16b0bdbe46526c5e749be3309215aa365ce649f1",
      "event_code": "ton.anonymous_username.auction_start",
      "transaction_type": "normal",
      "monitor_id": "monitor_fe288518016f8031d3b7decf27700c48",
      "matched_address": "EQAREREREREREREREREREREREREREREREREREREREREREeYT",
      "match_role": "subject",
      "direction": null,
      "custom_reference": "customer-42",
      "rule_version": "1",
      "created_at": "2026-12-01T00:00:02.000Z",
      "event": {
        "amount_units": null,
        "amount_usd": null,
        "asset_code": "ton.anonymous_username",
        "block_hash": "ab21a78fd2c7fc7c348c1e15b691927bacafd2ece92a978ebcdfadd85586c466",
        "block_height": "100",
        "block_time": "2026-12-01T00:00:00.000Z",
        "chain": "ton",
        "decimals": null,
        "event_data": {
          "action": "auction_start",
          "collection_address": "EQCA14o1-VWhS2efqoh_9M1b_A9DtKTuoqfmkn83AbJzwnPi",
          "logical_time": "1001",
          "name": "andy_username",
          "nft_index": "123",
          "nft_item_address": "EQCqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqseb",
          "quantity": "1",
          "query_id": "12"
        },
        "event_id": "d5cad5d894d3dc142baf7d758a1e1f11039fb23dfae71c8aea482817f2cdd3fb",
        "event_index": "nft:auction_start:6969696969696969696969696969696969696969696969696969696969696969",
        "from_address": "EQAREREREREREREREREREREREREREREREREREREREREREeYT",
        "network": "mainnet",
        "to_address": null,
        "transaction_id": "9ed7cf6e947d505a17bb8489d2bd52c801a9162957c5cd921ed07ffbc1ba434a"
      }
    }
  ]
}
```
