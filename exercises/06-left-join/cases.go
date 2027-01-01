package exercise06

func intPtr(v int) *int {
	return &v
}

// TestCase is a shared test case used by both the exercise and the solution.
type TestCase struct {
	Name      string
	Customers []Customer
	Orders    []Order
	Want      []CustomerOrder
}

// TestCases returns the shared test cases.
func TestCases() []TestCase {
	return []TestCase{
		{
			Name: "keeps customers without orders",
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
				{ID: 2, Name: "Ren"},
			},
			Orders: []Order{
				{ID: 101, CustomerID: 1},
			},
			Want: []CustomerOrder{
				{CustomerID: 1, CustomerName: "Aki", OrderID: intPtr(101)},
				{CustomerID: 2, CustomerName: "Ren", OrderID: nil},
			},
		},
		{
			Name: "one customer with multiple orders",
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
			},
			Orders: []Order{
				{ID: 103, CustomerID: 1},
				{ID: 101, CustomerID: 1},
			},
			Want: []CustomerOrder{
				{CustomerID: 1, CustomerName: "Aki", OrderID: intPtr(101)},
				{CustomerID: 1, CustomerName: "Aki", OrderID: intPtr(103)},
			},
		},
		{
			Name: "orders of unknown customers are ignored",
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
			},
			Orders: []Order{
				{ID: 101, CustomerID: 1},
				{ID: 102, CustomerID: 9},
			},
			Want: []CustomerOrder{
				{CustomerID: 1, CustomerName: "Aki", OrderID: intPtr(101)},
			},
		},
		{
			Name: "no orders at all",
			Customers: []Customer{
				{ID: 2, Name: "Ren"},
				{ID: 1, Name: "Aki"},
			},
			Orders: []Order{},
			Want: []CustomerOrder{
				{CustomerID: 1, CustomerName: "Aki", OrderID: nil},
				{CustomerID: 2, CustomerName: "Ren", OrderID: nil},
			},
		},
		{
			Name:      "empty customers",
			Customers: []Customer{},
			Orders:    []Order{{ID: 101, CustomerID: 1}},
			Want:      []CustomerOrder{},
		},
		{
			Name: "duplicate customer rows are preserved",
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
				{ID: 1, Name: "Aki"},
			},
			Orders: []Order{
				{ID: 101, CustomerID: 1},
			},
			Want: []CustomerOrder{
				{CustomerID: 1, CustomerName: "Aki", OrderID: intPtr(101)},
				{CustomerID: 1, CustomerName: "Aki", OrderID: intPtr(101)},
			},
		},
	}
}
