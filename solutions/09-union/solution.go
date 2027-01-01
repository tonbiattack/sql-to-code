package solution09

// UnionNames returns the distinct names that appear in either input.
//
// SQL:
//
//	SELECT name FROM customers
//	UNION
//	SELECT name FROM suppliers;
func UnionNames(customers, suppliers []string) []string {
	seen := make(map[string]struct{}, len(customers)+len(suppliers))
	result := make([]string, 0, len(customers)+len(suppliers))
	for _, name := range customers {
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		result = append(result, name)
	}
	for _, name := range suppliers {
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		result = append(result, name)
	}
	return result
}

// UnionAllNames returns every name from both inputs, keeping duplicates.
//
// SQL:
//
//	SELECT name FROM customers
//	UNION ALL
//	SELECT name FROM suppliers;
func UnionAllNames(customers, suppliers []string) []string {
	result := make([]string, 0, len(customers)+len(suppliers))
	result = append(result, customers...)
	result = append(result, suppliers...)
	return result
}
