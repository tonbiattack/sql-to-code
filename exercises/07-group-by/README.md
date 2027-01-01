# 07 GROUP BY / COUNT / SUM / AVG — グループ単位で集計

- 難易度: 初級
- 学習目標: グループ化と集計状態の持ち方、COUNT(*)・SUM・AVGの意味を理解する

## SQL

```sql
SELECT department,
       COUNT(*) AS employee_count,
       SUM(salary) AS total_salary,
       AVG(salary) AS average_salary
FROM employees
GROUP BY department
ORDER BY department;
```

## テーブルとGoの型

| SQL列 | Goフィールド | 型 |
| --- | --- | --- |
| `id` | `ID` | `int`（集計に使わない） |
| `department` | `Department` | `string` |
| `salary` | `Salary` | `int` |

出力の1行は `DepartmentStats` です。

## 実装する関数

```go
func AggregateByDepartment(employees []Employee) []DepartmentStats
```

## 入出力例

入力: `(Sales, 500)`, `(Engineering, 600)`, `(Sales, 700)`

出力（`department` 昇順）:

| department | count | total | average |
| --- | --- | --- | --- |
| Engineering | 1 | 600 | 600 |
| Sales | 2 | 1200 | 600 |

## 仕様

- `department` ごとに `COUNT(*)`、`SUM(salary)`、`AVG(salary)` を計算する。
- `COUNT(*)` はその部署の行数。NULL行は入力に含まれない。
- `AVG(salary)` は `SUM / COUNT` を `float64` で返す。整数除算にしない（例: 500 と 701 の平均は 600.5）。
- 結果は `department` の昇順。
- 空入力ではグループが存在しないため空の結果を返す。
- 入力を変更しない。

## 制約

- 給与は非負、合計は `int` に収まる範囲とする。
- 標準ライブラリのみ使用する。DB・SQLエンジン・ORMへの委譲は不可。
- 計算量の目安: 時間 O(N + G log G)（Gは部署数）、追加メモリ O(G)。

## テスト

```sh
go test ./exercises/07-group-by
```

## 解答・解説

[solutions/07-group-by/README.md](../../solutions/07-group-by/README.md)
