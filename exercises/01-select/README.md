# 01 SELECT — 列の射影

- 難易度: 入門
- 学習目標: SELECTリストに対応するデータ変換と、構造体の詰め替えを理解する

## SQL

```sql
SELECT id, name, department
FROM employees;
```

## テーブルとGoの型

`employees` は `Employee` のスライスで表現します。

| SQL列 | Goフィールド | 型 |
| --- | --- | --- |
| `id` | `ID` | `int` |
| `name` | `Name` | `string` |
| `department` | `Department` | `string` |
| `salary` | `Salary` | `int`（出力には含めない） |

出力の1行は `EmployeeSummary` です。

## 実装する関数

```go
func SelectEmployees(employees []Employee) []EmployeeSummary
```

`exercise.go` の `panic("not implemented")` を置き換えてください。

## 入出力例

入力:

| id | name | department | salary |
| --- | --- | --- | --- |
| 3 | Aki | Sales | 520 |
| 1 | Ren | Engineering | 700 |

出力（順序は問わない）:

| id | name | department |
| --- | --- | --- |
| 3 | Aki | Sales |
| 1 | Ren | Engineering |

## 仕様

- 入力の全行を1行ずつ出力する。フィルタも重複除去もしない。
- `salary` は出力に含めない。
- `ORDER BY` がないため、出力の順序は問わない。テストは重複を保持した多重集合として比較する。
- 空入力では空の結果を返す。
- 入力を変更しない。

## 制約

- 標準ライブラリのみ使用する。DB・SQLエンジン・ORMへの委譲は不可。
- 計算量の目安: 時間 O(N)、追加メモリ O(N)（結果を返すため）。

## テスト

```sh
go test ./exercises/01-select
```

## 解答・解説

[solutions/01-select/README.md](../../solutions/01-select/README.md)
