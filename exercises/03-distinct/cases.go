package exercise03

// TestCase is a shared test case used by both the exercise and the solution.
type TestCase struct {
	Name  string
	Input []Employee
	Want  []DepartmentCity
}

// TestCases returns the shared test cases.
func TestCases() []TestCase {
	return []TestCase{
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
		{
			Name:  "empty input",
			Input: []Employee{},
			Want:  []DepartmentCity{},
		},
	}
}
