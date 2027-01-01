package exercise02

import (
	"reflect"
	"testing"

	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

func TestFilterEmployees(t *testing.T) {
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			input := testutil.Clone(tc.Input)
			got := FilterEmployees(input, tc.MinSalary)
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("FilterEmployees() = %#v, want %#v", got, tc.Want)
			}
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("FilterEmployees() modified its input: %#v", input)
			}
		})
	}
}
