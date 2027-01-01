// このファイルは GROUP BY で部署ごとに集計する演習用の型と未実装関数を定義する。
// SQL の employees テーブルを Go のスライスで再現し、集計結果を1行ずつ返す形にしている。
package exercise07

// Employee is a row of the employees table.
// Employee は SQL の employees テーブルの1行に対応する。
// ID は主キー（id 列）だが、この演習の集計には使わない。
// Department は部署名（department 列）で、GROUP BY のキーになる。
// Salary は給与（salary 列）で、SUM と AVG の対象になる。
type Employee struct {
	ID         int
	Department string
	Salary     int
}

// DepartmentStats is one row of the grouped result.
// DepartmentStats は GROUP BY の結果の1行（1部署分）に対応する。
// Department はグループキー（department 列）。
// Count は COUNT(*) で、その部署の従業員数（行数）を表す。
// Total は SUM(salary) で、その部署の給与合計を表す。
// Average は AVG(salary) で、Total / Count を float64 で割った平均給与を表す。
type DepartmentStats struct {
	Department string
	Count      int
	Total      int
	Average    float64
}

// AggregateByDepartment returns COUNT(*), SUM(salary) and AVG(salary)
// for each department, ordered by department name.
//
// SQL:
//
//	SELECT department,
//	       COUNT(*) AS employee_count,
//	       SUM(salary) AS total_salary,
//	       AVG(salary) AS average_salary
//	FROM employees
//	GROUP BY department
//	ORDER BY department;
//
// Salary is non-negative and the sum fits in int. AVG is returned as a float64.
//
// AggregateByDepartment は部署ごとに COUNT(*)・SUM(salary)・AVG(salary) を求める。
// SQL の意味: GROUP BY department で department が同じ行をひとつのグループにまとめ、
// グループごとに集計関数を適用する。ORDER BY department により部署名の昇順で返す。
// 実装方針の例: map で「部署名 -> 集計途中」を持ちながら employees を1周して
// 件数と合計を加算し、最後にキーをソートして平均を求める。
// 学習ポイント: map のキーがグループを表し、value が集計状態（件数と合計）であること。
// AVG は整数除算にせず float64 で割るため、例えば 500 と 701 の平均は 600.5 になる。
// 空入力ではグループが存在しないため空の結果を返し、入力スライス自体は変更しない。
func AggregateByDepartment(employees []Employee) []DepartmentStats {
	// 学習者への課題: ここに未実装の本体を書く。
	// 考え方の流れは「グループ分け -> 各グループの集計 -> 部署名順に並べ替え」である。
	panic("not implemented")
}
