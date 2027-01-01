// このファイルは HAVING 演習で使う共有テストケース（入力・条件・期待出力）を定義する。
// 演習側と解答側の両方のテストで同じケースを使い、境界条件の解釈がずれないようにしている。
package exercise08

// TestCase is a shared test case used by both the exercise and the solution.
// TestCase はテスト1件分の「入力・HAVING 条件・期待出力のセット」を表す。
// Name はサブテスト名、Input は employees テーブルの行、MinCount は HAVING の $1、
// Want は条件を通ったグループの結果（DepartmentSummary の1部署1行）に相当する。
type TestCase struct {
	Name     string
	Input    []Employee
	MinCount int
	Want     []DepartmentSummary
}

// TestCases returns the shared test cases.
// TestCases は共有テストケースの一覧を返す。
// 各ケースが「何の境界条件を確認するか」をコメントで示す。
func TestCases() []TestCase {
	// 全ケース共通の土台データ: Sales 2人・合計1100、Engineering 3人・合計2400、Marketing 1人・合計400。
	// 件数の異なる3部署を用意し、HAVING の絞り込み方をケースごとに変えて確認できるようにしている。
	base := []Employee{
		{ID: 1, Department: "Sales", Salary: 500},
		{ID: 2, Department: "Sales", Salary: 600},
		{ID: 3, Department: "Engineering", Salary: 700},
		{ID: 4, Department: "Engineering", Salary: 800},
		{ID: 5, Department: "Engineering", Salary: 900},
		{ID: 6, Department: "Marketing", Salary: 400},
	}
	return []TestCase{
		// 基本ケース: minCount=2 で、2人以上の部署（Engineering と Sales）だけが残ることを確認する。
		// 1人の Marketing が HAVING で除外されることと、結果が department 昇順であることも確認する。
		{
			Name:     "keeps groups at or above the minimum count",
			Input:    base,
			MinCount: 2,
			Want: []DepartmentSummary{
				{Department: "Engineering", Count: 3, Total: 2400},
				{Department: "Sales", Count: 2, Total: 1100},
			},
		},
		// 境界ケース: minCount=3 で、件数がちょうど3の Engineering だけが残ることを確認する。
		// HAVING COUNT(*) >= $1 の「等号側」も結果に含める仕様（境界値の扱い）を検証する。
		{
			Name:     "boundary count is included",
			Input:    base,
			MinCount: 3,
			Want: []DepartmentSummary{
				{Department: "Engineering", Count: 3, Total: 2400},
			},
		},
		// 全件除外ケース: minCount=10 ではどの部署も条件を満たさず、空の結果になることを確認する。
		{
			Name:     "no group meets the condition",
			Input:    base,
			MinCount: 10,
			Want:     []DepartmentSummary{},
		},
		// 境界ケース: minCount=0 ではすべてのグループが残ることを確認する。
		// 件数は常に0以上であるため、0人のグループは存在せず、全部署が条件を満たす。
		{
			Name:     "zero keeps every group",
			Input:    base,
			MinCount: 0,
			Want: []DepartmentSummary{
				{Department: "Engineering", Count: 3, Total: 2400},
				{Department: "Marketing", Count: 1, Total: 400},
				{Department: "Sales", Count: 2, Total: 1100},
			},
		},
		// 負の境界ケース: minCount=-5 でもすべてのグループが残ることを確認する。
		// minCount <= 0 のときは特別扱いせず、COUNT(*) >= minCount が常に真になることに注目する。
		{
			Name:     "negative minimum keeps every group",
			Input:    base,
			MinCount: -5,
			Want: []DepartmentSummary{
				{Department: "Engineering", Count: 3, Total: 2400},
				{Department: "Marketing", Count: 1, Total: 400},
				{Department: "Sales", Count: 2, Total: 1100},
			},
		},
		// 空入力ケース: 行が0件ならグループも0件で、minCount=1 でも空の結果になることを確認する。
		{
			Name:     "empty input produces no groups",
			Input:    []Employee{},
			MinCount: 1,
			Want:     []DepartmentSummary{},
		},
	}
}
