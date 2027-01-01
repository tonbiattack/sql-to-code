package exercise11

// Customer is a row of the customers table.
type Customer struct {
	ID   int
	Name string
}

// Order is a row of the orders table.
type Order struct {
	ID         int
	CustomerID int
}

// CustomersWithOrders returns customers that have at least one order.
//
// SQL:
//
//	SELECT c.id, c.name
//	FROM customers AS c
//	WHERE EXISTS (SELECT 1 FROM orders AS o WHERE o.customer_id = c.id)
//	ORDER BY c.id;
func CustomersWithOrders(customers []Customer, orders []Order) []Customer {
	panic("not implemented")
}

// CustomersWithoutOrders returns customers that have no order.
//
// SQL:
//
//	SELECT c.id, c.name
//	FROM customers AS c
//	WHERE NOT EXISTS (SELECT 1 FROM orders AS o WHERE o.customer_id = c.id)
//	ORDER BY c.id;
func CustomersWithoutOrders(customers []Customer, orders []Order) []Customer {
	panic("not implemented")
}
