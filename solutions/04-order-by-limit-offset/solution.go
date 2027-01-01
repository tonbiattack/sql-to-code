package solution04

import (
	"sort"

	exercise04 "github.com/tonbiattack/sql-to-code/exercises/04-order-by-limit-offset"
)

// TopEmployees returns a page of employees ordered by salary DESC, id ASC.
//
// SQL:
//
//	SELECT id, name, salary
//	FROM employees
//	ORDER BY salary DESC, id ASC
//	LIMIT $1 OFFSET $2;
func TopEmployees(employees []exercise04.Employee, limit, offset int) []exercise04.EmployeeSummary {
	if limit < 0 {
		limit = 0
	}
	if offset < 0 {
		offset = 0
	}
	if limit == 0 || offset >= len(employees) {
		return []exercise04.EmployeeSummary{}
	}

	sorted := make([]exercise04.Employee, len(employees))
	copy(sorted, employees)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Salary != sorted[j].Salary {
			return sorted[i].Salary > sorted[j].Salary
		}
		return sorted[i].ID < sorted[j].ID
	})

	end := len(sorted)
	if limit < end-offset {
		end = offset + limit
	}
	result := make([]exercise04.EmployeeSummary, 0, end-offset)
	for _, e := range sorted[offset:end] {
		result = append(result, exercise04.EmployeeSummary{
			ID:     e.ID,
			Name:   e.Name,
			Salary: e.Salary,
		})
	}
	return result
}
