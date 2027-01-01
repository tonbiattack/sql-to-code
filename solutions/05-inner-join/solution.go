package solution05

import (
	"sort"

	exercise05 "github.com/tonbiattack/sql-to-code/exercises/05-inner-join"
)

// Join returns each order paired with its customer's name.
//
// SQL:
//
//	SELECT o.id AS order_id, c.name AS customer_name
//	FROM orders AS o
//	INNER JOIN customers AS c
//	  ON o.customer_id = c.id
//	ORDER BY o.id, c.name;
func Join(orders []exercise05.Order, customers []exercise05.Customer) []exercise05.OrderCustomer {
	byID := make(map[int][]exercise05.Customer, len(customers))
	for _, c := range customers {
		byID[c.ID] = append(byID[c.ID], c)
	}

	result := make([]exercise05.OrderCustomer, 0)
	for _, o := range orders {
		for _, c := range byID[o.CustomerID] {
			result = append(result, exercise05.OrderCustomer{
				OrderID:      o.ID,
				CustomerName: c.Name,
			})
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].OrderID != result[j].OrderID {
			return result[i].OrderID < result[j].OrderID
		}
		return result[i].CustomerName < result[j].CustomerName
	})
	return result
}
