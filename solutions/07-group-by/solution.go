package solution07

import (
	"sort"

	exercise07 "github.com/tonbiattack/sql-to-code/exercises/07-group-by"
)

type aggregate struct {
	count int
	total int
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
func AggregateByDepartment(employees []exercise07.Employee) []exercise07.DepartmentStats {
	byDepartment := make(map[string]*aggregate)
	for _, e := range employees {
		agg, ok := byDepartment[e.Department]
		if !ok {
			agg = &aggregate{}
			byDepartment[e.Department] = agg
		}
		agg.count++
		agg.total += e.Salary
	}

	departments := make([]string, 0, len(byDepartment))
	for d := range byDepartment {
		departments = append(departments, d)
	}
	sort.Strings(departments)

	result := make([]exercise07.DepartmentStats, 0, len(departments))
	for _, d := range departments {
		agg := byDepartment[d]
		result = append(result, exercise07.DepartmentStats{
			Department: d,
			Count:      agg.count,
			Total:      agg.total,
			Average:    float64(agg.total) / float64(agg.count),
		})
	}
	return result
}
