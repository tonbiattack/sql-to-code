// このファイルは演習用の型と未実装の関数を定義する。
// SELECT による列の射影（必要な列だけを取り出す変換）を、Go の構造体の詰め替えで再現する土台である。

package exercise01

// Employee is a row of the employees table.
// 日本語: employees テーブルの1行を表す型である。
// SQL の employees(id, name, department, salary) の各列が Go のフィールドに対応する。
// Salary（給与）は入力テーブルには存在するが、この演習の SELECT リストには含まれないため、出力には使わない。
type Employee struct {
	ID         int    // SQL の id 列（従業員を識別する番号）
	Name       string // SQL の name 列（従業員名）
	Department string // SQL の department 列（所属部署）
	Salary     int    // SQL の salary 列（給与）。この演習では出力に含めない
}

// EmployeeSummary is the projection required by the SQL query.
// 日本語: SELECT の結果の1行を表す型である（射影後の行）。
// 入力の Employee から id・name・department だけを取り出し、salary を捨てて作る。
type EmployeeSummary struct {
	ID         int    // SQL の id 列
	Name       string // SQL の name 列
	Department string // SQL の department 列
}

// SelectEmployees returns id, name and department for every employee.
//
// SQL:
//
//	SELECT id, name, department FROM employees;
//
// The SQL query has no ORDER BY, so the order of the result is not specified.
//
// 日本語: SQL の「SELECT id, name, department FROM employees;」を再現する関数である。
// 対応する SQL の意味: テーブル employees から3列だけを選び、全行を出力する。行の絞り込み（WHERE）も並び替え（ORDER BY）も重複除去（DISTINCT）も行わない。
// 実装方針: 入力スライスを先頭から1行ずつ走査し、必要な3列だけをコピーした EmployeeSummary を結果に追加していく。salary は意図的に捨てる（＝列の射影）。
// 学習ポイント:
//   - 「列を選ぶ」SELECT は、Go では「新しい構造体に必要なフィールドだけ詰め替える」変換になる。
//   - ORDER BY がないため出力順は保証されない（テストも順序を問わず、多重集合として比較する）。
//   - 重複は除去しない。同じ内容の行が2行あれば、出力にも2行含める。
//   - 空入力（行数0）の場合は空の結果を返し、入力スライス自体は変更しないこと。
func SelectEmployees(employees []Employee) []EmployeeSummary {
	// TODO（学習者）: ここに実装を書く。panic を置き換えること。
	// 1行ごとに EmployeeSummary{ID, Name, Department} を作って結果に積むのが素直な実装である。
	panic("not implemented")
}
