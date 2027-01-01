// 02 WHERE の解答です。SQL の WHERE 句（条件による行の抽出）と ORDER BY 句を Go で実装します。
package solution02

import (
	"sort"

	exercise02 "github.com/tonbiattack/sql-to-code/exercises/02-where"
)

// FilterEmployees returns employees with salary >= minSalary, ordered by ID.
//
// SQL:
//
//	SELECT id, name, department, salary
//	FROM employees
//	WHERE salary >= $1
//	ORDER BY id;
//
// FilterEmployees は上記 SQL に対応します（$1 は引数 minSalary です）。
// 実装方針: 入力を1回走査して Salary >= minSalary を満たす行だけを新しいスライスに集め（WHERE）、
// その結果だけを ID 昇順にソートします（ORDER BY）。
// 学習ポイント:
//   - WHERE は「行ごとの述語（predicate）」です。各行を独立に評価し、true の行だけを残します。
//   - 境界は >= です（> ではありません）。salary == minSalary の行も含めます。
//   - 絞り込み後のスライスだけをソートするため、入力スライス自体は順序も中身も変更しません。
//
// 並び順: ORDER BY id に対応するため、結果は ID の昇順です（ID は一意という前提です）。
// 空入力・一致なし: 空の結果スライスを返します（nil ではなく空スライスです）。
// 計算量: 時間 O(N log N)（走査 O(N) + ソート O(K log K)、K は一致行数）、追加メモリ O(K)。
func FilterEmployees(employees []exercise02.Employee, minSalary int) []exercise02.Employee {
	// 結果スライスを新規に確保します。容量の上限として入力長を指定し、append の再確保を抑えます。
	// 長さ0で始めるため、一致行が0件なら自然に空の結果になります。
	result := make([]exercise02.Employee, 0, len(employees))
	// 入力を1行ずつ評価します。これが WHERE salary >= $1 の「行ごとの述語評価」に相当します。
	for _, e := range employees {
		// 述語の評価: minSalary と同じ給与も残すため >= を使います（境界値テストの要点です）。
		if e.Salary >= minSalary {
			// 条件を満たした行だけを結果へ追加します。SELECT リストの全列（4列）をそのまま保持します。
			result = append(result, e)
		}
		// 条件を満たさない行は何もせず落とします（WHERE のフィルタ動作です）。
	}
	// ORDER BY id に対応します。入力ではなく結果（絞り込み後）だけをソートするので、
	// 呼び出し元の入力 employees の順序を変更せずに済みます。
	sort.Slice(result, func(i, j int) bool {
		// 比較関数は「result[i] を result[j] より前に置くべきか」を返します。ここでは ID の昇順です。
		return result[i].ID < result[j].ID
	})
	// ID 昇順に並んだ結果を返します。一致行がない場合は空スライスです。
	return result
}
