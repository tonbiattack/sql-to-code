package solution07

import (
	"reflect"
	"testing"

	exercise07 "github.com/tonbiattack/sql-to-code/exercises/07-group-by"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

func TestAggregateByDepartment(t *testing.T) {
	for _, tc := range exercise07.TestCases() {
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
