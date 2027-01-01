package solution04

import (
	"reflect"
	"testing"

	exercise04 "github.com/tonbiattack/sql-to-code/exercises/04-order-by-limit-offset"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

func TestTopEmployees(t *testing.T) {
	for _, tc := range exercise04.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			input := testutil.Clone(tc.Input)
			got := TopEmployees(input, tc.Limit, tc.Offset)
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("TopEmployees() = %#v, want %#v", got, tc.Want)
			}
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("TopEmployees() modified its input: %#v", input)
			}
		})
	}
}
