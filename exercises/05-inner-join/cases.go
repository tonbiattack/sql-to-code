package exercise05

// TestCase is a shared test case used by both the exercise and the solution.
type TestCase struct {
	Name      string
	Orders    []Order
	Customers []Customer
	Want      []OrderCustomer
}

// TestCases returns the shared test cases.
func TestCases() []TestCase {
	return []TestCase{
		{
			Name: "joins matching orders and drops unmatched ones",
			Orders: []Order{
				{ID: 101, CustomerID: 1},
				{ID: 102, CustomerID: 2},
				{ID: 103, CustomerID: 9},
			},
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
				{ID: 2, Name: "Ren"},
			},
			Want: []OrderCustomer{
				{OrderID: 101, CustomerName: "Aki"},
				{OrderID: 102, CustomerName: "Ren"},
			},
		},
		{
			Name: "one customer with many orders",
			Orders: []Order{
				{ID: 103, CustomerID: 1},
				{ID: 101, CustomerID: 1},
				{ID: 102, CustomerID: 2},
			},
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
				{ID: 2, Name: "Ren"},
			},
			Want: []OrderCustomer{
				{OrderID: 101, CustomerName: "Aki"},
				{OrderID: 102, CustomerName: "Ren"},
				{OrderID: 103, CustomerName: "Aki"},
			},
		},
		{
			Name: "customers without orders produce no rows",
			Orders: []Order{
				{ID: 101, CustomerID: 1},
			},
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
				{ID: 2, Name: "Ren"},
			},
			Want: []OrderCustomer{
				{OrderID: 101, CustomerName: "Aki"},
			},
		},
		{
			Name:      "empty orders",
			Orders:    []Order{},
			Customers: []Customer{{ID: 1, Name: "Aki"}},
			Want:      []OrderCustomer{},
		},
		{
			Name:      "empty customers",
			Orders:    []Order{{ID: 101, CustomerID: 1}},
			Customers: []Customer{},
			Want:      []OrderCustomer{},
		},
		{
			Name: "duplicate customer rows produce duplicate results",
			Orders: []Order{
				{ID: 101, CustomerID: 1},
			},
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
				{ID: 1, Name: "Aki"},
			},
			Want: []OrderCustomer{
				{OrderID: 101, CustomerName: "Aki"},
				{OrderID: 101, CustomerName: "Aki"},
			},
		},
	}
}
