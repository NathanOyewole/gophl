package main

import (
	"bytes"
	"go/parser"
	"go/printer"
	"go/token"
	"regexp"
	"strings"
)

// ValidationSpec describes how a specific exercise is checked. gophl never
// treats merely opening an exercise, or manually toggling a checkbox, as a
// pass: every validation compiles the learner's source and then applies one or
// more explicit checks.
type ValidationSpec struct {
	Kind       string   // "output", "compile", "signature", or "test"
	Expected   string   // expected stdout for Kind == "output"
	Contains   bool     // expected lines may appear within additional output
	Required   []string // regular expressions matched against the source
	TestSource string   // extra Go test file for Kind == "test"
	Note       string
}

// ValidationCheck is one named pass/fail step shown in the reader.
type ValidationCheck struct {
	Name   string
	Passed bool
	Detail string
}

// DiffLine is one line of an expected-vs-actual comparison.
type DiffLine struct {
	Kind int // -1 removed (expected), 0 unchanged, 1 added (actual)
	Text string
}

// ValidationResult is the outcome of validating the learner's playground copy.
type ValidationResult struct {
	LessonDir string
	Strategy  string
	Passed    bool
	Checks    []ValidationCheck
	Expected  string
	Actual    string
	Diff      []DiffLine
	Output    string
	Note      string
}

// validateExercise compiles the learner's source and applies the lesson's
// explicit validation strategy. It runs only against a temporary copy; the
// embedded curriculum is never modified.
func validateExercise(lesson Lesson, source string) ValidationResult {
	spec := validationSpec(lesson)
	result := ValidationResult{
		LessonDir: lesson.Dir,
		Strategy:  describeStrategy(spec),
		Note:      spec.Note,
	}

	if sameSource(source, lesson.Source) {
		result.Checks = append(result.Checks, ValidationCheck{
			Name:   "Exercise changed",
			Passed: false,
			Detail: "Edit the example first — validating an unchanged copy cannot demonstrate the exercise.",
		})
		return result
	}
	result.Checks = append(result.Checks, ValidationCheck{Name: "Exercise changed", Passed: true})

	compile := runLessonCompile(lesson, source)
	if !compileSucceeded(compile) {
		result.Checks = append(result.Checks, ValidationCheck{
			Name:   "Source compiles",
			Passed: false,
			Detail: "The Go compiler rejected the playground copy.",
		})
		result.Output = validationOutput(compile)
		return result
	}
	result.Checks = append(result.Checks, ValidationCheck{Name: "Source compiles", Passed: true})

	switch spec.Kind {
	case "output":
		run := runLessonSource(lesson, source)
		if run.ErrorText != "" || run.TimedOut || run.ExitCode != 0 {
			result.Checks = append(result.Checks, ValidationCheck{
				Name:   "Program runs",
				Passed: false,
				Detail: "The program did not exit successfully.",
			})
			result.Output = validationOutput(run)
			break
		}
		result.Checks = append(result.Checks, ValidationCheck{Name: "Program runs", Passed: true})
		result.Expected = normalizeText(spec.Expected)
		result.Actual = normalizeText(run.Stdout)
		result.Diff = buildDiff(result.Expected, result.Actual)
		if sameText(result.Expected, result.Actual) ||
			(spec.Contains && containsLines(result.Actual, result.Expected)) {
			result.Checks = append(result.Checks, ValidationCheck{Name: "Output matches", Passed: true})
		} else {
			result.Checks = append(result.Checks, ValidationCheck{
				Name:   "Output matches",
				Passed: false,
				Detail: "Actual output differs from the expected output.",
			})
		}

	case "test":
		run := runLessonTest(lesson, source, spec.TestSource)
		if run.ErrorText == "" && !run.TimedOut && run.ExitCode == 0 {
			result.Checks = append(result.Checks, ValidationCheck{Name: "Custom tests pass", Passed: true})
		} else {
			result.Checks = append(result.Checks, ValidationCheck{
				Name:   "Custom tests pass",
				Passed: false,
				Detail: "The exercise test failed.",
			})
			result.Output = validationOutput(run)
		}

	case "signature":
		// Compilation already checks that required declarations are valid Go.
		// The regex list checks the shape the exercise asked for.
	default:
		// "compile" is the fallback; nothing more to apply.
	}

	for _, pattern := range spec.Required {
		check := ValidationCheck{Name: "Signature: " + pattern}
		re, err := regexp.Compile(pattern)
		if err != nil {
			check.Detail = "Internal validation pattern error: " + err.Error()
			result.Checks = append(result.Checks, check)
			continue
		}
		if re.MatchString(canonicalSource(source)) {
			check.Passed = true
			check.Detail = "Found in the playground copy."
		} else {
			check.Detail = "Required declaration or expression was not found."
		}
		result.Checks = append(result.Checks, check)
	}

	result.Passed = true
	for _, check := range result.Checks {
		if !check.Passed {
			result.Passed = false
			break
		}
	}
	return result
}

func compileSucceeded(run RunResult) bool {
	return run.ErrorText == "" && !run.TimedOut && run.ExitCode == 0
}

// canonicalSource parses the source and prints it without comments. Signature
// checks therefore cannot be satisfied by a comment, and regexes match
// canonical formatting rather than incidental whitespace.
func canonicalSource(source string) string {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "exercise.go", source, 0)
	if err != nil {
		return source
	}
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, file); err != nil {
		return source
	}
	return buf.String()
}

func validationOutput(run RunResult) string {
	if run.ErrorText != "" {
		return run.ErrorText
	}
	parts := []string{}
	if strings.TrimSpace(run.Stdout) != "" {
		parts = append(parts, strings.TrimRight(run.Stdout, "\n"))
	}
	if strings.TrimSpace(run.Stderr) != "" {
		parts = append(parts, strings.TrimRight(run.Stderr, "\n"))
	}
	return strings.Join(parts, "\n")
}

func describeStrategy(spec ValidationSpec) string {
	switch spec.Kind {
	case "output":
		return "Expected output"
	case "test":
		return "Custom tests"
	case "signature":
		return "Signatures and compilation"
	default:
		return "Compilation"
	}
}

func normalizeText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	s = strings.Join(lines, "\n")
	return strings.TrimRight(s, "\n")
}

func sameText(a, b string) bool {
	return normalizeText(a) == normalizeText(b)
}

// containsLines reports whether every expected line appears in actual, in
// order. It is used when an exercise may leave the original example's output
// in place or print additional context.
func containsLines(actual, expected string) bool {
	want := splitDiffLines(expected)
	if len(want) == 0 {
		return true
	}
	have := splitDiffLines(actual)
	pos := 0
	for _, line := range have {
		if pos < len(want) && line == want[pos] {
			pos++
		}
	}
	return pos == len(want)
}

// buildDiff compares expected and actual output line by line using a longest
// common subsequence, so inserted or removed lines are easy to spot.
func buildDiff(expected, actual string) []DiffLine {
	a := splitDiffLines(expected)
	b := splitDiffLines(actual)
	n, m := len(a), len(b)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var out []DiffLine
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case a[i] == b[j]:
			out = append(out, DiffLine{Kind: 0, Text: a[i]})
			i++
			j++
		case dp[i+1][j] >= dp[i][j+1]:
			out = append(out, DiffLine{Kind: -1, Text: a[i]})
			i++
		default:
			out = append(out, DiffLine{Kind: 1, Text: b[j]})
			j++
		}
	}
	for ; i < n; i++ {
		out = append(out, DiffLine{Kind: -1, Text: a[i]})
	}
	for ; j < m; j++ {
		out = append(out, DiffLine{Kind: 1, Text: b[j]})
	}
	return out
}

func splitDiffLines(s string) []string {
	s = normalizeText(s)
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func validationSpec(lesson Lesson) ValidationSpec {
	if lesson.Exercise.Validation != nil {
		spec := *lesson.Exercise.Validation
		if spec.Note == "" {
			spec.Note = defaultValidationNote(spec)
		}
		return spec
	}
	if spec, ok := validationSpecs[lesson.Dir]; ok {
		if spec.Note == "" {
			spec.Note = defaultValidationNote(spec)
		}
		return spec
	}
	return ValidationSpec{
		Kind: "compile",
		Note: "This exercise is validated by compiling your changed playground copy. The curriculum does not define an exact expected output for the task.",
	}
}

func defaultValidationNote(spec ValidationSpec) string {
	switch spec.Kind {
	case "output":
		return "gophl runs your playground copy and compares its standard output with the expected result."
	case "test":
		return "gophl runs a focused Go test against your playground copy."
	case "signature":
		return "gophl compiles your copy and checks the declarations the exercise asked for."
	default:
		return "gophl compiles your changed playground copy."
	}
}

// validationSpecs is intentionally explicit and curated. Lessons without an
// entry fall back to a compilation check with a clear explanation in the UI.
var validationSpecs = map[string]ValidationSpec{
	"hello-world": {
		Kind:     "output",
		Expected: "Hello, Bola!",
	},
	"values": {
		Kind:     "signature",
		Required: []string{`9\s*/\s*2`, `9\.0\s*/\s*2\.0`, `fmt\.Println`},
	},
	"variables": {
		Kind:     "signature",
		Required: []string{`language\s*:=\s*"Go"`, `fmt\.Println\s*\(\s*language\s*\)`},
	},
	"constants": {
		Kind:     "signature",
		Required: []string{`const\s+hoursPerDay\s*(?:int\s*)?=\s*24`, `fmt\.Println\s*\(\s*hoursPerDay\s*\)`},
	},
	"for": {
		Kind:     "output",
		Expected: "0\n2\n4\n6\n8\n10",
		Contains: true,
	},
	"functions": {
		Kind:     "test",
		Required: []string{`func\s+multiply\s*\(`},
		TestSource: `package main

import "testing"

func TestGophlExercise(t *testing.T) {
	if got := multiply(6, 7); got != 42 {
		t.Fatalf("multiply(6, 7) = %d, want 42", got)
	}
}
`,
	},
	"closures": {
		Kind:     "output",
		Expected: "10\n20\n30",
		Contains: true,
	},
	"structs": {
		Kind:     "signature",
		Required: []string{`type\s+Book\s+struct`, `Title\s+string`, `Pages\s+int`},
	},
	"methods": {
		Kind:     "signature",
		Required: []string{`type\s+Rectangle\s+struct`, `func\s*\([^)]*Rectangle\)\s*Area\s*\(`},
	},
	"interfaces": {
		Kind:     "signature",
		Required: []string{`type\s+Speaker\s+interface`, `Speak\s*\(\s*\)\s*string`},
	},
	"enums": {
		Kind:     "signature",
		Required: []string{`type\s+Status\s+`, `Pending`, `Active`, `Done`},
	},
	"custom-errors": {
		Kind:     "signature",
		Required: []string{`type\s+ValidationError\s+struct`, `Field`, `func\s*\([^)]*ValidationError\)\s*Error\s*\(`},
	},
	"generics": {
		Kind:     "signature",
		Required: []string{`func\s+\w+\[[^\]]+\]`},
	},
	"channels": {
		Kind:     "output",
		Expected: "done",
		Contains: true,
	},
	"timers": {
		Kind:     "output",
		Expected: "timer fired",
		Contains: true,
	},
	"timeouts": {
		Kind:     "output",
		Expected: "timeout",
		Contains: true,
	},
	"range-over-channels": {
		Kind:     "output",
		Expected: "one\ntwo",
		Contains: true,
	},
	"atomic-counters": {
		Kind:     "output",
		Expected: "200",
		Contains: true,
	},
	"mutexes": {
		Kind:     "output",
		Expected: "100",
		Contains: true,
	},
	"string-functions": {
		Kind:     "output",
		Expected: "GO-IS-FUN",
		Contains: true,
	},
	"regular-expressions": {
		Kind:     "output",
		Expected: "42",
		Contains: true,
	},
	"number-parsing": {
		Kind:     "output",
		Expected: "6.28",
		Contains: true,
	},
	"writing-files": {
		Kind:     "signature",
		Required: []string{`os\.WriteFile`, `"gophl"`, `os\.ReadFile`},
	},
	"file-paths": {
		Kind:     "signature",
		Required: []string{`filepath\.Join\s*\(`, `filepath\.Base\s*\(`, `filepath\.Ext\s*\(`},
	},
	"environment-variables": {
		Kind:     "signature",
		Required: []string{`os\.Getenv\s*\(\s*"GOPHL_DEMO"`, `"none"`},
	},
	"exit": {
		Kind:     "output",
		Expected: "",
		Note:     "gophl checks that the changed program exits successfully and produces no output.",
	},
	"testing-and-benchmarking": {
		Kind:     "signature",
		Required: []string{`func\s+Test\w*IntMin\w*\s*\(`, `\{\s*3\s*,\s*5`},
	},
	"command-line-flags": {
		Kind:     "signature",
		Required: []string{`flag\.Bool\s*\(\s*"loud"`},
	},
	"command-line-subcommands": {
		Kind:     "signature",
		Required: []string{`baz`},
	},
	"http-server": {
		Kind:     "signature",
		Required: []string{`/time`, `time\.Now\s*\(`},
	},
	"tcp-server": {
		Kind:     "signature",
		Required: []string{`ToUpper`, `conn\.Write`},
	},
	"context": {
		Kind:     "signature",
		Required: []string{`ctx\.Done\s*\(`, `time\.After\s*\(`},
	},
	"spawning-processes": {
		Kind:     "signature",
		Required: []string{`exec\.Command\s*\(\s*"echo"`},
	},
}
