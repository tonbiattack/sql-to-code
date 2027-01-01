package solution12

import (
	"sort"

	exercise12 "github.com/tonbiattack/sql-to-code/exercises/12-row-number-rank"
)

// RankEmployees returns ROW_NUMBER and RANK per department.
//
// SQL:
//
//	SELECT department,
//	       name,
//	       salary,
//	       ROW_NUMBER() OVER (PARTITION BY department ORDER BY salary DESC, id ASC) AS row_number,
//	       RANK()       OVER (PARTITION BY department ORDER BY salary DESC) AS rank
//	FROM employees
//	ORDER BY department, row_number;
func RankEmployees(employees []exercise12.Employee) []exercise12.Ranking {
	byDepartment := make(map[string][]exercise12.Employee)
	for _, e := range employees {
		byDepartment[e.Department] = append(byDepartment[e.Department], e)
	}

	departments := make([]string, 0, len(byDepartment))
	for d := range byDepartment {
		departments = append(departments, d)
	}
	sort.Strings(departments)

	result := make([]exercise12.Ranking, 0, len(employees))
	for _, d := range departments {
		group := byDepartment[d]
		sort.Slice(group, func(i, j int) bool {
			if group[i].Salary != group[j].Salary {
				return group[i].Salary > group[j].Salary
			}
			return group[i].ID < group[j].ID
		})

		rank := 0
		for i, e := range group {
			if i == 0 || e.Salary != group[i-1].Salary {
				rank = i + 1
			}
			result = append(result, exercise12.Ranking{
				Department: e.Department,
				Name:       e.Name,
				Salary:     e.Salary,
				RowNumber:  i + 1,
				Rank:       rank,
			})
		}
	}
	return result
}
