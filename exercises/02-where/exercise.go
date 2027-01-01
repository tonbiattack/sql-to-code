package exercise02

// Employee is a row of the employees table.
type Employee struct {
	ID         int
	Name       string
	Department string
	Salary     int
}

// FilterEmployees returns employees whose salary is at least minSalary,
// ordered by ascending ID.
//
// SQL:
//
//	SELECT id, name, department, salary
//	FROM employees
//	WHERE salary >= $1
//	ORDER BY id;
func FilterEmployees(employees []Employee, minSalary int) []Employee {
	panic("not implemented")
}
