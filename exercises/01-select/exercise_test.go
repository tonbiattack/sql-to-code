package exercise01

import (
	"reflect"
	"testing"

	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

func TestSelectEmployees(t *testing.T) {
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			input := testutil.Clone(tc.Input)
			got := SelectEmployees(input)
			if !testutil.EqualUnordered(got, tc.Want) {
				t.Fatalf("SelectEmployees() = %#v, want (unordered) %#v", got, tc.Want)
			}
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("SelectEmployees() modified its input: %#v", input)
			}
		})
	}
}
