package exercise09

import (
	"reflect"
	"testing"

	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

func TestUnionNames(t *testing.T) {
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			customers := testutil.Clone(tc.Customers)
			suppliers := testutil.Clone(tc.Suppliers)
			got := UnionNames(customers, suppliers)
			if !testutil.EqualUnordered(got, tc.WantUnion) {
				t.Fatalf("UnionNames() = %#v, want (unordered) %#v", got, tc.WantUnion)
			}
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("UnionNames() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(suppliers, tc.Suppliers) {
				t.Fatalf("UnionNames() modified suppliers: %#v", suppliers)
			}
		})
	}
}

func TestUnionAllNames(t *testing.T) {
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			customers := testutil.Clone(tc.Customers)
			suppliers := testutil.Clone(tc.Suppliers)
			got := UnionAllNames(customers, suppliers)
			if !testutil.EqualUnordered(got, tc.WantAll) {
				t.Fatalf("UnionAllNames() = %#v, want (unordered) %#v", got, tc.WantAll)
			}
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("UnionAllNames() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(suppliers, tc.Suppliers) {
				t.Fatalf("UnionAllNames() modified suppliers: %#v", suppliers)
			}
		})
	}
}
