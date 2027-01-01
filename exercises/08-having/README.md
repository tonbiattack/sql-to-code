# 08 HAVING — 集計後の条件で絞り込む

- 難易度: 初級
- 学習目標: WHERE（行の絞り込み）と HAVING（グループの絞り込み）の違いを理解する

## SQL

```sql
SELECT department,
       COUNT(*) AS employee_count,
       SUM(salary) AS total_salary
FROM employees
GROUP BY department
HAVING COUNT(*) >= $1
ORDER BY department;
```

`$1` は関数の引数 `minCount` に対応します。

## テーブルとGoの型

| SQL列 | Goフィールド | 型 |
| --- | --- | --- |
| `id` | `ID` | `int`（集計に使わない） |
| `department` | `Department` | `string` |
| `salary` | `Salary` | `int` |

出力の1行は `DepartmentSummary` です。

## 実装する関数

```go
func DepartmentsWithAtLeast(employees []Employee, minCount int) []DepartmentSummary
```

## 入出力例

入力: Sales 2人、Engineering 3人、Marketing 1人、`minCount = 2`

出力（`department` 昇順）:

| department | count | total |
| --- | --- | --- |
| Engineering | 3 | 2400 |
| Sales | 2 | 1100 |

## 仕様

- まず `department` ごとに件数と給与合計を集計する。
- 集計後、`COUNT(*) >= minCount` のグループだけを出力する。`minCount` と同じ件数は残す。
- `minCount <= 0` の場合はすべてのグループを残す。
- 結果は `department` の昇順。
- 空入力では空の結果を返す。
- 入力を変更しない。

## 制約

- 標準ライブラリのみ使用する。DB・SQLエンジン・ORMへの委譲は不可。
- 計算量の目安: 時間 O(N + G log G)（Gは部署数）、追加メモリ O(G)。

## テスト

```sh
go test ./exercises/08-having
```

## 解答・解説

[solutions/08-having/README.md](../../solutions/08-having/README.md)
