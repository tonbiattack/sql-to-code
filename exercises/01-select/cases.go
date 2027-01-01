package exercise01

// TestCase is a shared test case used by both the exercise and the solution.
type TestCase struct {
	Name  string
	Input []Employee
	Want  []EmployeeSummary
}

// TestCases returns the shared test cases.
func TestCases() []TestCase {
	return []TestCase{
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
		{
			Name:  "empty input",
			Input: []Employee{},
			Want:  []EmployeeSummary{},
		},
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
