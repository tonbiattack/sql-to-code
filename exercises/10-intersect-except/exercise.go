package exercise10

// IntersectNames returns the distinct names that appear in both inputs.
//
// SQL:
//
//	SELECT name FROM customers
//	INTERSECT
//	SELECT name FROM suppliers;
//
// INTERSECT removes duplicates from the result.
// The order of the result is not specified.
func IntersectNames(customers, suppliers []string) []string {
	panic("not implemented")
}

// ExceptNames returns the distinct names that appear in customers but not in suppliers.
//
// SQL:
//
//	SELECT name FROM customers
//	EXCEPT
//	SELECT name FROM suppliers;
//
// EXCEPT removes duplicates from the result.
// The order of the result is not specified.
func ExceptNames(customers, suppliers []string) []string {
	panic("not implemented")
}
