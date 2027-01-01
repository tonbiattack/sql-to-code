// このファイルは FilterEmployees のテストを行う。
// ORDER BY id があるため結果の並び順まで含めて検証し、入力を変更しないことも確認する。

package exercise02

import (
	"reflect"
	"testing"

	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestFilterEmployees は全テストケースについて、FilterEmployees を検証する。
// 確認すること:
//   - 結果の行集合に加えて並び順（ID 昇順）が期待どおりであること
//   - 境界値（salary == minSalary の行）が残ること（ケース側で確認）
//   - 関数が入力スライスを変更していないこと
func TestFilterEmployees(t *testing.T) {
	// 各テストケースをサブテストとして順に実行する。
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 元のケースデータを汚さないよう、入力を複製してから関数に渡す。
			// これにより、後段の「入力が変更されていないか」の比較が意味を持つ。
			input := testutil.Clone(tc.Input)

			// 実装したい関数を、閾値（$1）を添えて呼ぶ。
			got := FilterEmployees(input, tc.MinSalary)

			// 順序ありで比較する。SQL に ORDER BY id があるため、並び順も仕様の一部であり、
			// 行が正しくても順序が違えば失敗させる。
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("FilterEmployees() = %#v, want %#v", got, tc.Want)
			}

			// 入力が変更されていないことを確認する。SQL の WHERE / ORDER BY はテーブルを書き換えないため、
			// Go の関数も入力スライス（特にソートで）書き換えてはいけない。
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("FilterEmployees() modified its input: %#v", input)
			}
		})
	}
}
