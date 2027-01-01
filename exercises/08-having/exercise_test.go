package exercise08

import (
	"reflect"
	"testing"

	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

func TestDepartmentsWithAtLeast(t *testing.T) {
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			input := testutil.Clone(tc.Input)
			got := DepartmentsWithAtLeast(input, tc.MinCount)
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("DepartmentsWithAtLeast() = %#v, want %#v", got, tc.Want)
			}
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("DepartmentsWithAtLeast() modified its input: %#v", input)
			}
		})
	}
}
