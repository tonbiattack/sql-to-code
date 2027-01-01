package exercise08

// TestCase is a shared test case used by both the exercise and the solution.
type TestCase struct {
	Name     string
	Input    []Employee
	MinCount int
	Want     []DepartmentSummary
}

// TestCases returns the shared test cases.
func TestCases() []TestCase {
	base := []Employee{
		{ID: 1, Department: "Sales", Salary: 500},
		{ID: 2, Department: "Sales", Salary: 600},
		{ID: 3, Department: "Engineering", Salary: 700},
		{ID: 4, Department: "Engineering", Salary: 800},
		{ID: 5, Department: "Engineering", Salary: 900},
		{ID: 6, Department: "Marketing", Salary: 400},
	}
	return []TestCase{
		{
			Name:     "keeps groups at or above the minimum count",
			Input:    base,
			MinCount: 2,
			Want: []DepartmentSummary{
				{Department: "Engineering", Count: 3, Total: 2400},
				{Department: "Sales", Count: 2, Total: 1100},
			},
		},
		{
			Name:     "boundary count is included",
			Input:    base,
			MinCount: 3,
			Want: []DepartmentSummary{
				{Department: "Engineering", Count: 3, Total: 2400},
			},
		},
		{
			Name:     "no group meets the condition",
			Input:    base,
			MinCount: 10,
			Want:     []DepartmentSummary{},
		},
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
		{
			Name:     "empty input produces no groups",
			Input:    []Employee{},
			MinCount: 1,
			Want:     []DepartmentSummary{},
		},
	}
}
