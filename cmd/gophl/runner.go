package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// runLesson executes a lesson's original Go source in an isolated temporary
// directory. It never runs commands extracted from the lesson shell scripts.
func runLesson(lesson Lesson) RunResult {
	return runLessonSource(lesson, lesson.Source)
}

// runLessonSource executes the supplied source as a temporary copy of the
// lesson. The embedded curriculum file is never modified.
func runLessonSource(lesson Lesson, source string) RunResult {
	return runLessonWithTest(lesson, source, lesson.Run, "")
}

// runLessonCompile checks that the supplied source compiles and that its
// package tests compile, without running any tests.
func runLessonCompile(lesson Lesson, source string) RunResult {
	spec := lesson.Run
	spec.Kind = "compile"
	spec.ManualReason = ""
	spec.InterruptAfter = 0
	spec.Note = ""
	return runLessonWithTest(lesson, source, spec, "")
}

// runLessonTest runs only the injected validation test for the supplied source.
func runLessonTest(lesson Lesson, source, testSource string) RunResult {
	spec := lesson.Run
	spec.Kind = "custom-test"
	spec.ManualReason = ""
	spec.InterruptAfter = 0
	spec.Note = ""
	return runLessonWithTest(lesson, source, spec, testSource)
}

func runLessonWithTest(lesson Lesson, source string, spec RunSpec, testSource string) RunResult {
	result := RunResult{LessonDir: lesson.Dir, Note: spec.Note}

	if spec.Kind == "manual" || spec.ManualReason != "" {
		result.Manual = true
		if spec.ManualReason != "" {
			result.Note = spec.ManualReason
		}
		return result
	}

	goBin, err := exec.LookPath("go")
	if err != nil {
		result.ErrorText = "The Go toolchain was not found in PATH. Install Go from https://go.dev/dl/ and try again."
		return result
	}

	dir, err := os.MkdirTemp("", "gophl-run-*")
	if err != nil {
		result.ErrorText = "Could not create a temporary directory: " + err.Error()
		return result
	}
	defer os.RemoveAll(dir)

	if err := copyLessonFiles(lesson, dir); err != nil {
		result.ErrorText = "Could not prepare the example files: " + err.Error()
		return result
	}

	// The playground and validation operate on a temporary copy. Writing the
	// source here is what makes that guarantee explicit.
	if err := os.WriteFile(filepath.Join(dir, lesson.SourceFile), []byte(source), 0o644); err != nil {
		result.ErrorText = "Could not prepare the example source: " + err.Error()
		return result
	}
	if testSource != "" {
		if err := os.WriteFile(filepath.Join(dir, "gophl_validation_test.go"), []byte(testSource), 0o644); err != nil {
			result.ErrorText = "Could not prepare the validation test: " + err.Error()
			return result
		}
	}

	// Give each run its own temporary directory for os.TempDir(), so examples
	// that read or write temp files never touch the user's files.
	tmpDir := filepath.Join(dir, "tmp")
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		result.ErrorText = "Could not create the example temp directory: " + err.Error()
		return result
	}
	for name, contents := range spec.TempFixtures {
		dest := filepath.Join(tmpDir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			result.ErrorText = "Could not prepare fixture files: " + err.Error()
			return result
		}
		if err := os.WriteFile(dest, []byte(contents), 0o644); err != nil {
			result.ErrorText = "Could not prepare fixture files: " + err.Error()
			return result
		}
	}

	// A small module file lets examples use current Go language features and
	// lets 'go test' run without touching the user's module cache layout.
	langVersion := goLanguageVersion()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"),
		[]byte("module gophl-example\n\ngo "+langVersion+"\n"), 0o644); err != nil {
		result.ErrorText = "Could not prepare the example module: " + err.Error()
		return result
	}

	timeout := spec.Timeout
	if timeout <= 0 {
		timeout = 25 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	env := buildRunEnv(tmpDir, spec.Env)

	// Signals needs a real process to signal, so build a binary first instead
	// of signaling the 'go run' wrapper.
	if spec.Kind == "run" && spec.InterruptAfter > 0 {
		binary := filepath.Join(dir, "example-bin")
		if runtime.GOOS == "windows" {
			binary += ".exe"
		}
		buildCmd := exec.CommandContext(ctx, goBin, "build", "-o", binary, lesson.SourceFile)
		buildCmd.Dir = dir
		buildCmd.Env = env
		buildCmd.WaitDelay = 2 * time.Second
		var buildOut, buildErr bytes.Buffer
		buildCmd.Stdout = &buildOut
		buildCmd.Stderr = &buildErr

		start := time.Now()
		buildErrRun := buildCmd.Run()
		if buildErrRun != nil {
			result.Command = "go build " + lesson.SourceFile
			result.Stdout = buildOut.String()
			result.Stderr = buildErr.String()
			result.Duration = time.Since(start)
			result.ExitCode = exitCodeFromError(buildErrRun)
			if ctx.Err() == context.DeadlineExceeded {
				result.TimedOut = true
			}
			return result
		}

		runCmd := exec.CommandContext(ctx, binary, spec.Args...)
		runCmd.Dir = dir
		runCmd.Env = env
		runCmd.WaitDelay = 2 * time.Second
		if spec.Stdin != "" {
			runCmd.Stdin = strings.NewReader(spec.Stdin)
		}
		args := append([]string{"run", lesson.SourceFile}, spec.Args...)
		result.Command = displayCommand("go", args...)
		runStarted := time.Now()
		var stdout, stderr bytes.Buffer
		runCmd.Stdout = &stdout
		runCmd.Stderr = &stderr
		if err := runCmd.Start(); err != nil {
			result.ErrorText = "Could not start the example: " + err.Error()
			return result
		}
		go func(after time.Duration) {
			timer := time.NewTimer(after)
			defer timer.Stop()
			<-timer.C
			_ = runCmd.Process.Signal(os.Interrupt)
			// If interrupt is unsupported (for example on some platforms),
			// fall back to a hard stop shortly afterwards.
			fallback := time.NewTimer(2 * time.Second)
			defer fallback.Stop()
			select {
			case <-fallback.C:
				_ = runCmd.Process.Kill()
			case <-ctx.Done():
			}
		}(spec.InterruptAfter)
		waitErr := runCmd.Wait()
		result.Duration = time.Since(runStarted)
		result.Stdout = stdout.String()
		result.Stderr = stderr.String()
		finishRunResult(&result, waitErr, ctx)
		return result
	}

	var cmd *exec.Cmd
	switch spec.Kind {
	case "compile":
		cmd = exec.CommandContext(ctx, goBin, "test", "-vet=off", "-run", "^$")
		result.Command = "go test -vet=off -run ^$"
	case "custom-test":
		cmd = exec.CommandContext(ctx, goBin, "test", "-vet=off", "-run", "TestGophlExercise", "-v")
		result.Command = "go test -vet=off -run TestGophlExercise -v"
	case "test":
		cmd = exec.CommandContext(ctx, goBin, "test", "-v")
		result.Command = "go test -v"
	default:
		args := append([]string{"run", lesson.SourceFile}, spec.Args...)
		cmd = exec.CommandContext(ctx, goBin, args...)
		result.Command = displayCommand("go", args...)
	}

	cmd.Dir = dir
	cmd.Env = env
	cmd.WaitDelay = 2 * time.Second
	if spec.Stdin != "" {
		cmd.Stdin = strings.NewReader(spec.Stdin)
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	start := time.Now()
	waitErr := cmd.Run()
	result.Duration = time.Since(start)
	result.Stdout = stdout.String()
	result.Stderr = stderr.String()
	finishRunResult(&result, waitErr, ctx)
	if spec.Kind == "run" {
		applyGoRunExitCode(&result)
	}
	return result
}

// applyGoRunExitCode replaces 'go run's generic exit status 1 with the
// program's own status when the go tool reports it on stderr.
func applyGoRunExitCode(result *RunResult) {
	for _, line := range strings.Split(result.Stderr, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "exit status ") {
			continue
		}
		if code, err := strconv.Atoi(strings.TrimPrefix(line, "exit status ")); err == nil {
			result.ExitCode = code
		}
	}
}

func finishRunResult(result *RunResult, waitErr error, ctx context.Context) {
	result.ExitCode = 0
	if waitErr == nil {
		return
	}
	if ctx.Err() == context.DeadlineExceeded {
		result.TimedOut = true
		result.ExitCode = -1
		return
	}
	var exitErr *exec.ExitError
	if errors.As(waitErr, &exitErr) {
		result.ExitCode = exitErr.ExitCode()
		return
	}
	if errors.Is(waitErr, context.Canceled) {
		result.ExitCode = -1
		return
	}
	result.ErrorText = waitErr.Error()
	result.ExitCode = -1
}

func exitCodeFromError(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return -1
}

func displayCommand(name string, args ...string) string {
	parts := []string{name}
	for _, arg := range args {
		if arg == "" || strings.ContainsAny(arg, " \t\n\"'") {
			parts = append(parts, strconv.Quote(arg))
		} else {
			parts = append(parts, arg)
		}
	}
	return strings.Join(parts, " ")
}

func buildRunEnv(tmpDir string, extra []string) []string {
	base := os.Environ()
	env := make([]string, 0, len(base)+len(extra)+5)
	for _, entry := range base {
		key := entry
		if idx := strings.IndexByte(entry, '='); idx >= 0 {
			key = entry[:idx]
		}
		switch key {
		case "TMPDIR", "TMP", "TEMP", "GOTOOLCHAIN", "GOWORK":
			continue
		}
		env = append(env, entry)
	}
	env = append(env,
		"TMPDIR="+tmpDir,
		"TMP="+tmpDir,
		"TEMP="+tmpDir,
		"GOTOOLCHAIN=local",
		"GOWORK=off",
	)
	env = append(env, extra...)
	return env
}

func goLanguageVersion() string {
	version := runtime.Version()
	if !strings.HasPrefix(version, "go") || strings.Contains(version, "devel") {
		return "1.27"
	}
	version = strings.TrimPrefix(version, "go")
	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		return "1.27"
	}
	major := strings.TrimLeft(parts[0], "0123456789")
	if major != "" {
		return "1.27"
	}
	minor := parts[1]
	for i, r := range minor {
		if r < '0' || r > '9' {
			minor = minor[:i]
			break
		}
	}
	if parts[0] == "" || minor == "" {
		return "1.27"
	}
	return parts[0] + "." + minor
}

// copyLessonFiles copies the lesson source and supporting files into dir,
// skipping only the shell script and top-level metadata hash.
func copyLessonFiles(lesson Lesson, dir string) error {
	root := path.Join("content/examples", lesson.Dir)
	return fs.WalkDir(content, root, func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if name == root {
			return nil
		}
		rel := strings.TrimPrefix(name, root+"/")
		if rel == name || rel == "" {
			return nil
		}

		base := path.Base(name)
		if entry.IsDir() {
			return os.MkdirAll(filepath.Join(dir, filepath.FromSlash(rel)), 0o755)
		}
		if strings.HasSuffix(base, ".sh") {
			return nil
		}
		if !strings.Contains(rel, "/") && strings.HasSuffix(base, ".hash") {
			return nil
		}

		data, err := content.ReadFile(name)
		if err != nil {
			return err
		}
		dest := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dest, data, 0o644)
	})
}

// formatDuration renders a short, readable duration for the run panel.
func formatDuration(d time.Duration) string {
	if d <= 0 {
		return "0ms"
	}
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	return fmt.Sprintf("%.2fs", d.Seconds())
}
