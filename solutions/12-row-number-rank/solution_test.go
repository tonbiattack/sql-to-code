package solution12

import (
	"reflect"
	"testing"

	exercise12 "github.com/tonbiattack/sql-to-code/exercises/12-row-number-rank"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

func TestRankEmployees(t *testing.T) {
	for _, tc := range exercise12.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			input := testutil.Clone(tc.Input)
			got := RankEmployees(input)
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("RankEmployees() = %#v, want %#v", got, tc.Want)
			}
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("RankEmployees() modified its input: %#v", input)
			}
		})
	}
}
