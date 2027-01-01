// このファイルは演習用の型と未実装の関数を定義する。
// WHERE による条件抽出（述語を満たす行だけを残す）を、Go の条件分岐とソートで再現する土台である。

package exercise02

// Employee is a row of the employees table.
// 日本語: employees テーブルの1行を表す型である。
// SQL の employees(id, name, department, salary) の各列が Go のフィールドに対応し、出力も同じ型を使う。
type Employee struct {
	ID         int    // SQL の id 列（この演習では結果の並び順を決めるキー。一意という制約を置く）
	Name       string // SQL の name 列（従業員名）
	Department string // SQL の department 列（所属部署）
	Salary     int    // SQL の salary 列（給与）。WHERE の述語で使う値
}

// FilterEmployees returns employees whose salary is at least minSalary,
// ordered by ascending ID.
//
// SQL:
//
//	SELECT id, name, department, salary
//	FROM employees
//	WHERE salary >= $1
//	ORDER BY id;
//
// 日本語: SQL の「WHERE salary >= $1（引数 minSalary）」と「ORDER BY id」を再現する関数である。
// 対応する SQL の意味: 給与が minSalary 以上（$1 は等号を含む）の行だけを残し、id の昇順に並べて返す。
// 実装方針: まず各行の述語（Salary >= minSalary）を評価して残す行を集め、次に ID の昇順でソートする。入力スライス自体は書き換えない。
// 学習ポイント:
//   - WHERE の述語は「行ごとに真偽を判定する条件式」である。境界値（salary == minSalary）は「以上（>=）」のため残る点に注意する（「より大きい（>）」ではない）。
//   - ORDER BY id があるため、結果の並び順が仕様の一部になる。テストは並び順まで含めて比較する。
//   - ソートはコピーに対して行い、呼び出し元の入力を変更しないこと。
//   - 一致する行がなければ空の結果を返し、空入力でも空を返す。
func FilterEmployees(employees []Employee, minSalary int) []Employee {
	// TODO（学習者）: ここに実装を書く。panic を置き換えること。
	// 述語 Salary >= minSalary で行を絞り込んだ後、ID 昇順にソートするのが素直な実装である。
	panic("not implemented")
}
