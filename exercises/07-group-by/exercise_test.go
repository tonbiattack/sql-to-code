package exercise07

import (
	"reflect"
	"testing"

	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

func TestAggregateByDepartment(t *testing.T) {
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			input := testutil.Clone(tc.Input)
			got := AggregateByDepartment(input)
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("AggregateByDepartment() = %#v, want %#v", got, tc.Want)
			}
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("AggregateByDepartment() modified its input: %#v", input)
			}
		})
	}
}
