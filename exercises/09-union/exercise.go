package exercise09

// UnionNames returns the distinct names that appear in either input.
//
// SQL:
//
//	SELECT name FROM customers
//	UNION
//	SELECT name FROM suppliers;
//
// UNION removes duplicates, including duplicates within each input.
// The order of the result is not specified.
func UnionNames(customers, suppliers []string) []string {
	panic("not implemented")
}

// UnionAllNames returns every name from both inputs, keeping duplicates.
//
// SQL:
//
//	SELECT name FROM customers
//	UNION ALL
//	SELECT name FROM suppliers;
//
// The order of the result is not specified.
func UnionAllNames(customers, suppliers []string) []string {
	panic("not implemented")
}
