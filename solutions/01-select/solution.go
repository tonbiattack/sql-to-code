package solution01

import exercise01 "github.com/tonbiattack/sql-to-code/exercises/01-select"

// SelectEmployees returns the projected rows.
//
// SQL:
//
//	SELECT id, name, department FROM employees;
func SelectEmployees(employees []exercise01.Employee) []exercise01.EmployeeSummary {
	result := make([]exercise01.EmployeeSummary, 0, len(employees))
	for _, e := range employees {
		result = append(result, exercise01.EmployeeSummary{
			ID:         e.ID,
			Name:       e.Name,
			Department: e.Department,
		})
	}
	return result
}
