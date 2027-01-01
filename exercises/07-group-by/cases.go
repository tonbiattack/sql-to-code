package exercise07

// TestCase is a shared test case used by both the exercise and the solution.
type TestCase struct {
	Name  string
	Input []Employee
	Want  []DepartmentStats
}

// TestCases returns the shared test cases.
func TestCases() []TestCase {
	return []TestCase{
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
		{
			Name:  "empty input produces no groups",
			Input: []Employee{},
			Want:  []DepartmentStats{},
		},
	}
}
