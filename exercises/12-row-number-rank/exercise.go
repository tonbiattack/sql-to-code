// このファイルは ROW_NUMBER と RANK というウィンドウ関数を再現する演習用の型と未実装関数を定義する。
// PARTITION BY で部署ごとに区切り、ORDER BY で並べたうえで順位を付ける SQL を Go で再現する。
package exercise12

// Employee is a row of the employees table.
// Employee は SQL の employees テーブルの1行に対応する。
// ID は主キー（id 列）で、給与同額のとき ROW_NUMBER のタイブレーカー（id 昇順）に使う。
// Department は部署名（department 列）で、PARTITION BY の区切り（グループ）になる。
// Name は社員名（name 列）、Salary は給与（salary 列）で、順位付けの ORDER BY の対象になる。
type Employee struct {
	ID         int
	Department string
	Name       string
	Salary     int
}

// Ranking is one row of the window-function result.
// Ranking はウィンドウ関数の結果の1行（1社員分）に対応する。
// Department・Name・Salary は入力行の列そのものである。
// RowNumber は ROW_NUMBER() の値で、部署内で salary 降順・id 昇順に振られた一意な連番（1, 2, 3, ...）を表す。
// Rank は RANK() の値で、部署内で salary 降順に付けた順位を表す。同額は同じ順位になり、次の順位は飛ぶ（1, 1, 3）。
type Ranking struct {
	Department string
	Name       string
	Salary     int
	RowNumber  int
	Rank       int
}

// RankEmployees returns ROW_NUMBER and RANK per department.
//
// SQL:
//
//	SELECT department,
//	       name,
//	       salary,
//	       ROW_NUMBER() OVER (PARTITION BY department ORDER BY salary DESC, id ASC) AS row_number,
//	       RANK()       OVER (PARTITION BY department ORDER BY salary DESC) AS rank
//	FROM employees
//	ORDER BY department, row_number;
//
// Ties in salary share the same RANK and leave gaps (1, 1, 3).
// ROW_NUMBER is unique and breaks ties by ascending ID.
//
// RankEmployees は部署ごとに ROW_NUMBER と RANK を求める。
// SQL の意味: PARTITION BY department で部署ごとに独立した区切り（パーティション）を作り、
// 各区切りの中で salary 降順に順位を付ける。行自体はまとめず、1行ずつ順位列を付けて返すのが
// GROUP BY との大きな違いである（集計関数は行を潰すが、ウィンドウ関数は行を残す）。
// 学習ポイントは2つの関数の同順位の扱いである。ROW_NUMBER は給与同額でも id 昇順で
// 一意な連番を振るため重複しない。一方 RANK は給与同額なら同じ順位にし、
// 次の順位を飛ばす（1, 1, 3 の並び）。つまり RANK は「その行より上の行の数 + 1」で決まる。
// 実装方針の例: まず入力をコピーして department 昇順・salary 降順・id 昇順にソートし、
// 部署が変わるたびに連番と順位をリセットして、給与が変わるたびに RANK を行番号に追随させる。
// 結果は department 昇順、次に ROW_NUMBER 昇順で返す。入力スライス自体は変更しない。
func RankEmployees(employees []Employee) []Ranking {
	// 学習者への課題: ここに未実装の本体を書く。
	// 考え方の流れは「コピーをソート -> 部署ごとに区切る -> 連番と同順位を振る」である。
	panic("not implemented")
}
