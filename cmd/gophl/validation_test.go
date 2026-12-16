package main

import (
	"regexp"
	"strings"
	"testing"
)

func TestValidationSpecsAreWellFormed(t *testing.T) {
	validKinds := map[string]bool{"output": true, "compile": true, "signature": true, "test": true}
	for dir, spec := range validationSpecs {
		if !validKinds[spec.Kind] {
			t.Errorf("%s: unknown validation kind %q", dir, spec.Kind)
		}
		if spec.Kind == "test" && strings.TrimSpace(spec.TestSource) == "" {
			t.Errorf("%s: test strategy has no test source", dir)
		}
		for _, pattern := range spec.Required {
			if _, err := regexp.Compile(pattern); err != nil {
				t.Errorf("%s: invalid regexp %q: %v", dir, pattern, err)
			}
		}
		if spec.Kind == "output" && spec.Expected == "" {
			// The exit lesson intentionally expects empty output; all other
			// output specs must describe something.
			if dir != "exit" {
				t.Errorf("%s: output strategy has empty expected output", dir)
			}
		}
	}
}

func TestEveryLessonHasValidationStrategy(t *testing.T) {
	lessons := testLessons(t)
	for _, lesson := range lessons {
		spec := validationSpec(lesson)
		if spec.Kind == "" {
			t.Fatalf("%s: no validation strategy", lesson.Dir)
		}
		if lesson.Exercise.Validation == nil {
			t.Fatalf("%s: explicit validation was not attached during loading", lesson.Dir)
		}
	}
}

func TestOutputValidationAvoidsDynamicLessons(t *testing.T) {
	lessons := testLessons(t)
	dynamic := []string{"varies", "differ", "depends on", "sample output", "may change", "vary"}
	for dir, spec := range validationSpecs {
		if spec.Kind != "output" {
			continue
		}
		lesson := lessons[lessonIndexByDir(lessons, dir)]
		note := strings.ToLower(lesson.OutputNote)
		for _, marker := range dynamic {
			if strings.Contains(note, marker) {
				t.Errorf("%s: output validation used on a dynamic lesson (%q)", dir, lesson.OutputNote)
			}
		}
	}
}

func TestFallbackCompileValidation(t *testing.T) {
	lessons := testLessons(t)
	index := lessonIndexByDir(lessons, "arrays")
	if index < 0 {
		t.Fatal("arrays lesson missing")
	}
	lesson := lessons[index]
	source := lesson.Source + "\n// practice copy\n"
	result := validateExercise(lesson, source)
	if !result.Passed {
		t.Fatalf("fallback compile validation should pass for valid changed source: %+v", result)
	}
	if result.Strategy != "Compilation" {
		t.Fatalf("fallback strategy = %q, want Compilation", result.Strategy)
	}

	failed := validateExercise(lesson, lesson.Source)
	if failed.Passed {
		t.Fatal("unchanged source must not validate")
	}
}

func TestSignatureValidationRejectsMissingDeclarations(t *testing.T) {
	lessons := testLessons(t)
	index := lessonIndexByDir(lessons, "structs")
	if index < 0 {
		t.Fatal("structs lesson missing")
	}
	lesson := lessons[index]
	if lesson.Exercise.Validation == nil || lesson.Exercise.Validation.Kind != "signature" {
		t.Fatal("structs lesson should use signature validation")
	}
	result := validateExercise(lesson, lesson.Source+"\n// practice\n")
	if result.Passed {
		t.Fatal("source without the required Book declarations should fail")
	}

	// Comments must not be able to satisfy a signature check.
	cheat := lesson.Source + "\n// type Book struct { Title string; Pages int }\n"
	result = validateExercise(lesson, cheat)
	if result.Passed {
		t.Fatal("a comment must not satisfy a signature check")
	}
}

func TestBuildDiff(t *testing.T) {
	diff := buildDiff("one\ntwo", "one\nthree\ntwo")
	if len(diff) != 3 {
		t.Fatalf("diff length = %d, want 3: %+v", len(diff), diff)
	}
	if diff[0].Kind != 0 || diff[1].Kind != 1 || diff[2].Kind != 0 {
		t.Fatalf("unexpected diff kinds: %+v", diff)
	}
}

func TestContainsLines(t *testing.T) {
	if !containsLines("intro\n0\n2\n4\noutro", "0\n2\n4") {
		t.Fatal("expected lines should be found in order")
	}
	if containsLines("4\n2\n0", "0\n2\n4") {
		t.Fatal("order matters")
	}
	if containsLines("nothing", "0\n2") {
		t.Fatal("missing lines should fail")
	}
	if !containsLines("anything", "") {
		t.Fatal("empty expectation always matches")
	}
}
