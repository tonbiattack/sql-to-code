package exercise09

// TestCase is a shared test case used by both the exercise and the solution.
type TestCase struct {
	Name      string
	Customers []string
	Suppliers []string
	WantUnion []string
	WantAll   []string
}

// TestCases returns the shared test cases.
func TestCases() []TestCase {
	return []TestCase{
		{
			Name:      "overlapping names",
			Customers: []string{"Aki", "Ren"},
			Suppliers: []string{"Ren", "Mika"},
			WantUnion: []string{"Aki", "Ren", "Mika"},
			WantAll:   []string{"Aki", "Ren", "Ren", "Mika"},
		},
		{
			Name:      "duplicates within each input",
			Customers: []string{"Aki", "Aki", "Ren"},
			Suppliers: []string{"Ren"},
			WantUnion: []string{"Aki", "Ren"},
			WantAll:   []string{"Aki", "Aki", "Ren", "Ren"},
		},
		{
			Name:      "empty inputs",
			Customers: []string{},
			Suppliers: []string{},
			WantUnion: []string{},
			WantAll:   []string{},
		},
		{
			Name:      "one side empty",
			Customers: []string{},
			Suppliers: []string{"Aki"},
			WantUnion: []string{"Aki"},
			WantAll:   []string{"Aki"},
		},
		{
			Name:      "disjoint inputs",
			Customers: []string{"Aki"},
			Suppliers: []string{"Mika"},
			WantUnion: []string{"Aki", "Mika"},
			WantAll:   []string{"Aki", "Mika"},
		},
	}
}
