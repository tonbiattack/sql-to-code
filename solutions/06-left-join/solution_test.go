package solution06

import (
	"reflect"
	"testing"

	exercise06 "github.com/tonbiattack/sql-to-code/exercises/06-left-join"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

func TestLeftJoin(t *testing.T) {
	for _, tc := range exercise06.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			customers := testutil.Clone(tc.Customers)
			orders := testutil.Clone(tc.Orders)
			got := LeftJoin(customers, orders)
			if !testutil.EqualOrderedDeep(got, tc.Want) {
				t.Fatalf("LeftJoin() = %#v, want %#v", got, tc.Want)
			}
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("LeftJoin() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(orders, tc.Orders) {
				t.Fatalf("LeftJoin() modified orders: %#v", orders)
			}
		})
	}
}
