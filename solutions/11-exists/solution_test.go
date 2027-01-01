package solution11

import (
	"reflect"
	"testing"

	exercise11 "github.com/tonbiattack/sql-to-code/exercises/11-exists"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

func TestCustomersWithOrders(t *testing.T) {
	for _, tc := range exercise11.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			customers := testutil.Clone(tc.Customers)
			orders := testutil.Clone(tc.Orders)
			got := CustomersWithOrders(customers, orders)
			if !testutil.EqualOrdered(got, tc.WantWith) {
				t.Fatalf("CustomersWithOrders() = %#v, want %#v", got, tc.WantWith)
			}
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("CustomersWithOrders() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(orders, tc.Orders) {
				t.Fatalf("CustomersWithOrders() modified orders: %#v", orders)
			}
		})
	}
}

func TestCustomersWithoutOrders(t *testing.T) {
	for _, tc := range exercise11.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			customers := testutil.Clone(tc.Customers)
			orders := testutil.Clone(tc.Orders)
			got := CustomersWithoutOrders(customers, orders)
			if !testutil.EqualOrdered(got, tc.WantNot) {
				t.Fatalf("CustomersWithoutOrders() = %#v, want %#v", got, tc.WantNot)
			}
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("CustomersWithoutOrders() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(orders, tc.Orders) {
				t.Fatalf("CustomersWithoutOrders() modified orders: %#v", orders)
			}
		})
	}
}
