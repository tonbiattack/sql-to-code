package exercise01

// Employee is a row of the employees table.
type Employee struct {
	ID         int
	Name       string
	Department string
	Salary     int
}

// EmployeeSummary is the projection required by the SQL query.
type EmployeeSummary struct {
	ID         int
	Name       string
	Department string
}

// SelectEmployees returns id, name and department for every employee.
//
// SQL:
//
//	SELECT id, name, department FROM employees;
//
// The SQL query has no ORDER BY, so the order of the result is not specified.
func SelectEmployees(employees []Employee) []EmployeeSummary {
	panic("not implemented")
}
