# 02 WHERE — 条件による行の抽出

- 難易度: 入門
- 学習目標: 述語の評価と境界値（`>=` と `>` の違い）を理解する

## SQL

```sql
SELECT id, name, department, salary
FROM employees
WHERE salary >= $1
ORDER BY id;
```

`$1` は関数の引数 `minSalary` に対応します。

## テーブルとGoの型

入力は `Employee` のスライス、出力も `Employee` のスライスです。

| SQL列 | Goフィールド | 型 |
| --- | --- | --- |
| `id` | `ID` | `int` |
| `name` | `Name` | `string` |
| `department` | `Department` | `string` |
| `salary` | `Salary` | `int` |

## 実装する関数

```go
func FilterEmployees(employees []Employee, minSalary int) []Employee
```

## 入出力例

入力: `(3, Aki, Sales, 400)`, `(1, Ren, Engineering, 500)`, `(2, Mika, Sales, 700)`、`minSalary = 500`

出力（`id` 昇順）: `(1, Ren, Engineering, 500)`, `(2, Mika, Sales, 700)`

## 仕様

- `Salary >= minSalary` の行だけを残す。`minSalary` と同じ値は残す。
- 結果は `ID` の昇順。IDは一意という制約を置く。
- 一致する行がなければ空の結果を返す。
- 空入力では空の結果を返す。
- 入力を変更しない。

## 制約

- 標準ライブラリのみ使用する。DB・SQLエンジン・ORMへの委譲は不可。
- 計算量の目安: 時間 O(N log N)（絞り込み O(N) + ソート）、追加メモリ O(N)。

## テスト

```sh
go test ./exercises/02-where
```

## 解答・解説

[solutions/02-where/README.md](../../solutions/02-where/README.md)
