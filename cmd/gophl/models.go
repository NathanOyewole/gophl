package main

import "time"

// Lesson is a fully loaded lesson: source code, expected output, teaching
// material, and execution configuration.
type Lesson struct {
	Index       int // 1-based position in the curriculum
	Title       string
	Dir         string
	SourceFile  string
	Source      string
	Stage       string
	Intro       string
	Concepts    []string
	Explanation []string
	Mistake     string
	Exercise    Exercise
	Output      []OutputStep
	OutputNote  string
	Run         RunSpec
}

// OutputStep is one command and its expected output, parsed from the lesson's
// Go by Example shell script.
type OutputStep struct {
	Command string
	Output  []string
}

// Exercise is a small, practical task for a lesson.
type Exercise struct {
	Prompt       string
	Requirements []string
	Hint         string
	Validation   *ValidationSpec
}

// RunSpec describes how an example should be executed.
type RunSpec struct {
	Kind           string // "run", "test", or "manual"
	Args           []string
	Env            []string
	Stdin          string
	TempFixtures   map[string]string // files created in the isolated temp dir
	Timeout        time.Duration
	InterruptAfter time.Duration
	NeedsNetwork   bool
	ManualReason   string
	Note           string
}

// RunResult is the outcome of executing an example.
type RunResult struct {
	LessonDir  string
	Command    string
	Stdout     string
	Stderr     string
	ExitCode   int
	Duration   time.Duration
	TimedOut   bool
	Manual     bool
	Playground bool
	ErrorText  string
	Note       string
}

// Progress is persisted locally as human-readable JSON.
type Progress struct {
	Version       int             `json:"version"`
	Completed     map[string]bool `json:"completed_lessons"`
	Exercises     map[string]bool `json:"completed_exercises"`
	Bookmarks     map[string]bool `json:"bookmarked_lessons,omitempty"`
	CurrentLesson string          `json:"current_lesson,omitempty"`
}

func newProgress() Progress {
	return Progress{
		Version:   2,
		Completed: map[string]bool{},
		Exercises: map[string]bool{},
		Bookmarks: map[string]bool{},
	}
}

// LessonMetadata is the curated teaching material for a single lesson.
type LessonMetadata struct {
	Intro       string
	Concepts    []string
	Explanation []string
	Mistake     string
	Exercise    Exercise
}
