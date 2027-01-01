// このファイルは GROUP BY の解答です。
// 従業員を行として受け取り、department ごとに COUNT(*)・SUM(salary)・AVG(salary) を計算して department 昇順で返します。
package solution07

import (
	"sort"

	exercise07 "github.com/tonbiattack/sql-to-code/exercises/07-group-by"
)

// aggregate は1グループ分の集計状態です。
// SQL の集計関数を「少しずつ更新する状態」として表したものと考えると分かりやすいです。
// 行を1行ずつ読むたびに count と total を更新し、最後に total / count から AVG を求めます。
type aggregate struct {
	// count は COUNT(*) に対応します: その部署に属する行の数です。
	count int
	// total は SUM(salary) に対応します: その部署の給与の合計です。
	total int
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
// 日本語の説明:
// 対応する SQL は上のとおり department による GROUP BY と COUNT / SUM / AVG の集計です。
// 実装方針は「入力を1回だけ走査し、部署名をキーにした map に集計状態を貯める」ことであり、
// これが SQL の GROUP BY に対応します。map のキーがグループを表し、値の aggregate が集計途中の状態です。
// department の一覧をソートしてから走査することで ORDER BY department を実現します。
// 学習ポイント: AVG は合計と件数を保持して最後に割ることで求められます。
// 計算量の目安は時間 O(N + G log G)（N は行数、G は部署数）、追加メモリ O(G) です。
func AggregateByDepartment(employees []exercise07.Employee) []exercise07.DepartmentStats {
	// GROUP BY department: 部署名をキーにしてグループごとの集計状態を用意します。
	// 空入力の場合は map が空のままとなり、結果も空になります（勝手に0件のグループは作りません）。
	byDepartment := make(map[string]*aggregate)
	// 入力を1行ずつ走査します（FROM employees の行を上から読む処理に対応）。
	for _, e := range employees {
		// この行の部署の集計状態を取り出します。まだ無ければ GROUP BY の新しいグループとして作ります。
		agg, ok := byDepartment[e.Department]
		if !ok {
			agg = &aggregate{}
			byDepartment[e.Department] = agg
		}
		// 集計関数の更新です。COUNT(*) は行が1件増えるたびに1増え、SUM(salary) は給与を加算します。
		agg.count++
		agg.total += e.Salary
	}

	// ORDER BY department の準備です。map の走査順はランダムなので、キー（部署名）を一覧に集めてソートします。
	departments := make([]string, 0, len(byDepartment))
	for d := range byDepartment {
		departments = append(departments, d)
	}
	sort.Strings(departments)

	// ソート済みの部署順に、集計結果を1グループ1行ずつ出力行へ変換します（SELECT の結果行に対応）。
	result := make([]exercise07.DepartmentStats, 0, len(departments))
	for _, d := range departments {
		agg := byDepartment[d]
		result = append(result, exercise07.DepartmentStats{
			Department: d,
			Count:      agg.count,
			Total:      agg.total,
			// AVG(salary) は SUM / COUNT です。float64 へ変換してから割ることで小数部分（例: 600.5）を保持します。
			// 整数のまま割ると切り捨てられてしまう点が境界条件上の注意点です。count は存在するグループでは0になりません。
			Average: float64(agg.total) / float64(agg.count),
		})
	}
	return result
}
