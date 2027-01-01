package solution05

import (
	"reflect"
	"testing"

	exercise05 "github.com/tonbiattack/sql-to-code/exercises/05-inner-join"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

func TestJoin(t *testing.T) {
	for _, tc := range exercise05.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			orders := testutil.Clone(tc.Orders)
			customers := testutil.Clone(tc.Customers)
			got := Join(orders, customers)
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("Join() = %#v, want %#v", got, tc.Want)
			}
			if !reflect.DeepEqual(orders, tc.Orders) {
				t.Fatalf("Join() modified orders: %#v", orders)
			}
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("Join() modified customers: %#v", customers)
			}
		})
	}
}
