// このファイルは演習用の型と未実装の関数を定義する。
// ORDER BY（複数キーソート）と LIMIT / OFFSET（ページング）を、Go のソートと比較器で再現する土台である。

package exercise04

// Employee is a row of the employees table.
// 日本語: employees テーブルの1行を表す型である。
// SQL の employees(id, name, salary) の各列が Go のフィールドに対応する。この演習では department は扱わない。
type Employee struct {
	ID     int    // SQL の id 列（給与が同じときの第2キー。一意という制約を置く）
	Name   string // SQL の name 列（従業員名）
	Salary int    // SQL の salary 列（給与）。ORDER BY の第1キー（降順）
}

// EmployeeSummary is one projected row of the result.
// 日本語: SELECT の結果の1行を表す型である（射影後の行）。
// 入力の Employee から id・name・salary を取り出して作る。この演習では入力と出力の列は同じだが、範囲を切り取った結果を別型で表す。
type EmployeeSummary struct {
	ID     int    // SQL の id 列
	Name   string // SQL の name 列
	Salary int    // SQL の salary 列
}

// TopEmployees returns a page of employees ordered by salary DESC, id ASC.
//
// SQL:
//
//	SELECT id, name, salary
//	FROM employees
//	ORDER BY salary DESC, id ASC
//	LIMIT $1 OFFSET $2;
//
// Negative limit or offset values are treated as 0.
//
// 日本語: SQL の「ORDER BY salary DESC, id ASC LIMIT $1 OFFSET $2」を再現する関数である。引数 limit は $1、offset は $2 に対応する。
// 対応する SQL の意味: 給与の高い順（DESC）に並べ、給与が同じ行は id の小さい順（ASC）に並べたうえで、先頭から offset 行を読み飛ばし、最大 limit 行だけを返す（1ページ分）。
// 実装方針: まず入力をコピーし、複数キーの比較関数でソートする。次に LIMIT / OFFSET の範囲を元のスライス（コピー）の上に切り取る。ソートしてから切り取る順序が重要である。
// 学習ポイント:
//   - 複数キーの比較: 第1キー（salary 降順）で決まらない行だけ、第2キー（id 昇順）で順序を決める。比較器はこの優先順位を表す。
//   - LIMIT / OFFSET はソート後に適用する。先に切り取ってからソートすると、ページの内容が壊れる。
//   - 境界条件: limit == 0 は空を返す。offset が行数以上なら空を返す。この課題独自の取り決めとして、limit / offset が負の場合は0として扱う。
//   - 空入力では空の結果を返し、入力スライス（特にソート対象）は変更しないこと。
func TopEmployees(employees []Employee, limit, offset int) []EmployeeSummary {
	// TODO（学習者）: ここに実装を書く。panic を置き換えること。
	// コピーしてソート（salary DESC, id ASC）し、その後に offset / limit の範囲を切り取るのが素直な実装である。
	panic("not implemented")
}
