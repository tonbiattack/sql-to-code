// このファイルは TopEmployees のテストを行う。
// ORDER BY があるため結果の並び順まで含めて検証し、入力を変更しないことも確認する。

package exercise04

import (
	"reflect"
	"testing"

	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestTopEmployees は全テストケースについて、TopEmployees を検証する。
// 確認すること:
//   - 結果の行集合に加えて並び順（salary DESC, id ASC）と LIMIT / OFFSET の適用後であること
//   - 負値の limit / offset が0として扱われること、空入力でも空が返ること（ケース側で確認）
//   - 関数が入力スライスを変更していないこと
func TestTopEmployees(t *testing.T) {
	// 各テストケースをサブテストとして順に実行する。
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 元のケースデータを汚さないよう、入力を複製してから関数に渡す。
			// これにより、後段の「入力が変更されていないか」の比較が意味を持つ。
			// 共有される base スライスも、ケース間で相互に汚染されない。
			input := testutil.Clone(tc.Input)

			// 実装したい関数を、limit / offset（$1 / $2）を添えて呼ぶ。
			got := TopEmployees(input, tc.Limit, tc.Offset)

			// 順序ありで比較する。SQL に ORDER BY があるため、並び順も仕様の一部であり、
			// 行が正しくても順序やページ境界が違えば失敗させる。
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("TopEmployees() = %#v, want %#v", got, tc.Want)
			}

			// 入力が変更されていないことを確認する。SQL の ORDER BY / LIMIT はテーブルを書き換えないため、
			// Go の関数も入力スライス（特にソートで）書き換えてはいけない。共有 base の保護にもつながる。
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("TopEmployees() modified its input: %#v", input)
			}
		})
	}
}
