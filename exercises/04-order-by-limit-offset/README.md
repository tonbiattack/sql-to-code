# 04 ORDER BY / LIMIT / OFFSET — 複数列ソートとページング

- 難易度: 入門〜初級
- 学習目標: 複数キーの比較関数と、ソート後に適用する LIMIT / OFFSET の順序を理解する

## SQL

```sql
SELECT id, name, salary
FROM employees
ORDER BY salary DESC, id ASC
LIMIT $1 OFFSET $2;
```

`$1` は `limit`、`$2` は `offset` に対応します。

## テーブルとGoの型

| SQL列 | Goフィールド | 型 |
| --- | --- | --- |
| `id` | `ID` | `int` |
| `name` | `Name` | `string` |
| `salary` | `Salary` | `int` |

入力は `Employee`、出力は `EmployeeSummary` のスライスです。

## 実装する関数

```go
func TopEmployees(employees []Employee, limit, offset int) []EmployeeSummary
```

## 入出力例

入力: `(3, Aki, 600)`, `(1, Ren, 700)`, `(2, Mika, 600)`, `(4, Sora, 500)`、`limit = 2`, `offset = 1`

1. ソート後: `(1, Ren, 700)`, `(2, Mika, 600)`, `(3, Aki, 600)`, `(4, Sora, 500)`
2. 先頭1行を読み飛ばし、次の2行を返す: `(2, Mika, 600)`, `(3, Aki, 600)`

## 仕様

- 並び順は `Salary` の降順、同じ給与なら `ID` の昇順。IDは一意という制約を置く。
- `LIMIT` と `OFFSET` はソート後に適用する。
- `limit == 0` は空の結果を返す。
- `offset` が行数以上なら空の結果を返す。
- `limit` または `offset` が負の値の場合は 0 として扱う（この課題独自の取り決め）。
- 空入力では空の結果を返す。
- 入力を変更しない。

## 制約

- 標準ライブラリのみ使用する。DB・SQLエンジン・ORMへの委譲は不可。
- 計算量の目安: 時間 O(N log N)、追加メモリ O(N)。全件ソートの代わりにヒープを使うと、上位K件だけなら O(N log K) にできます。

## テスト

```sh
go test ./exercises/04-order-by-limit-offset
```

## 解答・解説

[solutions/04-order-by-limit-offset/README.md](../../solutions/04-order-by-limit-offset/README.md)
