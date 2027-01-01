package exercise07

// Employee is a row of the employees table.
type Employee struct {
	ID         int
	Department string
	Salary     int
}

// DepartmentStats is one row of the grouped result.
type DepartmentStats struct {
	Department string
	Count      int
	Total      int
	Average    float64
}

// AggregateByDepartment returns COUNT(*), SUM(salary) and AVG(salary)
// for each department, ordered by department name.
//
// SQL:
//
//	SELECT department,
//	       COUNT(*) AS employee_count,
//	       SUM(salary) AS total_salary,
//	       AVG(salary) AS average_salary
//	FROM employees
//	GROUP BY department
//	ORDER BY department;
//
// Salary is non-negative and the sum fits in int. AVG is returned as a float64.
func AggregateByDepartment(employees []Employee) []DepartmentStats {
	panic("not implemented")
}
