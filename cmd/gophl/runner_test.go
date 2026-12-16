package main

import (
	"strings"
	"testing"
)

func TestRunLessonHelloWorld(t *testing.T) {
	lessons := testLessons(t)
	lesson := findLesson(t, lessons, "hello-world")
	res := runLesson(lesson)
	if res.ErrorText != "" {
		t.Fatalf("unexpected run error: %s", res.ErrorText)
	}
	if res.TimedOut || res.ExitCode != 0 {
		t.Fatalf("unexpected result: exit=%d timedOut=%v stderr=%s", res.ExitCode, res.TimedOut, res.Stderr)
	}
	if strings.TrimSpace(res.Stdout) != "hello world" {
		t.Fatalf("stdout = %q, want hello world", res.Stdout)
	}
	if !strings.Contains(res.Command, "go run hello-world.go") {
		t.Fatalf("command = %q", res.Command)
	}
}

func TestRunLessonManualDoesNotExecute(t *testing.T) {
	lessons := testLessons(t)
	lesson := findLesson(t, lessons, "http-server")
	res := runLesson(lesson)
	if !res.Manual {
		t.Fatal("http-server should be reported as manual")
	}
	if res.Note == "" || res.Command != "" {
		t.Fatalf("manual result should explain requirements and not run: %+v", res)
	}
}

func TestRunLessonExitStatus(t *testing.T) {
	lessons := testLessons(t)
	lesson := findLesson(t, lessons, "exit")
	res := runLesson(lesson)
	if res.ErrorText != "" {
		t.Fatalf("run error: %s", res.ErrorText)
	}
	if res.ExitCode != 3 {
		t.Fatalf("exit code = %d, want 3 (stderr: %s)", res.ExitCode, res.Stderr)
	}
	if !strings.Contains(res.Stderr, "exit status 3") {
		t.Fatalf("stderr should include go run status, got %q", res.Stderr)
	}
}
