package exercise04

// Employee is a row of the employees table.
type Employee struct {
	ID     int
	Name   string
	Salary int
}

// EmployeeSummary is one projected row of the result.
type EmployeeSummary struct {
	ID     int
	Name   string
	Salary int
}

// TopEmployees returns a page of employees ordered by salary DESC, id ASC.
//
// SQL:
//
//	SELECT id, name, salary
//	FROM employees
//	ORDER BY salary DESC, id ASC
//	LIMIT $1 OFFSET $2;
//
// Negative limit or offset values are treated as 0.
func TopEmployees(employees []Employee, limit, offset int) []EmployeeSummary {
	panic("not implemented")
}
