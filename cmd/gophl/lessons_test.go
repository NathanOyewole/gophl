package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func TestLoadLessons(t *testing.T) {
	lessons, err := loadLessons()
	if err != nil {
		t.Fatalf("loadLessons: %v", err)
	}
	if len(lessons) != 85 {
		t.Fatalf("expected 85 lessons, got %d", len(lessons))
	}
	if lessons[0].Title != "Hello World" || lessons[0].Dir != "hello-world" {
		t.Fatalf("unexpected first lesson: %+v", lessons[0])
	}
	if lessons[len(lessons)-1].Dir != "exit" {
		t.Fatalf("unexpected last lesson: %+v", lessons[len(lessons)-1])
	}

	seen := map[string]bool{}
	for i, lesson := range lessons {
		if lesson.Index != i+1 {
			t.Errorf("lesson %s has index %d, want %d", lesson.Dir, lesson.Index, i+1)
		}
		if seen[lesson.Dir] {
			t.Errorf("duplicate lesson dir %s", lesson.Dir)
		}
		seen[lesson.Dir] = true
		if lesson.Source == "" || lesson.SourceFile == "" {
			t.Errorf("lesson %s has no source", lesson.Dir)
		}
		if lesson.Stage == "" {
			t.Errorf("lesson %s has no stage", lesson.Dir)
		}
		if lesson.Intro == "" || len(lesson.Concepts) == 0 || len(lesson.Explanation) == 0 {
			t.Errorf("lesson %s is missing teaching material", lesson.Dir)
		}
		if lesson.Mistake == "" {
			t.Errorf("lesson %s is missing common mistake", lesson.Dir)
		}
		if lesson.Exercise.Prompt == "" || len(lesson.Exercise.Requirements) == 0 || lesson.Exercise.Hint == "" {
			t.Errorf("lesson %s is missing exercise material", lesson.Dir)
		}
		if lesson.Run.Kind == "" {
			t.Errorf("lesson %s has no run kind", lesson.Dir)
		}
	}

	// Verify every stage directory exists in the catalog and vice versa.
	stageDirs := buildStageMap()
	if len(stageDirs) != len(lessons) {
		t.Errorf("stage map has %d dirs, catalog has %d", len(stageDirs), len(lessons))
	}
	for dir := range stageDirs {
		if !seen[dir] {
			t.Errorf("stage map references unknown lesson %s", dir)
		}
	}

	testingLesson := findLesson(t, lessons, "testing-and-benchmarking")
	if testingLesson.SourceFile != "main_test.go" {
		t.Errorf("testing lesson source = %q, want main_test.go", testingLesson.SourceFile)
	}
	if !stepsHaveOutput(testingLesson.Output) {
		t.Errorf("testing lesson has no expected output")
	}

	hello := findLesson(t, lessons, "hello-world")
	if len(hello.Output) == 0 || hello.Output[0].Command != "go run hello-world.go" {
		t.Errorf("unexpected hello-world output steps: %+v", hello.Output)
	}
	if len(hello.Output[0].Output) == 0 || hello.Output[0].Output[0] != "hello world" {
		t.Errorf("unexpected hello-world output: %+v", hello.Output[0].Output)
	}

	embed := findLesson(t, lessons, "embed-directive")
	if embed.OutputNote == "" || len(embed.Output) == 0 {
		t.Errorf("embed-directive should have output and caveat")
	}

	for _, dir := range []string{"http-server", "tcp-server", "context"} {
		l := findLesson(t, lessons, dir)
		if l.Run.Kind != "manual" || l.Run.ManualReason == "" {
			t.Errorf("%s should be manual with a reason", dir)
		}
	}
}

func findLesson(t *testing.T, lessons []Lesson, dir string) Lesson {
	t.Helper()
	for _, l := range lessons {
		if l.Dir == dir {
			return l
		}
	}
	t.Fatalf("lesson %s not found", dir)
	return Lesson{}
}

func TestParseOutputScript(t *testing.T) {
	script := `# leading comment
$ go run hello.go
hello
world

# middle comment
second line after comment
$ go build hello.go
$ ./hello --flag
output one
output two

`
	steps := parseOutputScript(script)
	if len(steps) != 3 {
		t.Fatalf("expected 3 steps, got %d: %+v", len(steps), steps)
	}
	if steps[0].Command != "go run hello.go" {
		t.Errorf("step0 command = %q", steps[0].Command)
	}
	want := []string{"hello", "world", "", "second line after comment"}
	if strings.Join(steps[0].Output, "|") != strings.Join(want, "|") {
		t.Errorf("step0 output = %#v, want %#v", steps[0].Output, want)
	}
	if steps[1].Command != "go build hello.go" || len(steps[1].Output) != 0 {
		t.Errorf("step1 = %+v", steps[1])
	}
	if steps[2].Command != "./hello --flag" || len(steps[2].Output) != 2 {
		t.Errorf("step2 = %+v", steps[2])
	}
}

func TestProgressPersistenceAndReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "progress.json")
	store := loadProgressStoreFrom(path)
	if store.IsComplete("hello-world") {
		t.Fatal("new progress should be empty")
	}
	if err := store.SetComplete("hello-world", true); err != nil {
		t.Fatalf("SetComplete: %v", err)
	}
	if err := store.SetExerciseComplete("values", true); err != nil {
		t.Fatalf("SetExerciseComplete: %v", err)
	}
	if err := store.SetCurrent("variables"); err != nil {
		t.Fatalf("SetCurrent: %v", err)
	}

	reloaded := loadProgressStoreFrom(path)
	if !reloaded.IsComplete("hello-world") || !reloaded.IsExerciseComplete("values") || reloaded.Data.CurrentLesson != "variables" {
		t.Fatalf("progress did not persist: %+v", reloaded.Data)
	}

	done, err := reloaded.ToggleComplete("hello-world")
	if err != nil || done {
		t.Fatalf("toggle complete = %v, %v", done, err)
	}
	if reloaded.IsComplete("hello-world") {
		t.Fatal("lesson should be unmarked")
	}

	if err := reloaded.Reset(); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	afterReset := loadProgressStoreFrom(path)
	if afterReset.CompletedCount() != 0 || afterReset.IsExerciseComplete("values") || afterReset.Data.CurrentLesson != "" {
		t.Fatalf("reset did not clear progress: %+v", afterReset.Data)
	}
}

func TestCorruptProgressDoesNotCrash(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	store := loadProgressStoreFrom(path)
	if err := store.SetComplete("values", true); err != nil {
		t.Fatal(err)
	}
	if err := writeFileForTest(path, "{not json"); err != nil {
		t.Fatal(err)
	}
	loaded := loadProgressStoreFrom(path)
	if loaded.CompletedCount() != 0 {
		t.Fatalf("corrupt progress should load empty, got %+v", loaded.Data)
	}
}

func writeFileForTest(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o600)
}

func TestHighlightGoPreservesSource(t *testing.T) {
	lessons, err := loadLessons()
	if err != nil {
		t.Fatal(err)
	}
	lesson := findLesson(t, lessons, "hello-world")
	lines := highlightGo(lesson.Source)
	expanded := strings.ReplaceAll(strings.TrimSuffix(lesson.Source, "\n"), "\t", "    ")
	plain := make([]string, len(lines))
	for i, line := range lines {
		plain[i] = ansi.Strip(line)
	}
	if strings.Join(plain, "\n") != expanded {
		t.Fatalf("highlighted text differs from source\ngot:\n%s\nwant:\n%s", strings.Join(plain, "\n"), expanded)
	}
}

func TestParseOutputMissingScript(t *testing.T) {
	steps := parseOutputScript("")
	if len(steps) != 0 {
		t.Fatalf("expected no steps, got %+v", steps)
	}
	if !scriptHasAbbreviation([]OutputStep{{Command: "x", Output: []string{"..."}}}) {
		t.Fatal("ellipsis should be detected")
	}
	if scriptHasAbbreviation([]OutputStep{{Command: "x", Output: []string{"hello"}}}) {
		t.Fatal("plain output should not be marked abbreviated")
	}
}

func TestRunSpecDefaults(t *testing.T) {
	lessons, err := loadLessons()
	if err != nil {
		t.Fatal(err)
	}
	flags := findLesson(t, lessons, "command-line-flags")
	if len(flags.Run.Args) != 4 {
		t.Errorf("expected demo args for command-line-flags, got %v", flags.Run.Args)
	}
	lineFilters := findLesson(t, lessons, "line-filters")
	if !strings.Contains(lineFilters.Run.Stdin, "hello") {
		t.Errorf("line-filters should have demo stdin")
	}
	reading := findLesson(t, lessons, "reading-files")
	if reading.Run.TempFixtures["dat"] == "" {
		t.Errorf("reading-files needs dat fixture")
	}
	hello := findLesson(t, lessons, "hello-world")
	if hello.Run.Timeout != 25*time.Second {
		t.Errorf("unexpected default timeout: %v", hello.Run.Timeout)
	}
}
