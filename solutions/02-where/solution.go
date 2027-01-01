package solution02

import (
	"sort"

	exercise02 "github.com/tonbiattack/sql-to-code/exercises/02-where"
)

// FilterEmployees returns employees with salary >= minSalary, ordered by ID.
//
// SQL:
//
//	SELECT id, name, department, salary
//	FROM employees
//	WHERE salary >= $1
//	ORDER BY id;
func FilterEmployees(employees []exercise02.Employee, minSalary int) []exercise02.Employee {
	result := make([]exercise02.Employee, 0, len(employees))
	for _, e := range employees {
		if e.Salary >= minSalary {
			result = append(result, e)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result
}
