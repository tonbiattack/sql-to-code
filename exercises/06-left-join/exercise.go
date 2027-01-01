package exercise06

// Customer is a row of the customers table.
type Customer struct {
	ID   int
	Name string
}

// Order is a row of the orders table. CustomerID is NOT NULL in this exercise.
type Order struct {
	ID         int
	CustomerID int
}

// CustomerOrder is one row of the LEFT JOIN result.
// OrderID is nil when the customer has no matching order (SQL NULL).
type CustomerOrder struct {
	CustomerID   int
	CustomerName string
	OrderID      *int
}

// LeftJoin returns every customer together with each of its orders.
// Customers without orders are kept with a nil OrderID.
//
// SQL:
//
//	SELECT c.id AS customer_id, c.name AS customer_name, o.id AS order_id
//	FROM customers AS c
//	LEFT JOIN orders AS o ON o.customer_id = c.id
//	ORDER BY c.id, o.id;
//
// The result is ordered by CustomerID ascending, then OrderID ascending with
// nil (SQL NULL) last, matching PostgreSQL's default NULLS LAST for ASC.
func LeftJoin(customers []Customer, orders []Order) []CustomerOrder {
	panic("not implemented")
}
