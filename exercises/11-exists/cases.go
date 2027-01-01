package exercise11

// TestCase is a shared test case used by both the exercise and the solution.
type TestCase struct {
	Name      string
	Customers []Customer
	Orders    []Order
	WantWith  []Customer
	WantNot   []Customer
}

// TestCases returns the shared test cases.
func TestCases() []TestCase {
	return []TestCase{
		{
			Name: "splits customers by the existence of orders",
			Customers: []Customer{
				{ID: 3, Name: "Mika"},
				{ID: 1, Name: "Aki"},
				{ID: 2, Name: "Ren"},
			},
			Orders: []Order{
				{ID: 101, CustomerID: 1},
				{ID: 102, CustomerID: 1},
				{ID: 103, CustomerID: 2},
			},
			WantWith: []Customer{
				{ID: 1, Name: "Aki"},
				{ID: 2, Name: "Ren"},
			},
			WantNot: []Customer{
				{ID: 3, Name: "Mika"},
			},
		},
		{
			Name: "multiple orders still produce one customer row",
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
			},
			Orders: []Order{
				{ID: 101, CustomerID: 1},
				{ID: 102, CustomerID: 1},
			},
			WantWith: []Customer{
				{ID: 1, Name: "Aki"},
			},
			WantNot: []Customer{},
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
			WantWith: []Customer{
				{ID: 1, Name: "Aki"},
			},
			WantNot: []Customer{},
		},
		{
			Name: "no orders at all",
			Customers: []Customer{
				{ID: 2, Name: "Ren"},
				{ID: 1, Name: "Aki"},
			},
			Orders:   []Order{},
			WantWith: []Customer{},
			WantNot: []Customer{
				{ID: 1, Name: "Aki"},
				{ID: 2, Name: "Ren"},
			},
		},
		{
			Name:      "empty customers",
			Customers: []Customer{},
			Orders:    []Order{{ID: 101, CustomerID: 1}},
			WantWith:  []Customer{},
			WantNot:   []Customer{},
		},
	}
}
