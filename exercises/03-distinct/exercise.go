package exercise03

// Employee is a row of the employees table.
type Employee struct {
	ID         int
	Department string
	City       string
}

// DepartmentCity is one distinct (department, city) pair.
type DepartmentCity struct {
	Department string
	City       string
}

// DistinctDepartmentCities returns the distinct (department, city) pairs.
//
// SQL:
//
//	SELECT DISTINCT department, city FROM employees;
//
// The SQL query has no ORDER BY, so the order of the result is not specified.
func DistinctDepartmentCities(employees []Employee) []DepartmentCity {
	panic("not implemented")
}
