package exercise08

// Employee is a row of the employees table.
type Employee struct {
	ID         int
	Department string
	Salary     int
}

// DepartmentSummary is one row of the grouped result.
type DepartmentSummary struct {
	Department string
	Count      int
	Total      int
}

// DepartmentsWithAtLeast returns departments that have at least minCount employees.
//
// SQL:
//
//	SELECT department, COUNT(*) AS employee_count, SUM(salary) AS total_salary
//	FROM employees
//	GROUP BY department
//	HAVING COUNT(*) >= $1
//	ORDER BY department;
//
// minCount values of 0 or less keep every group.
func DepartmentsWithAtLeast(employees []Employee, minCount int) []DepartmentSummary {
	panic("not implemented")
}
