// このファイルは ROW_NUMBER / RANK の解答です。
// 部署ごとに給与順の順位を付けます。ROW_NUMBER は一意な連番、RANK は同値同順位で次の順位が飛びます。
package solution12

import (
	"sort"

	exercise12 "github.com/tonbiattack/sql-to-code/exercises/12-row-number-rank"
)

// RankEmployees returns ROW_NUMBER and RANK per department.
//
// SQL:
//
//	SELECT department,
//	       name,
//	       salary,
//	       ROW_NUMBER() OVER (PARTITION BY department ORDER BY salary DESC, id ASC) AS row_number,
//	       RANK()       OVER (PARTITION BY department ORDER BY salary DESC) AS rank
//	FROM employees
//	ORDER BY department, row_number;
//
// 日本語の説明:
// PARTITION BY department は「部署ごとに独立して順位を付ける」ことを表し、実装では部署ごとのグループ化に対応します。
// ROW_NUMBER は給与降順（同額なら id 昇順）に振る一意な連番です。RANK は給与降順で付け、同額は同じ順位にします。
// 同順位の次の順位は飛びます（例: 1, 1, 3）。飛ばさない DENSE_RANK（1, 1, 2）とはここが違います。
// 学習ポイント: ウィンドウ関数は「パーティションごとにソートして走査」することで再現できます。
// 計算量の目安は時間 O(N log N)、追加メモリ O(N) です。
func RankEmployees(employees []exercise12.Employee) []exercise12.Ranking {
	// PARTITION BY department: 従業員を部署ごとにまとめて、順位付けの単位（パーティション）を作ります。
	// 値のスライスは従業員のコピーを並べたものであり、入力スライスそのものは変更しません。
	byDepartment := make(map[string][]exercise12.Employee)
	for _, e := range employees {
		byDepartment[e.Department] = append(byDepartment[e.Department], e)
	}

	// ORDER BY department の準備です。map のキー（部署名）を集めて昇順にソートします。
	departments := make([]string, 0, len(byDepartment))
	for d := range byDepartment {
		departments = append(departments, d)
	}
	sort.Strings(departments)

	// 部署を昇順に処理し、各部署の中で row_number 昇順の結果を作ります。全体の出力順はこの処理順で自然に決まります。
	result := make([]exercise12.Ranking, 0, len(employees))
	for _, d := range departments {
		group := byDepartment[d]
		// ウィンドウ関数の OVER (... ORDER BY salary DESC, id ASC) に対応するソートです。
		// まず1番目のキー salary の降順で比べ、給与が同じ場合だけ2番目のキー id の昇順で比べます。
		// id を追加キーにしておくことで、同額の行の並び順（ひいては ROW_NUMBER の割り当て）が一意に決まります。
		sort.Slice(group, func(i, j int) bool {
			if group[i].Salary != group[j].Salary {
				return group[i].Salary > group[j].Salary
			}
			return group[i].ID < group[j].ID
		})

		// rank は RANK() の現在値です。ソート済みのグループを先頭から走査しながら更新します。
		rank := 0
		for i, e := range group {
			// 先頭の行か、前の行と給与が異なる行で rank を現在の位置（i + 1）へ更新します。
			// i + 1 は「自分の前に何行あったか + 1」であり、これが RANK の飛び方（1, 1, 3）を生みます。
			// 直前の行と同額の場合は rank を更新しないため、同順位になります。
			if i == 0 || e.Salary != group[i-1].Salary {
				rank = i + 1
			}
			// ROW_NUMBER は i + 1 で常に一意な連番になり、RANK は上の rank の値をそのまま使います。
			result = append(result, exercise12.Ranking{
				Department: e.Department,
				Name:       e.Name,
				Salary:     e.Salary,
				RowNumber:  i + 1,
				Rank:       rank,
			})
		}
	}
	return result
}
