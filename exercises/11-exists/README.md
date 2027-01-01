# 11 EXISTS / NOT EXISTS — 関連行の有無で絞り込む

- 難易度: 初級
- 学習目標: 相関サブクエリの意味と、Semi Join / Anti Join を集合で実装する方法を理解する

## SQL

```sql
-- 注文が1件以上ある顧客
SELECT c.id, c.name
FROM customers AS c
WHERE EXISTS (SELECT 1 FROM orders AS o WHERE o.customer_id = c.id)
ORDER BY c.id;

-- 注文が1件もない顧客
SELECT c.id, c.name
FROM customers AS c
WHERE NOT EXISTS (SELECT 1 FROM orders AS o WHERE o.customer_id = c.id)
ORDER BY c.id;
```

## テーブルとGoの型

| テーブル | Goの型 | 列 |
| --- | --- | --- |
| `customers` | `Customer` | `ID`（id）、`Name`（name） |
| `orders` | `Order` | `ID`（id）、`CustomerID`（customer_id） |

## 実装する関数

```go
func CustomersWithOrders(customers []Customer, orders []Order) []Customer
func CustomersWithoutOrders(customers []Customer, orders []Order) []Customer
```

## 入出力例

- customers: `(3, Mika)`, `(1, Aki)`, `(2, Ren)`
- orders: `(101, 1)`, `(102, 1)`, `(103, 2)`

`CustomersWithOrders` の出力（`id` 昇順）: `(1, Aki)`, `(2, Ren)`

`CustomersWithoutOrders` の出力（`id` 昇順）: `(3, Mika)`

## 仕様

- `EXISTS` は「関連する注文が1件でもあるか」だけを見る。注文が複数あっても顧客は1行だけ出力する。
- `NOT EXISTS` は関連する注文が1件もない顧客を返す。
- どの顧客にも対応しない注文は無視する。
- 結果は `ID` の昇順。IDは一意という制約を置く。
- 空入力では空の結果を返す。
- 入力を変更しない。

## 制約

- 標準ライブラリのみ使用する。DB・SQLエンジン・ORMへの委譲は不可。
- 計算量の目安: 注文の `CustomerID` を集合にすれば時間 O(N + M)、追加メモリ O(M)。

## テスト

```sh
go test ./exercises/11-exists
```

## 解答・解説

[solutions/11-exists/README.md](../../solutions/11-exists/README.md)
