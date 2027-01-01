package exercise04

// TestCase is a shared test case used by both the exercise and the solution.
type TestCase struct {
	Name   string
	Input  []Employee
	Limit  int
	Offset int
	Want   []EmployeeSummary
}

// TestCases returns the shared test cases.
func TestCases() []TestCase {
	base := []Employee{
		{ID: 3, Name: "Aki", Salary: 600},
		{ID: 1, Name: "Ren", Salary: 700},
		{ID: 2, Name: "Mika", Salary: 600},
		{ID: 4, Name: "Sora", Salary: 500},
	}
	return []TestCase{
		{
			Name:   "orders by salary desc then id asc",
			Input:  base,
			Limit:  10,
			Offset: 0,
			Want: []EmployeeSummary{
				{ID: 1, Name: "Ren", Salary: 700},
				{ID: 2, Name: "Mika", Salary: 600},
				{ID: 3, Name: "Aki", Salary: 600},
				{ID: 4, Name: "Sora", Salary: 500},
			},
		},
		{
			Name:   "applies limit and offset after sorting",
			Input:  base,
			Limit:  2,
			Offset: 1,
			Want: []EmployeeSummary{
				{ID: 2, Name: "Mika", Salary: 600},
				{ID: 3, Name: "Aki", Salary: 600},
			},
		},
		{
			Name:   "offset past the end",
			Input:  base,
			Limit:  5,
			Offset: 10,
			Want:   []EmployeeSummary{},
		},
		{
			Name:   "limit zero returns no rows",
			Input:  base,
			Limit:  0,
			Offset: 0,
			Want:   []EmployeeSummary{},
		},
		{
			Name:   "negative limit and offset are treated as zero",
			Input:  base,
			Limit:  -1,
			Offset: -5,
			Want:   []EmployeeSummary{},
		},
		{
			Name: "negative offset starts from the first row",
			Input: []Employee{
				{ID: 2, Name: "Mika", Salary: 600},
				{ID: 1, Name: "Ren", Salary: 700},
			},
			Limit:  1,
			Offset: -1,
			Want: []EmployeeSummary{
				{ID: 1, Name: "Ren", Salary: 700},
			},
		},
		{
			Name:   "empty input",
			Input:  []Employee{},
			Limit:  10,
			Offset: 0,
			Want:   []EmployeeSummary{},
		},
	}
}
