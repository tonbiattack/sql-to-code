package exercise12

// Employee is a row of the employees table.
type Employee struct {
	ID         int
	Department string
	Name       string
	Salary     int
}

// Ranking is one row of the window-function result.
type Ranking struct {
	Department string
	Name       string
	Salary     int
	RowNumber  int
	Rank       int
}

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
//
// Ties in salary share the same RANK and leave gaps (1, 1, 3).
// ROW_NUMBER is unique and breaks ties by ascending ID.
func RankEmployees(employees []Employee) []Ranking {
	panic("not implemented")
}
