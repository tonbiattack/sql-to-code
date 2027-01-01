// このファイルは exercise と solution の両方で共有するテストケースを定義する。
// テストデータ自体が「何を確認するケースか」をコメントで明示し、学習者が仕様を確認できるようにする。

package exercise02

// TestCase is a shared test case used by both the exercise and the solution.
// 日本語: 1つのテストケースのまとまりである。
// Name はケースの説明、Input は employees テーブルの入力行、MinSalary は WHERE の閾値（$1）、Want は期待する出力行を表す。
type TestCase struct {
	Name      string     // ケース名（テスト実行時にサブテスト名として表示される）
	Input     []Employee // 入力（employees テーブルの行の集合）
	MinSalary int        // WHERE salary >= $1 の閾値（SQL のプレースホルダ $1 に対応）
	Want      []Employee // 期待する出力（id 昇順に並んだ行の集合）
}

// TestCases returns the shared test cases.
// 日本語: 全テストケースの一覧を返す。
// 各ケースが境界条件の何を確認するかを、各ケースの前に日本語コメントで説明する。
func TestCases() []TestCase {
	return []TestCase{
		// ケース1: 閾値以上の行だけが残り、id 昇順になることの確認。
		// salary=400 の行は除外され、500 と700 の行が残る。入力順は 3,1,2 だが、出力は id 昇順 1,2 にならなければならない（ORDER BY の確認）。
		{
			Name: "keeps rows at or above the threshold and sorts by id",
			Input: []Employee{
				{ID: 3, Name: "Aki", Department: "Sales", Salary: 400},
				{ID: 1, Name: "Ren", Department: "Engineering", Salary: 500},
				{ID: 2, Name: "Mika", Department: "Sales", Salary: 700},
			},
			MinSalary: 500,
			Want: []Employee{
				{ID: 1, Name: "Ren", Department: "Engineering", Salary: 500},
				{ID: 2, Name: "Mika", Department: "Sales", Salary: 700},
			},
		},
		// ケース2: 境界値（salary == minSalary）は残ることの確認。
		// 述語は「>=」であり、閾値と等しい 500 は含め、499 は除く。「>」と書き間違えるとこのケースで落ちる。
		{
			Name: "boundary value is included",
			Input: []Employee{
				{ID: 1, Name: "Ren", Department: "Engineering", Salary: 500},
				{ID: 2, Name: "Mika", Department: "Sales", Salary: 499},
			},
			MinSalary: 500,
			Want: []Employee{
				{ID: 1, Name: "Ren", Department: "Engineering", Salary: 500},
			},
		},
		// ケース3: 一致する行が1件もない場合の確認。
		// 結果は空でなければならず、panic や nil の扱いで問題にならないことを確認する。
		{
			Name: "no matching rows",
			Input: []Employee{
				{ID: 1, Name: "Ren", Department: "Engineering", Salary: 300},
			},
			MinSalary: 500,
			Want:      []Employee{},
		},
		// ケース4: 空入力の確認（境界条件）。
		// 行が0件でも空の結果を返すことを確認する。
		{
			Name:      "empty input",
			Input:     []Employee{},
			MinSalary: 500,
			Want:      []Employee{},
		},
		// ケース5: 負の閾値でも述語どおりに判定されることの確認。
		// MinSalary=-100 のとき、salary が 0 や -10 の行もすべて閾値以上となり、全行が残る。
		// 「閾値が負だから全除外」といった勝手な分岐を入れないことを確認する。
		{
			Name: "negative threshold keeps every row",
			Input: []Employee{
				{ID: 2, Name: "Mika", Department: "Sales", Salary: 0},
				{ID: 1, Name: "Ren", Department: "Engineering", Salary: -10},
			},
			MinSalary: -100,
			Want: []Employee{
				{ID: 1, Name: "Ren", Department: "Engineering", Salary: -10},
				{ID: 2, Name: "Mika", Department: "Sales", Salary: 0},
			},
		},
	}
}
