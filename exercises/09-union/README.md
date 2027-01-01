# 09 UNION / UNION ALL — 結果集合を統合

- 難易度: 初級
- 学習目標: UNIONの重複除去と、UNION ALLが重複を保持する違いを理解する

## SQL

```sql
-- 重複を除いて統合
SELECT name FROM customers
UNION
SELECT name FROM suppliers;

-- 重複を保持して統合
SELECT name FROM customers
UNION ALL
SELECT name FROM suppliers;
```

## 入力と出力

- 入力: `customers` と `suppliers` の名前スライス（`[]string`）
- 出力: 名前のスライス（`[]string`）

## 実装する関数

```go
func UnionNames(customers, suppliers []string) []string
func UnionAllNames(customers, suppliers []string) []string
```

## 入出力例

- customers: `Aki`, `Ren`
- suppliers: `Ren`, `Mika`

`UnionNames` の出力（順序は問わない）: `Aki`, `Ren`, `Mika`

`UnionAllNames` の出力（順序は問わない）: `Aki`, `Ren`, `Ren`, `Mika`

## 仕様

- `UnionNames` は両入力に現れる名前の集合を返す。各入力内の重複も、入力間の重複も1つにまとめる。
- `UnionAllNames` は両入力を連結した結果を返す。重複は除去しない。
- どちらも結果の順序は問わない。テストは多重集合として比較する。
- 空入力では、空の結果（UNION ALLではもう一方の入力そのまま）を返す。
- 入力を変更しない。

## 制約

- 標準ライブラリのみ使用する。DB・SQLエンジン・ORMへの委譲は不可。
- 計算量の目安: UNION は時間 O(N + M)、追加メモリ O(U)。UNION ALL は時間 O(N + M)、追加メモリ O(N + M)（結果分）。

## テスト

```sh
go test ./exercises/09-union
```

## 解答・解説

[solutions/09-union/README.md](../../solutions/09-union/README.md)
