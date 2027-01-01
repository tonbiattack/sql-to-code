// このファイルは ROW_NUMBER / RANK 演習で使う共有テストケース（入力と期待出力）を定義する。
// 演習側と解答側の両方のテストで同じケースを使い、同順位の扱いの解釈がずれないようにしている。
package exercise12

// TestCase is a shared test case used by both the exercise and the solution.
// TestCase はテスト1件分の「入力と期待出力のセット」を表す。
// Name はサブテスト名、Input は employees テーブルに相当する行の集合、
// Want はウィンドウ関数の結果（Ranking の1社員1行）に相当する。
type TestCase struct {
	Name  string
	Input []Employee
	Want  []Ranking
}

// TestCases returns the shared test cases.
// TestCases は共有テストケースの一覧を返す。
// 各ケースが「何の境界条件を確認するか」をコメントで示す。
func TestCases() []TestCase {
	return []TestCase{
		// 基本ケース: 2部署それぞれで同順位があることを確認する。
		// Engineering は給与800が2人で RANK が1, 1 になり、次の順位が3に飛ぶこと（1, 1, 3）を検証する。
		// Sales は給与600が2人で RANK が2, 2 になり、次の順位が4に飛ぶこと（1, 2, 2, 4）を検証する。
		// 一方 ROW_NUMBER は同額でも id 昇順で 1, 2, 3, ... と一意になることと、
		// PARTITION BY により順位が部署ごとに独立して1から始まることもあわせて確認する。
		// また最終結果が department 昇順・row_number 昇順になることも検証する。
		{
			Name: "ranks ties with gaps within each department",
			Input: []Employee{
				{ID: 1, Department: "Sales", Name: "Aki", Salary: 700},
				{ID: 2, Department: "Sales", Name: "Ren", Salary: 600},
				{ID: 3, Department: "Sales", Name: "Mika", Salary: 600},
				{ID: 4, Department: "Sales", Name: "Sora", Salary: 500},
				{ID: 5, Department: "Engineering", Name: "Kana", Salary: 800},
				{ID: 6, Department: "Engineering", Name: "Taro", Salary: 800},
				{ID: 7, Department: "Engineering", Name: "Yui", Salary: 700},
			},
			Want: []Ranking{
				{Department: "Engineering", Name: "Kana", Salary: 800, RowNumber: 1, Rank: 1},
				{Department: "Engineering", Name: "Taro", Salary: 800, RowNumber: 2, Rank: 1},
				{Department: "Engineering", Name: "Yui", Salary: 700, RowNumber: 3, Rank: 3},
				{Department: "Sales", Name: "Aki", Salary: 700, RowNumber: 1, Rank: 1},
				{Department: "Sales", Name: "Ren", Salary: 600, RowNumber: 2, Rank: 2},
				{Department: "Sales", Name: "Mika", Salary: 600, RowNumber: 3, Rank: 2},
				{Department: "Sales", Name: "Sora", Salary: 500, RowNumber: 4, Rank: 4},
			},
		},
		// 単独ケース: 1人だけの部署では ROW_NUMBER も RANK も1になることを確認する。
		// 部署が変わるたびに順位をリセットする処理の最小単位を検証する。
		{
			Name: "single employee",
			Input: []Employee{
				{ID: 1, Department: "Sales", Name: "Aki", Salary: 500},
			},
			Want: []Ranking{
				{Department: "Sales", Name: "Aki", Salary: 500, RowNumber: 1, Rank: 1},
			},
		},
		// 空入力ケース: 行が0件なら結果も空になることを確認する。
		{
			Name:  "empty input",
			Input: []Employee{},
			Want:  []Ranking{},
		},
	}
}
