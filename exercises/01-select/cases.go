// このファイルは exercise と solution の両方で共有するテストケースを定義する。
// テストデータ自体が「何を確認するケースか」をコメントで明示し、学習者が仕様を確認できるようにする。

package exercise01

// TestCase is a shared test case used by both the exercise and the solution.
// 日本語: 1つのテストケースのまとまりである。
// Name はケースの説明、Input は employees テーブルの入力行、Want は期待する出力行を表す。
type TestCase struct {
	Name  string            // ケース名（テスト実行時にサブテスト名として表示される）
	Input []Employee        // 入力（employees テーブルの行の集合）
	Want  []EmployeeSummary // 期待する出力（SELECT の結果の行の集合、順序は問わない）
}

// TestCases returns the shared test cases.
// 日本語: 全テストケースの一覧を返す。
// 各ケースが境界条件の何を確認するかを、各ケースの前に日本語コメントで説明する。
func TestCases() []TestCase {
	return []TestCase{
		// ケース1: 全行を射影することの確認。
		// 入力3行すべてについて salary を捨て、id・name・department だけが出力に含まれることを確認する。
		// ORDER BY がないため Want の行順は入力順とは限らず、テストは順序なしで比較する。
		{
			Name: "projects every row",
			Input: []Employee{
				{ID: 3, Name: "Aki", Department: "Sales", Salary: 520},
				{ID: 1, Name: "Ren", Department: "Engineering", Salary: 700},
				{ID: 2, Name: "Mika", Department: "Sales", Salary: 610},
			},
			Want: []EmployeeSummary{
				{ID: 1, Name: "Ren", Department: "Engineering"},
				{ID: 2, Name: "Mika", Department: "Sales"},
				{ID: 3, Name: "Aki", Department: "Sales"},
			},
		},
		// ケース2: 空入力の確認（境界条件）。
		// 行が0件のテーブルからは空の結果が返ることを確認する。エラーや panic になってはいけない。
		{
			Name:  "empty input",
			Input: []Employee{},
			Want:  []EmployeeSummary{},
		},
		// ケース3: 重複が保持されることの確認。
		// DISTINCT をしていないため、id・name・department が同じ行が2行あれば、salary が違っても（射影後は同じ行として）2行とも出力に残る。
		// 「重複除去を勝手にしないこと」を確認する境界ケースである。
		{
			Name: "duplicate rows are kept",
			Input: []Employee{
				{ID: 1, Name: "Aki", Department: "Sales", Salary: 500},
				{ID: 1, Name: "Aki", Department: "Sales", Salary: 600},
			},
			Want: []EmployeeSummary{
				{ID: 1, Name: "Aki", Department: "Sales"},
				{ID: 1, Name: "Aki", Department: "Sales"},
			},
		},
	}
}
