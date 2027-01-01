// Package testutil は演習と解答のテストで共有する比較ヘルパーを提供する。
//
// SQL の結果比較では「順序が意味を持つか」と「重複を残すか」が演習ごとに
// 異なる。その違いをテスト側で明示的に使い分けられるように、
// 順序あり・順序なし（多重集合）・深い比較の3種類を用意している。
package testutil

import (
	"fmt"
	"reflect"
	"slices"
	"sort"
)

// EqualOrdered は a と b が同じ値を同じ順序で持つかを返す。
//
// ORDER BY がある SQL（例: ORDER BY id）の結果比較に使う。
// 同じ値でも順序が違えば false になる。
func EqualOrdered[T comparable](a, b []T) bool {
	return slices.Equal(a, b)
}

// EqualOrderedDeep は a と b が同じ値を同じ順序で持つかを、参照先の値まで
// 含めて比較する。
//
// ポインタを含む型（例: LEFT JOIN の NULL を表す *int）を比較するために
// reflect.DeepEqual を使う。空スライスと nil スライスはどちらも
// 「行がない」結果として同じ扱いにする。
func EqualOrderedDeep[T any](a, b []T) bool {
	// 長さ0同士は nil かどうかにかかわらず等しいとみなす。
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	return reflect.DeepEqual(a, b)
}

// EqualUnordered は a と b が同じ値の多重集合を持つかを返す。
//
// ORDER BY がない SQL の結果比較に使う。順序は無視するが、重複の個数は
// 保持する（[1,1,2] と [1,2,2] は false）。各要素を %#v 形式の文字列に
// 変換してソートすることで、比較可能な型に限定せずに多重集合を比較する。
func EqualUnordered[T any](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	// 要素を文字列表現に変換する。%#v は型と値を含むので、
	// 構造体の比較でも見た目が同じ別の値を見分けやすい。
	ka := make([]string, len(a))
	for i, v := range a {
		ka[i] = fmt.Sprintf("%#v", v)
	}
	kb := make([]string, len(b))
	for i, v := range b {
		kb[i] = fmt.Sprintf("%#v", v)
	}
	// 両方をソートすれば、順序を無視して多重集合として比較できる。
	sort.Strings(ka)
	sort.Strings(kb)
	return slices.Equal(ka, kb)
}

// Clone はスライス s の浅いコピーを返す。nil 入力は nil のまま返す。
//
// テストで「関数が入力を変更しないこと」を確認するために、呼び出し前に
// 入力を複製しておく用途で使う。
func Clone[T any](s []T) []T {
	return slices.Clone(s)
}
