# 10 INTERSECT / EXCEPT — 集合の積と差

- 難易度: 初級
- 学習目標: 集合の積（両方にある）と差（左にだけある）の実装、重複除去の扱いを理解する

## SQL

```sql
-- 積: 両方に現れる名前
SELECT name FROM customers
INTERSECT
SELECT name FROM suppliers;

-- 差: customers にだけ現れる名前
SELECT name FROM customers
EXCEPT
SELECT name FROM suppliers;
```

## 入力と出力

- 入力: `customers` と `suppliers` の名前スライス（`[]string`）
- 出力: 名前のスライス（`[]string`）

## 実装する関数

```go
func IntersectNames(customers, suppliers []string) []string
func ExceptNames(customers, suppliers []string) []string
```

## 入出力例

- customers: `Aki`, `Ren`
- suppliers: `Ren`, `Mika`

`IntersectNames` の出力: `Ren`

`ExceptNames` の出力: `Aki`

## 仕様

- `IntersectNames` は両方の入力に含まれる名前を返す。
- `ExceptNames` は `customers` に含まれ、`suppliers` に含まれない名前を返す。
- どちらも結果の重複は除去する（各入力内の重複も含む）。`EXCEPT ALL` は扱わない。
- 結果の順序は問わない。テストは多重集合として比較する。
- 空入力では空の結果を返す（`suppliers` が空なら `ExceptNames` は `customers` の重複除去結果）。
- 入力を変更しない。

## 制約

- 標準ライブラリのみ使用する。DB・SQLエンジン・ORMへの委譲は不可。
- 計算量の目安: 時間 O(N + M)、追加メモリ O(N + M)。

## テスト

```sh
go test ./exercises/10-intersect-except
```

## 解答・解説

[solutions/10-intersect-except/README.md](../../solutions/10-intersect-except/README.md)
