# 03 DISTINCT — 重複行の排除

- 難易度: 入門
- 学習目標: 複合キーでの重複判定と、集合（Set）による重複排除を理解する

## SQL

```sql
SELECT DISTINCT department, city
FROM employees;
```

## テーブルとGoの型

| SQL列 | Goフィールド | 型 |
| --- | --- | --- |
| `id` | `ID` | `int`（出力には含めない） |
| `department` | `Department` | `string` |
| `city` | `City` | `string` |

出力の1行は `DepartmentCity` です。

## 実装する関数

```go
func DistinctDepartmentCities(employees []Employee) []DepartmentCity
```

## 入出力例

入力: `(Sales, Tokyo)`, `(Sales, Tokyo)`, `(Engineering, Tokyo)`

出力（順序は問わない）: `(Sales, Tokyo)`, `(Engineering, Tokyo)`

## 仕様

- 行の比較は `department` と `city` の組（複合キー）で行う。`id` は無視する。
- 同じ組が複数あっても、出力には1行だけ含める。
- `department` が同じでも `city` が違えば別の行として残す。
- `ORDER BY` がないため、出力の順序は問わない。
- 空入力では空の結果を返す。
- 入力を変更しない。

## 制約

- 標準ライブラリのみ使用する。DB・SQLエンジン・ORMへの委譲は不可。
- 計算量の目安: 時間 O(N)（ハッシュ）、追加メモリ O(U)（Uは異なる組の数）。

## テスト

```sh
go test ./exercises/03-distinct
```

## 解答・解説

[solutions/03-distinct/README.md](../../solutions/03-distinct/README.md)
