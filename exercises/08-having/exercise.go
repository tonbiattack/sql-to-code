// このファイルは HAVING で集計後のグループを絞り込む演習用の型と未実装関数を定義する。
// GROUP BY で作った部署ごとの集計を、件数の条件でさらに絞る SQL を Go で再現する。
package exercise08

// Employee is a row of the employees table.
// Employee は SQL の employees テーブルの1行に対応する。
// ID は主キー（id 列）だが、この演習の集計には使わない。
// Department は部署名（department 列）で、GROUP BY のキーになる。
// Salary は給与（salary 列）で、SUM の対象になる（この演習では AVG は求めない）。
type Employee struct {
	ID         int
	Department string
	Salary     int
}

// DepartmentSummary is one row of the grouped result.
// DepartmentSummary は GROUP BY と HAVING を通った結果の1行（1部署分）に対応する。
// Department はグループキー（department 列）。
// Count は COUNT(*) で、その部署の従業員数を表す。
// Total は SUM(salary) で、その部署の給与合計を表す。
type DepartmentSummary struct {
	Department string
	Count      int
	Total      int
}

// DepartmentsWithAtLeast returns departments that have at least minCount employees.
//
// SQL:
//
//	SELECT department, COUNT(*) AS employee_count, SUM(salary) AS total_salary
//	FROM employees
//	GROUP BY department
//	HAVING COUNT(*) >= $1
//	ORDER BY department;
//
// minCount values of 0 or less keep every group.
//
// DepartmentsWithAtLeast は従業員数が minCount 以上の部署だけを返す。
// SQL の意味: まず GROUP BY department で部署ごとに COUNT(*) と SUM(salary) を求め、
// 次に HAVING COUNT(*) >= $1 で「集計後の件数」が条件を満たすグループだけを残す。
// WHERE との違いが学習ポイントである。WHERE はグループ化前の行を絞るが、
// HAVING は集計後のグループを絞るため、GROUP BY と組み合わせて初めて意味を持つ。
// $1 は関数の引数 minCount に対応する。minCount が 0 以下なら条件は常に真になり、
// すべてのグループが残る。件数が minCount とちょうどのグループも残る（>= の境界）。
// 実装方針の例: 07 と同じく map で部署ごとに件数と合計を蓄積し、
// 集計後に Count >= minCount を満たすものだけを選んで department 昇順に返す。
// 空入力では空の結果を返し、入力スライス自体は変更しない。
func DepartmentsWithAtLeast(employees []Employee, minCount int) []DepartmentSummary {
	// 学習者への課題: ここに未実装の本体を書く。
	// 考え方の流れは「部署ごとに集計 -> HAVING の条件でグループを絞る -> 部署名順に並べ替え」である。
	panic("not implemented")
}
