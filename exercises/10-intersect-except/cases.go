package exercise10

// TestCase is a shared test case used by both the exercise and the solution.
type TestCase struct {
	Name          string
	Customers     []string
	Suppliers     []string
	WantIntersect []string
	WantExcept    []string
}

// TestCases returns the shared test cases.
func TestCases() []TestCase {
	return []TestCase{
		{
			Name:          "overlapping names",
			Customers:     []string{"Aki", "Ren"},
			Suppliers:     []string{"Ren", "Mika"},
			WantIntersect: []string{"Ren"},
			WantExcept:    []string{"Aki"},
		},
		{
			Name:          "duplicates within each input",
			Customers:     []string{"Aki", "Aki", "Ren"},
			Suppliers:     []string{"Ren", "Ren"},
			WantIntersect: []string{"Ren"},
			WantExcept:    []string{"Aki"},
		},
		{
			Name:          "empty customers",
			Customers:     []string{},
			Suppliers:     []string{"Aki"},
			WantIntersect: []string{},
			WantExcept:    []string{},
		},
		{
			Name:          "empty suppliers",
			Customers:     []string{"Aki"},
			Suppliers:     []string{},
			WantIntersect: []string{},
			WantExcept:    []string{"Aki"},
		},
		{
			Name:          "no overlap",
			Customers:     []string{"Aki"},
			Suppliers:     []string{"Mika"},
			WantIntersect: []string{},
			WantExcept:    []string{"Aki"},
		},
		{
			Name:          "all names overlap",
			Customers:     []string{"Aki"},
			Suppliers:     []string{"Aki"},
			WantIntersect: []string{"Aki"},
			WantExcept:    []string{},
		},
	}
}
