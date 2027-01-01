// このファイルは GROUP BY 演習で使う共有テストケース（入力と期待出力）を定義する。
// 演習側と解答側の両方のテストで同じケースを使い、仕様の解釈がずれないようにしている。
package exercise07

// TestCase is a shared test case used by both the exercise and the solution.
// TestCase はテスト1件分の「入力と期待出力のセット」を表す。
// Name はサブテスト名、Input は employees テーブルに相当する行の集合、
// Want は GROUP BY の結果（DepartmentStats の1部署1行）に相当する。
type TestCase struct {
	Name  string
	Input []Employee
	Want  []DepartmentStats
}

// TestCases returns the shared test cases.
// TestCases は共有テストケースの一覧を返す。
// 各ケースが「何の境界条件を確認するか」をコメントで示す。
func TestCases() []TestCase {
	return []TestCase{
		// 基本ケース: 2つの部署を集計し、結果が department 昇順になることを確認する。
		// Sales は2行あるため COUNT が2、SUM が1200、AVG が600 になることもあわせて確認する。
		{
			Name: "aggregates each department",
			Input: []Employee{
				{ID: 1, Department: "Sales", Salary: 500},
				{ID: 2, Department: "Engineering", Salary: 600},
				{ID: 3, Department: "Sales", Salary: 700},
			},
			Want: []DepartmentStats{
				{Department: "Engineering", Count: 1, Total: 600, Average: 600},
				{Department: "Sales", Count: 2, Total: 1200, Average: 600},
			},
		},
		// 小数になる平均のケース: 500 と 701 の平均 600.5 を確認する。
		// AVG を整数除算で求めると 600 になってしまうため、float64 で割る仕様を検証する。
		{
			Name: "non-integer average",
			Input: []Employee{
				{ID: 1, Department: "Sales", Salary: 500},
				{ID: 2, Department: "Sales", Salary: 701},
			},
			Want: []DepartmentStats{
				{Department: "Sales", Count: 2, Total: 1201, Average: 600.5},
			},
		},
		// 並び順のケース: 入力順（Sales, Marketing, Engineering）と出力順が異なることを確認する。
		// ORDER BY department のとおり Engineering, Marketing, Sales の昇順で返すべきことを検証する。
		{
			Name: "sorts by department name",
			Input: []Employee{
				{ID: 1, Department: "Sales", Salary: 500},
				{ID: 2, Department: "Marketing", Salary: 600},
				{ID: 3, Department: "Engineering", Salary: 700},
			},
			Want: []DepartmentStats{
				{Department: "Engineering", Count: 1, Total: 700, Average: 700},
				{Department: "Marketing", Count: 1, Total: 600, Average: 600},
				{Department: "Sales", Count: 1, Total: 500, Average: 500},
			},
		},
		// 空入力のケース: 行が0件ならグループも0件で、空の結果になることを確認する。
		{
			Name:  "empty input produces no groups",
			Input: []Employee{},
			Want:  []DepartmentStats{},
		},
	}
}
