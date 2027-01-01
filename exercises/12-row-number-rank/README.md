# 12 ROW_NUMBER / RANK — グループ内順位を算出

- 難易度: 中級
- 学習目標: PARTITION BYとORDER BYの意味、ROW_NUMBERとRANKの同順位の扱いの違いを理解する

## SQL

```sql
SELECT department,
       name,
       salary,
       ROW_NUMBER() OVER (PARTITION BY department ORDER BY salary DESC, id ASC) AS row_number,
       RANK()       OVER (PARTITION BY department ORDER BY salary DESC) AS rank
FROM employees
ORDER BY department, row_number;
```

## テーブルとGoの型

| SQL列 | Goフィールド | 型 |
| --- | --- | --- |
| `id` | `ID` | `int` |
| `department` | `Department` | `string` |
| `name` | `Name` | `string` |
| `salary` | `Salary` | `int` |

出力の1行は `Ranking` です。

## 実装する関数

```go
func RankEmployees(employees []Employee) []Ranking
```

## 入出力例

入力（Sales）: `(1, Aki, 700)`, `(2, Ren, 600)`, `(3, Mika, 600)`, `(4, Sora, 500)`

出力（Sales の抜粋）:

| name | salary | row_number | rank |
| --- | --- | --- | --- |
| Aki | 700 | 1 | 1 |
| Ren | 600 | 2 | 2 |
| Mika | 600 | 3 | 2 |
| Sora | 500 | 4 | 4 |

## 仕様

- `PARTITION BY department` は部署ごとに独立して順位を付ける。
- `ROW_NUMBER` は `salary` 降順、同額なら `id` 昇順で一意な連番（1, 2, 3, ...）を振る。
- `RANK` は `salary` 降順で順位を付け、同額は同じ順位にする。次の順位は飛ぶ（1, 1, 3）。
- 出力は `department` 昇順、次に `row_number` 昇順。
- 空入力では空の結果を返す。
- 入力を変更しない。

## 制約

- 標準ライブラリのみ使用する。DB・SQLエンジン・ORMへの委譲は不可。
- 計算量の目安: 時間 O(N log N)、追加メモリ O(N)。

## テスト

```sh
go test ./exercises/12-row-number-rank
```

## 解答・解説

[solutions/12-row-number-rank/README.md](../../solutions/12-row-number-rank/README.md)
