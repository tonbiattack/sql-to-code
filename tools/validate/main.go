// Command validate は演習と解答に必要なファイルが揃っているかを検証する。
//
// CI で実行し、課題集の構成が崩れていないこと（演習ディレクトリの不足や
// 余分なディレクトリ、必須ファイルの欠落、未実装のままの解答）を
// テストを実行せずに確認するためのツール。
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// requiredExercises は MVP で用意する演習のディレクトリ名（番号付き）の一覧。
// exercises/ と solutions/ の両方にこの名前のディレクトリが必要になる。
var requiredExercises = []string{
	"01-select",
	"02-where",
	"03-distinct",
	"04-order-by-limit-offset",
	"05-inner-join",
	"06-left-join",
	"07-group-by",
	"08-having",
	"09-union",
	"10-intersect-except",
	"11-exists",
	"12-row-number-rank",
}

// exerciseFiles は各演習ディレクトリに必要なファイル。
// exercise.go は未実装の関数骨格、cases.go は共有テストケース、
// exercise_test.go はケースを実行するテスト。
var exerciseFiles = []string{"README.md", "exercise.go", "exercise_test.go", "cases.go"}

// solutionFiles は各解答ディレクトリに必要なファイル。
var solutionFiles = []string{"solution.go", "solution_test.go", "README.md"}

// rootFiles はリポジトリ直下（または docs/ 配下）に必要なファイル。
var rootFiles = []string{
	"README.md",
	"LICENSE",
	"go.mod",
	"docs/SPEC.md",
	"docs/CONTRIBUTING_EXERCISES.md",
}

func main() {
	// 検証に失敗したら理由を標準エラーへ出し、終了コード1で終わる。
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run はすべての検証を行い、問題があればまとめてエラーとして返す。
func run() error {
	// problems に問題の説明を溜め、最後に一覧で報告する。
	var problems []string

	// 1. ルートに必要なファイルが存在するか。
	for _, f := range rootFiles {
		if _, err := os.Stat(f); err != nil {
			problems = append(problems, fmt.Sprintf("missing root file: %s", f))
		}
	}

	// 2. exercises/ と solutions/ のディレクトリ一覧を取得する。
	exerciseDirs, err := listDirs("exercises")
	if err != nil {
		return err
	}
	solutionDirs, err := listDirs("solutions")
	if err != nil {
		return err
	}

	// 3. 必須の演習が両方のディレクトリに存在するか確認し、
	//    同時に既知のディレクトリ名を known に記録する。
	known := make(map[string]bool, len(requiredExercises))
	for _, id := range requiredExercises {
		known[id] = true
		if !slices.Contains(exerciseDirs, id) {
			problems = append(problems, fmt.Sprintf("missing exercise directory: exercises/%s", id))
		}
		if !slices.Contains(solutionDirs, id) {
			problems = append(problems, fmt.Sprintf("missing solution directory: solutions/%s", id))
		}
	}

	// 4. 既知の一覧にないディレクトリがあれば、構成の誤りとして報告する。
	for _, id := range exerciseDirs {
		if !known[id] {
			problems = append(problems, fmt.Sprintf("unexpected exercise directory: exercises/%s", id))
		}
	}
	for _, id := range solutionDirs {
		if !known[id] {
			problems = append(problems, fmt.Sprintf("unexpected solution directory: solutions/%s", id))
		}
	}

	// 5. 各演習・解答ディレクトリの中身を確認する。
	for _, id := range requiredExercises {
		for _, f := range exerciseFiles {
			p := filepath.Join("exercises", id, f)
			if _, err := os.Stat(p); err != nil {
				problems = append(problems, fmt.Sprintf("missing file: %s", filepath.ToSlash(p)))
			}
		}
		for _, f := range solutionFiles {
			p := filepath.Join("solutions", id, f)
			if _, err := os.Stat(p); err != nil {
				problems = append(problems, fmt.Sprintf("missing file: %s", filepath.ToSlash(p)))
			}
		}

		// 6. 解答が未実装のスタブのまま残っていないか確認する。
		//    演習側の exercise.go は未実装で正しいので、ここでは検査しない。
		if data, err := os.ReadFile(filepath.Join("solutions", id, "solution.go")); err == nil {
			if strings.Contains(string(data), "not implemented") {
				problems = append(problems, fmt.Sprintf("solution still contains a not-implemented stub: solutions/%s/solution.go", id))
			}
		}
	}

	// 7. 問題があれば並べ替えてから一覧で返す。
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("validation failed:\n- %s", strings.Join(problems, "\n- "))
	}
	fmt.Printf("validated %d exercises and solutions\n", len(requiredExercises))
	return nil
}

// listDirs は dir 直下のサブディレクトリ名を返す。ファイルは無視する。
func listDirs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	return dirs, nil
}
