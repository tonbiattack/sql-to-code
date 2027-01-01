package solution03

import (
	"reflect"
	"testing"

	exercise03 "github.com/tonbiattack/sql-to-code/exercises/03-distinct"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

func TestDistinctDepartmentCities(t *testing.T) {
	for _, tc := range exercise03.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			input := testutil.Clone(tc.Input)
			got := DistinctDepartmentCities(input)
			if !testutil.EqualUnordered(got, tc.Want) {
				t.Fatalf("DistinctDepartmentCities() = %#v, want (unordered) %#v", got, tc.Want)
			}
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("DistinctDepartmentCities() modified its input: %#v", input)
			}
		})
	}
}
