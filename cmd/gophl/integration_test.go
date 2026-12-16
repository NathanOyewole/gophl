package main

import (
	"os"
	"testing"
)

// TestRunAllExamples executes every auto-runnable lesson through the same
// runner the UI uses. It is opt-in because it invokes the Go toolchain and a
// few examples sleep for several seconds:
//
//	GOPHL_INTEGRATION=1 go test ./cmd/gophl -run TestRunAllExamples -v -timeout 5m
func TestRunAllExamples(t *testing.T) {
	if os.Getenv("GOPHL_INTEGRATION") != "1" {
		t.Skip("set GOPHL_INTEGRATION=1 to execute all examples")
	}
	lessons, err := loadLessons()
	if err != nil {
		t.Fatal(err)
	}

	intentionalNonZero := map[string]bool{
		"exit":  true,
		"panic": true,
	}

	for _, lesson := range lessons {
		lesson := lesson
		t.Run(lesson.Dir, func(t *testing.T) {
			if lesson.Run.Kind == "manual" {
				res := runLesson(lesson)
				if !res.Manual || res.Note == "" {
					t.Fatalf("manual lesson did not report a clear reason: %+v", res)
				}
				return
			}
			res := runLesson(lesson)
			if res.ErrorText != "" {
				t.Fatalf("run error: %s\nstdout:\n%s\nstderr:\n%s", res.ErrorText, res.Stdout, res.Stderr)
			}
			if res.TimedOut {
				t.Fatalf("timed out after %v\nstdout:\n%s\nstderr:\n%s", res.Duration, res.Stdout, res.Stderr)
			}
			if res.ExitCode != 0 && !intentionalNonZero[lesson.Dir] {
				t.Fatalf("exit code %d\nstdout:\n%s\nstderr:\n%s", res.ExitCode, res.Stdout, res.Stderr)
			}
			if intentionalNonZero[lesson.Dir] && res.ExitCode == 0 {
				t.Fatalf("expected a non-zero exit code for %s", lesson.Dir)
			}
			if res.Stdout == "" && res.Stderr == "" {
				t.Fatalf("example produced no output")
			}
			t.Logf("%s (exit %d, %s)\nstdout:\n%s\nstderr:\n%s",
				res.Command, res.ExitCode, formatDuration(res.Duration), res.Stdout, res.Stderr)
		})
	}
}
