// Command validate checks that every exercise and solution has the required files.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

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

var exerciseFiles = []string{"README.md", "exercise.go", "exercise_test.go", "cases.go"}

var solutionFiles = []string{"solution.go", "solution_test.go", "README.md"}

var rootFiles = []string{
	"README.md",
	"LICENSE",
	"go.mod",
	"docs/SPEC.md",
	"docs/CONTRIBUTING_EXERCISES.md",
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	var problems []string
	for _, f := range rootFiles {
		if _, err := os.Stat(f); err != nil {
			problems = append(problems, fmt.Sprintf("missing root file: %s", f))
		}
	}

	exerciseDirs, err := listDirs("exercises")
	if err != nil {
		return err
	}
	solutionDirs, err := listDirs("solutions")
	if err != nil {
		return err
	}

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
		if data, err := os.ReadFile(filepath.Join("solutions", id, "solution.go")); err == nil {
			if strings.Contains(string(data), "not implemented") {
				problems = append(problems, fmt.Sprintf("solution still contains a not-implemented stub: solutions/%s/solution.go", id))
			}
		}
	}

	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("validation failed:\n- %s", strings.Join(problems, "\n- "))
	}
	fmt.Printf("validated %d exercises and solutions\n", len(requiredExercises))
	return nil
}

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
