// このファイルは Join のテストを行う。
// ORDER BY があるため結果の並び順まで含めて検証し、両方の入力を変更しないことも確認する。

package exercise05

import (
	"reflect"
	"testing"

	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestJoin は全テストケースについて、Join を検証する。
// 確認すること:
//   - 結果の行集合に加えて並び順（order_id 昇順、次に customer_name 昇順）が期待どおりであること
//   - 一致しない注文・注文のない顧客が除外されること、顧客の重複が結果にも保持されること（ケース側で確認）
//   - 関数がどちらの入力も変更していないこと
func TestJoin(t *testing.T) {
	// 各テストケースをサブテストとして順に実行する。
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 元のケースデータを汚さないよう、両入力を複製してから関数に渡す。
			// これにより、後段の「入力が変更されていないか」の比較が意味を持つ。
			orders := testutil.Clone(tc.Orders)
			customers := testutil.Clone(tc.Customers)

			// 実装したい関数を呼ぶ（orders が駆動側、customers が索引側）。
			got := Join(orders, customers)

			// 順序ありで比較する。SQL に ORDER BY o.id, c.name があるため、並び順も仕様の一部であり、
			// 行が正しくても順序が違えば失敗させる。
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("Join() = %#v, want %#v", got, tc.Want)
			}

			// 両入力が変更されていないことを確認する。SQL の JOIN は両テーブルを書き換えないため、
			// Go の関数もどちらのスライスも書き換えてはいけない。
			if !reflect.DeepEqual(orders, tc.Orders) {
				t.Fatalf("Join() modified orders: %#v", orders)
			}
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("Join() modified customers: %#v", customers)
			}
		})
	}
}
