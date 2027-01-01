package solution06

import (
	"sort"

	exercise06 "github.com/tonbiattack/sql-to-code/exercises/06-left-join"
)

// LeftJoin returns every customer together with each of its orders.
// Customers without orders are kept with a nil OrderID.
//
// SQL:
//
//	SELECT c.id AS customer_id, c.name AS customer_name, o.id AS order_id
//	FROM customers AS c
//	LEFT JOIN orders AS o ON o.customer_id = c.id
//	ORDER BY c.id, o.id;
func LeftJoin(customers []exercise06.Customer, orders []exercise06.Order) []exercise06.CustomerOrder {
	ordersByCustomer := make(map[int][]int, len(customers))
	for _, o := range orders {
		ordersByCustomer[o.CustomerID] = append(ordersByCustomer[o.CustomerID], o.ID)
	}

	result := make([]exercise06.CustomerOrder, 0, len(customers))
	for _, c := range customers {
		ids := ordersByCustomer[c.ID]
		if len(ids) == 0 {
			result = append(result, exercise06.CustomerOrder{
				CustomerID:   c.ID,
				CustomerName: c.Name,
				OrderID:      nil,
			})
			continue
		}
		for _, id := range ids {
			orderID := id
			result = append(result, exercise06.CustomerOrder{
				CustomerID:   c.ID,
				CustomerName: c.Name,
				OrderID:      &orderID,
			})
		}
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].CustomerID != result[j].CustomerID {
			return result[i].CustomerID < result[j].CustomerID
		}
		a, b := result[i].OrderID, result[j].OrderID
		if a == nil || b == nil {
			return a != nil && b == nil // NULLS LAST
		}
		return *a < *b
	})
	return result
}
