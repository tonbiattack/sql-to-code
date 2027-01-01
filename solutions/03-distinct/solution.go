package solution03

import exercise03 "github.com/tonbiattack/sql-to-code/exercises/03-distinct"

// DistinctDepartmentCities returns the distinct (department, city) pairs.
//
// SQL:
//
//	SELECT DISTINCT department, city FROM employees;
func DistinctDepartmentCities(employees []exercise03.Employee) []exercise03.DepartmentCity {
	seen := make(map[exercise03.DepartmentCity]struct{}, len(employees))
	result := make([]exercise03.DepartmentCity, 0, len(employees))
	for _, e := range employees {
		key := exercise03.DepartmentCity{Department: e.Department, City: e.City}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, key)
	}
	return result
}
