package exercise12

// TestCase is a shared test case used by both the exercise and the solution.
type TestCase struct {
	Name  string
	Input []Employee
	Want  []Ranking
}

// TestCases returns the shared test cases.
func TestCases() []TestCase {
	return []TestCase{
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
		{
			Name: "single employee",
			Input: []Employee{
				{ID: 1, Department: "Sales", Name: "Aki", Salary: 500},
			},
			Want: []Ranking{
				{Department: "Sales", Name: "Aki", Salary: 500, RowNumber: 1, Rank: 1},
			},
		},
		{
			Name:  "empty input",
			Input: []Employee{},
			Want:  []Ranking{},
		},
	}
}
