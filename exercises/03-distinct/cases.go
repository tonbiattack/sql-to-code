// このファイルは exercise と solution の両方で共有するテストケースを定義する。
// テストデータ自体が「何を確認するケースか」をコメントで明示し、学習者が仕様を確認できるようにする。

package exercise03

// TestCase is a shared test case used by both the exercise and the solution.
// 日本語: 1つのテストケースのまとまりである。
// Name はケースの説明、Input は employees テーブルの入力行、Want は期待する DISTINCT 結果の行を表す。
type TestCase struct {
	Name  string           // ケース名（テスト実行時にサブテスト名として表示される）
	Input []Employee       // 入力（employees テーブルの行の集合。id は重複判定に使われない）
	Want  []DepartmentCity // 期待する出力（重複のない (department, city) の組の集合。順序は問わない）
}

// TestCases returns the shared test cases.
// 日本語: 全テストケースの一覧を返す。
// 各ケースが境界条件の何を確認するかを、各ケースの前に日本語コメントで説明する。
func TestCases() []TestCase {
	return []TestCase{
		// ケース1: 完全に同じ組の重複が1行にまとまることの確認。
		// (Sales, Tokyo) が2行あっても出力は1行だけになる。id が違っても組が同じなら重複とみなす。
		{
			Name: "removes duplicate pairs",
			Input: []Employee{
				{ID: 1, Department: "Sales", City: "Tokyo"},
				{ID: 2, Department: "Sales", City: "Tokyo"},
				{ID: 3, Department: "Engineering", City: "Tokyo"},
			},
			Want: []DepartmentCity{
				{Department: "Sales", City: "Tokyo"},
				{Department: "Engineering", City: "Tokyo"},
			},
		},
		// ケース2: department が同じでも city が違えば別の行として残ることの確認。
		// 複合キー（組）で判定するため、(Sales, Tokyo) と (Sales, Osaka) は別物として両方残る。
		// department だけ（単独キー）で重複判定してしまう間違いを検出するケースである。
		{
			Name: "same department with different cities",
			Input: []Employee{
				{ID: 1, Department: "Sales", City: "Tokyo"},
				{ID: 2, Department: "Sales", City: "Osaka"},
				{ID: 3, Department: "Sales", City: "Tokyo"},
			},
			Want: []DepartmentCity{
				{Department: "Sales", City: "Tokyo"},
				{Department: "Sales", City: "Osaka"},
			},
		},
		// ケース3: city が同じでも department が違えば別の行として残ることの確認。
		// ケース2の department / city 入れ替え版。どちらか一方の列だけを見る実装を検出する。
		{
			Name: "same city with different departments",
			Input: []Employee{
				{ID: 1, Department: "Sales", City: "Tokyo"},
				{ID: 2, Department: "Engineering", City: "Tokyo"},
			},
			Want: []DepartmentCity{
				{Department: "Sales", City: "Tokyo"},
				{Department: "Engineering", City: "Tokyo"},
			},
		},
		// ケース4: 空入力の確認（境界条件）。
		// 行が0件でも空の結果を返すことを確認する。
		{
			Name:  "empty input",
			Input: []Employee{},
			Want:  []DepartmentCity{},
		},
	}
}
