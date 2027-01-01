package solution11

import (
	"sort"

	exercise11 "github.com/tonbiattack/sql-to-code/exercises/11-exists"
)

func customersByExistence(customers []exercise11.Customer, orders []exercise11.Order, wantExisting bool) []exercise11.Customer {
	hasOrder := make(map[int]struct{}, len(orders))
	for _, o := range orders {
		hasOrder[o.CustomerID] = struct{}{}
	}

	result := make([]exercise11.Customer, 0)
	for _, c := range customers {
		_, exists := hasOrder[c.ID]
		if exists == wantExisting {
			result = append(result, c)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result
}

// CustomersWithOrders returns customers that have at least one order.
//
// SQL:
//
//	SELECT c.id, c.name
//	FROM customers AS c
//	WHERE EXISTS (SELECT 1 FROM orders AS o WHERE o.customer_id = c.id)
//	ORDER BY c.id;
func CustomersWithOrders(customers []exercise11.Customer, orders []exercise11.Order) []exercise11.Customer {
	return customersByExistence(customers, orders, true)
}

// CustomersWithoutOrders returns customers that have no order.
//
// SQL:
//
//	SELECT c.id, c.name
//	FROM customers AS c
//	WHERE NOT EXISTS (SELECT 1 FROM orders AS o WHERE o.customer_id = c.id)
//	ORDER BY c.id;
func CustomersWithoutOrders(customers []exercise11.Customer, orders []exercise11.Order) []exercise11.Customer {
	return customersByExistence(customers, orders, false)
}
