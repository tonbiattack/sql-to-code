// 01 SELECT の解答です。SQL の SELECT リストに対応する「列の射影（必要な列だけを取り出す変換）」を Go で実装します。
package solution01

import exercise01 "github.com/tonbiattack/sql-to-code/exercises/01-select"

// SelectEmployees returns the projected rows.
//
// SQL:
//
//	SELECT id, name, department FROM employees;
//
// SelectEmployees は SQL の SELECT id, name, department FROM employees; に対応します。
// 入力の各行（Employee）から出力に必要な3列だけをコピーし、EmployeeSummary に詰め替えます。
// 実装方針: 入力を1回だけ走査し、行のフィルタ（WHERE）も重複除去（DISTINCT）も行わず、全行をそのまま出力します。
// 学習ポイント: SQL の「射影」は型の変換として表せます。Salary は出力型に含めないことで落とします。
// 並び順: ORDER BY がないため順序は問いませんが、この実装は入力順をそのまま保持します。
// 重複: 重複した行もすべて保持します（DISTINCT ではないためです）。
// 空入力: employees が空なら空のスライスを返します（ループが0回実行されるためです）。
// 入力の扱い: 新しい結果スライスを作るので、入力 employees は変更しません。
// 計算量: 時間 O(N)、追加メモリ O(N)（結果スライスのため。N は入力行数です）。
func SelectEmployees(employees []exercise01.Employee) []exercise01.EmployeeSummary {
	// 結果を事前に確保します。容量を len(employees) とすることで、append による再確保を避けます。
	// 長さは0で始め、append していくことで「空入力なら空の結果」という挙動も自然に得られます。
	result := make([]exercise01.EmployeeSummary, 0, len(employees))
	// 入力を先頭から1行ずつ走査します（FROM employees の全行を対象にします）。
	for _, e := range employees {
		// 1行から ID・Name・Department だけをコピーして出力行を作ります（SELECT リストの射影です）。
		// Salary はコピーしません。これにより「salary は出力に含めない」という仕様を満たします。
		// フィルタ条件がないため、条件分岐なしで全行を append します。
		result = append(result, exercise01.EmployeeSummary{
			ID:         e.ID,
			Name:       e.Name,
			Department: e.Department,
		})
	}
	// 並べ替え（ORDER BY）は仕様にないため行いません。走査した順序のまま返します。
	return result
}
