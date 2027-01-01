package exercise05

// Order is a row of the orders table.
type Order struct {
	ID         int
	CustomerID int
}

// Customer is a row of the customers table.
type Customer struct {
	ID   int
	Name string
}

// OrderCustomer is one joined row.
type OrderCustomer struct {
	OrderID      int
	CustomerName string
}

// Join returns each order paired with its customer's name.
//
// SQL:
//
//	SELECT o.id AS order_id, c.name AS customer_name
//	FROM orders AS o
//	INNER JOIN customers AS c
//	  ON o.customer_id = c.id
//	ORDER BY o.id, c.name;
//
// Customer.ID is unique in this exercise.
func Join(orders []Order, customers []Customer) []OrderCustomer {
	panic("not implemented")
}
