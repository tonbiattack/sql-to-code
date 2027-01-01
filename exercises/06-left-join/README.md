# 06 LEFT JOIN — 未一致の行を残す外部結合

- 難易度: 初級
- 学習目標: 外部結合の意味、一致しない行に生じる NULL、1対多の重複を理解する

## SQL

```sql
SELECT c.id AS customer_id, c.name AS customer_name, o.id AS order_id
FROM customers AS c
LEFT JOIN orders AS o ON o.customer_id = c.id
ORDER BY c.id, o.id;
```

## テーブルとGoの型

| テーブル | Goの型 | 列 |
| --- | --- | --- |
| `customers` | `Customer` | `ID`（id）、`Name`（name） |
| `orders` | `Order` | `ID`（id）、`CustomerID`（customer_id、NOT NULL） |

出力の1行は `CustomerOrder` です。`OrderID` は `*int` で、一致する注文がない場合は `nil`（SQLのNULL）になります。

## 実装する関数

```go
func LeftJoin(customers []Customer, orders []Order) []CustomerOrder
```

## 入出力例

- customers: `(1, "Aki")`, `(2, "Ren")`
- orders: `(101, 1)`

出力（`customer_id` 昇順、`order_id` 昇順・NULLは最後）:

| customer_id | customer_name | order_id |
| --- | --- | --- |
| 1 | Aki | 101 |
| 2 | Ren | NULL（`nil`） |

## 仕様

- 顧客は必ず1行以上出力する。注文が一致しない顧客は `OrderID = nil` の1行を出す。
- 注文が複数一致する顧客は、注文の数だけ行を出力する（1対多）。
- どの顧客にも一致しない注文は無視する。
- 顧客が重複している場合は、その重複も保持する（入力の行数分だけ結合する）。
- `orders.customer_id` は NOT NULL とする。NULL同士の結合はこの課題では扱わない。
- 並び順は `customer_id` 昇順、次に `order_id` 昇順。`order_id` がNULLの行は同じ顧客の一致行より後に置く（PostgreSQLの `NULLS LAST` に合わせる）。
- 空入力では空の結果を返す。
- 入力を変更しない。

## 制約

- 標準ライブラリのみ使用する。DB・SQLエンジン・ORMへの委譲は不可。
- 計算量の目安: ハッシュ結合なら平均 O(N + M + K)、ソートに O(K log K)（Kは結果件数）。

## テスト

```sh
go test ./exercises/06-left-join
```

## 解答・解説

[solutions/06-left-join/README.md](../../solutions/06-left-join/README.md)
