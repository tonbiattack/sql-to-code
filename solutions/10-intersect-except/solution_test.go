package solution10

import (
	"reflect"
	"testing"

	exercise10 "github.com/tonbiattack/sql-to-code/exercises/10-intersect-except"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

func TestIntersectNames(t *testing.T) {
	for _, tc := range exercise10.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			customers := testutil.Clone(tc.Customers)
			suppliers := testutil.Clone(tc.Suppliers)
			got := IntersectNames(customers, suppliers)
			if !testutil.EqualUnordered(got, tc.WantIntersect) {
				t.Fatalf("IntersectNames() = %#v, want (unordered) %#v", got, tc.WantIntersect)
			}
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("IntersectNames() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(suppliers, tc.Suppliers) {
				t.Fatalf("IntersectNames() modified suppliers: %#v", suppliers)
			}
		})
	}
}

func TestExceptNames(t *testing.T) {
	for _, tc := range exercise10.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			customers := testutil.Clone(tc.Customers)
			suppliers := testutil.Clone(tc.Suppliers)
			got := ExceptNames(customers, suppliers)
			if !testutil.EqualUnordered(got, tc.WantExcept) {
				t.Fatalf("ExceptNames() = %#v, want (unordered) %#v", got, tc.WantExcept)
			}
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("ExceptNames() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(suppliers, tc.Suppliers) {
				t.Fatalf("ExceptNames() modified suppliers: %#v", suppliers)
			}
		})
	}
}
