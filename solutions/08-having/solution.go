// このファイルは HAVING の解答です。
// GROUP BY で部署ごとに集計したあと、件数がしきい値以上のグループだけを HAVING 条件として抽出します。
package solution08

import (
	"sort"

	exercise08 "github.com/tonbiattack/sql-to-code/exercises/08-having"
)

// aggregate は1グループ分の集計状態です。
// count が HAVING COUNT(*) >= $1 の判定材料になり、total が SUM(salary) の出力値になります。
type aggregate struct {
	// count は COUNT(*) に対応します。HAVING の条件はこの集計後の値で判定します。
	count int
	// total は SUM(salary) に対応します。条件を通過したグループの出力に使います。
	total int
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
// 日本語の説明:
// GROUP BY までは07章と同じで、department ごとに件数と合計を集計します。
// 違いは HAVING で、集計が終わったグループに対して COUNT(*) >= minCount を判定し、
// 満たさないグループを落とします。引数 minCount が SQL のプレースホルダ $1 に対応します。
// 学習ポイント: WHERE は行を、HAVING はグループを絞る条件です。集計後の値への条件は HAVING でなければ書けません。
// 計算量の目安は時間 O(N + G log G)（N は行数、G は部署数）、追加メモリ O(G) です。
func DepartmentsWithAtLeast(employees []exercise08.Employee, minCount int) []exercise08.DepartmentSummary {
	// GROUP BY department: 部署名をキーにした map に、グループごとの集計状態を貯めます。
	byDepartment := make(map[string]*aggregate)
	// 入力を1行ずつ走査して集計します（FROM employees を読む処理に対応）。
	for _, e := range employees {
		// この行の部署の集計状態を取り出し、無ければ新しいグループとして作ります。
		agg, ok := byDepartment[e.Department]
		if !ok {
			agg = &aggregate{}
			byDepartment[e.Department] = agg
		}
		// COUNT(*) と SUM(salary) の更新です。HAVING より前の段階では行を落としません。
		agg.count++
		agg.total += e.Salary
	}

	// ORDER BY department の準備です。map のキー（部署名）を集めて昇順にソートします。
	departments := make([]string, 0, len(byDepartment))
	for d := range byDepartment {
		departments = append(departments, d)
	}
	sort.Strings(departments)

	// 集計が終わったグループを1つずつ見て、HAVING 条件を判定します。
	result := make([]exercise08.DepartmentSummary, 0, len(departments))
	for _, d := range departments {
		agg := byDepartment[d]
		// HAVING COUNT(*) >= $1 の否定形です。件数がしきい値未満のグループは結果に入れません。
		// 未満（<）で除外するので、件数が minCount とちょうど等しいグループは残ります（境界条件）。
		// minCount が0以下の場合はすべてのグループの count がこれを上回るため、全グループが残ります。
		if agg.count < minCount {
			continue
		}
		// 条件を通過したグループだけを、SELECT の出力行として追加します。
		result = append(result, exercise08.DepartmentSummary{
			Department: d,
			Count:      agg.count,
			Total:      agg.total,
		})
	}
	return result
}
