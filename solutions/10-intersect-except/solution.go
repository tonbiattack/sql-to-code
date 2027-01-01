package solution10

// IntersectNames returns the distinct names that appear in both inputs.
//
// SQL:
//
//	SELECT name FROM customers
//	INTERSECT
//	SELECT name FROM suppliers;
func IntersectNames(customers, suppliers []string) []string {
	inSuppliers := make(map[string]struct{}, len(suppliers))
	for _, name := range suppliers {
		inSuppliers[name] = struct{}{}
	}

	seen := make(map[string]struct{}, len(customers))
	result := make([]string, 0)
	for _, name := range customers {
		if _, ok := inSuppliers[name]; !ok {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		result = append(result, name)
	}
	return result
}

// ExceptNames returns the distinct names that appear in customers but not in suppliers.
//
// SQL:
//
//	SELECT name FROM customers
//	EXCEPT
//	SELECT name FROM suppliers;
func ExceptNames(customers, suppliers []string) []string {
	inSuppliers := make(map[string]struct{}, len(suppliers))
	for _, name := range suppliers {
		inSuppliers[name] = struct{}{}
	}

	seen := make(map[string]struct{}, len(customers))
	result := make([]string, 0)
	for _, name := range customers {
		if _, ok := inSuppliers[name]; ok {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		result = append(result, name)
	}
	return result
}
