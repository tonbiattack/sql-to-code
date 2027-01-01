package solution08

import (
	"sort"

	exercise08 "github.com/tonbiattack/sql-to-code/exercises/08-having"
)

type aggregate struct {
	count int
	total int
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
func DepartmentsWithAtLeast(employees []exercise08.Employee, minCount int) []exercise08.DepartmentSummary {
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

	result := make([]exercise08.DepartmentSummary, 0, len(departments))
	for _, d := range departments {
		agg := byDepartment[d]
		if agg.count < minCount {
			continue
		}
		result = append(result, exercise08.DepartmentSummary{
			Department: d,
			Count:      agg.count,
			Total:      agg.total,
		})
	}
	return result
}
