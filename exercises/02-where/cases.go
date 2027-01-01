package exercise02

// TestCase is a shared test case used by both the exercise and the solution.
type TestCase struct {
	Name      string
	Input     []Employee
	MinSalary int
	Want      []Employee
}

// TestCases returns the shared test cases.
func TestCases() []TestCase {
	return []TestCase{
		{
			Name: "keeps rows at or above the threshold and sorts by id",
			Input: []Employee{
				{ID: 3, Name: "Aki", Department: "Sales", Salary: 400},
				{ID: 1, Name: "Ren", Department: "Engineering", Salary: 500},
				{ID: 2, Name: "Mika", Department: "Sales", Salary: 700},
			},
			MinSalary: 500,
			Want: []Employee{
				{ID: 1, Name: "Ren", Department: "Engineering", Salary: 500},
				{ID: 2, Name: "Mika", Department: "Sales", Salary: 700},
			},
		},
		{
			Name: "boundary value is included",
			Input: []Employee{
				{ID: 1, Name: "Ren", Department: "Engineering", Salary: 500},
				{ID: 2, Name: "Mika", Department: "Sales", Salary: 499},
			},
			MinSalary: 500,
			Want: []Employee{
				{ID: 1, Name: "Ren", Department: "Engineering", Salary: 500},
			},
		},
		{
			Name: "no matching rows",
			Input: []Employee{
				{ID: 1, Name: "Ren", Department: "Engineering", Salary: 300},
			},
			MinSalary: 500,
			Want:      []Employee{},
		},
		{
			Name:      "empty input",
			Input:     []Employee{},
			MinSalary: 500,
			Want:      []Employee{},
		},
		{
			Name: "negative threshold keeps every row",
			Input: []Employee{
				{ID: 2, Name: "Mika", Department: "Sales", Salary: 0},
				{ID: 1, Name: "Ren", Department: "Engineering", Salary: -10},
			},
			MinSalary: -100,
			Want: []Employee{
				{ID: 1, Name: "Ren", Department: "Engineering", Salary: -10},
				{ID: 2, Name: "Mika", Department: "Sales", Salary: 0},
			},
		},
	}
}
