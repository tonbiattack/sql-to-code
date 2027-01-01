# 05 INNER JOIN — 2つの入力の内部結合

- 難易度: 初級
- 学習目標: キーによる結合、未一致行の除外、ハッシュ結合の考え方を理解する

## SQL

```sql
SELECT o.id AS order_id, c.name AS customer_name
FROM orders AS o
INNER JOIN customers AS c
  ON o.customer_id = c.id
ORDER BY o.id, c.name;
```

## テーブルとGoの型

| テーブル | Goの型 | 列 |
| --- | --- | --- |
| `orders` | `Order` | `ID`（id）、`CustomerID`（customer_id） |
| `customers` | `Customer` | `ID`（id）、`Name`（name） |

出力の1行は `OrderCustomer` です。

## 実装する関数

```go
func Join(orders []Order, customers []Customer) []OrderCustomer
```

## 入出力例

- orders: `(101, 1)`, `(102, 2)`, `(103, 9)`
- customers: `(1, "Aki")`, `(2, "Ren")`

出力（`order_id` 昇順）: `(101, "Aki")`, `(102, "Ren")`

## 仕様

- `orders.customer_id = customers.id` の行だけを結合する。
- 対応する顧客がない注文（例: customer_id = 9）は出力しない。
- 注文がない顧客も出力しない。
- 顧客IDが同じ行が複数ある場合は、注文ごとにすべての組み合わせを出力する（入力の重複を保持する）。
- 出力は `order_id` 昇順、同じ注文IDなら `customer_name` 昇順。
- 空入力では空の結果を返す。
- 入力を変更しない。

## 制約

- 顧客IDは一意という前提は置かない（重複テストあり）。顧客が1件だけ一致する通常ケースは `ID` が一意な場合。
- 標準ライブラリのみ使用する。DB・SQLエンジン・ORMへの委譲は不可。
- 計算量の目安: ハッシュ結合なら平均 O(N + M + K)（Kは結果件数）。ただしソートに O(K log K) が加わる。

## テスト

```sh
go test ./exercises/05-inner-join
```

## 解答・解説

[solutions/05-inner-join/README.md](../../solutions/05-inner-join/README.md)
