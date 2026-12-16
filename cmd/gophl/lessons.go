package main

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"
	"unicode"
)

// loadLessons reads the original Go by Example catalogue in its published
// order and enriches every entry with source, expected output, teaching
// material, and execution details.
func loadLessons() ([]Lesson, error) {
	data, err := content.ReadFile("content/examples.txt")
	if err != nil {
		return nil, fmt.Errorf("read lesson catalogue: %w", err)
	}

	entries, err := fs.ReadDir(content, "content/examples")
	if err != nil {
		return nil, fmt.Errorf("read lesson directory: %w", err)
	}

	directories := make(map[string]string)
	for _, entry := range entries {
		if entry.IsDir() {
			directories[normalize(entry.Name())] = entry.Name()
		}
	}

	stageByDir := buildStageMap()
	var lessons []Lesson

	for _, rawTitle := range strings.Split(string(data), "\n") {
		title := strings.TrimSpace(rawTitle)
		if title == "" {
			continue
		}

		slug, exists := directories[normalize(title)]
		if !exists {
			continue
		}

		lesson, err := loadLesson(title, slug, len(lessons)+1, stageByDir[slug])
		if err != nil {
			// Missing lesson source should be skipped rather than crashing the
			// whole application; the remaining lessons stay available.
			continue
		}
		lessons = append(lessons, lesson)
	}

	if len(lessons) == 0 {
		return nil, errors.New("no lessons could be loaded from embedded content")
	}
	return lessons, nil
}

func loadLesson(title, slug string, index int, stage string) (Lesson, error) {
	dirPath := path.Join("content/examples", slug)
	entries, err := fs.ReadDir(content, dirPath)
	if err != nil {
		return Lesson{}, err
	}

	sourceFile := ""
	var goFiles, shFiles []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".go") {
			goFiles = append(goFiles, name)
		}
		if strings.HasSuffix(name, ".sh") {
			shFiles = append(shFiles, name)
		}
	}
	sort.Strings(goFiles)
	sort.Strings(shFiles)

	preferred := slug + ".go"
	for _, name := range goFiles {
		if name == preferred {
			sourceFile = name
			break
		}
	}
	if sourceFile == "" && len(goFiles) > 0 {
		sourceFile = goFiles[0]
	}
	if sourceFile == "" {
		return Lesson{}, fmt.Errorf("no Go source for %s", slug)
	}

	sourceData, err := content.ReadFile(path.Join(dirPath, sourceFile))
	if err != nil {
		return Lesson{}, err
	}

	var steps []OutputStep
	scriptFile := slug + ".sh"
	foundScript := ""
	for _, name := range shFiles {
		if name == scriptFile {
			foundScript = name
			break
		}
	}
	if foundScript == "" && len(shFiles) > 0 {
		foundScript = shFiles[0]
	}
	if foundScript != "" {
		scriptData, readErr := content.ReadFile(path.Join(dirPath, foundScript))
		if readErr == nil {
			steps = parseOutputScript(string(scriptData))
		}
	}

	meta := metadataByDir[slug]
	outputNote := outputNotes[slug]
	if spec, ok := validationSpecs[slug]; ok {
		meta.Exercise.Validation = &spec
	} else {
		fallback := ValidationSpec{Kind: "compile"}
		meta.Exercise.Validation = &fallback
	}
	if foundScript == "" {
		outputNote = joinNotes(outputNote, "No expected-output script is bundled with this lesson.")
	} else if !stepsHaveOutput(steps) {
		outputNote = joinNotes(outputNote, "The lesson script does not show expected program output.")
	}
	if scriptHasAbbreviation(steps) {
		outputNote = joinNotes(outputNote, "Lines marked with '...' are abbreviated in the original script.")
	}

	runSpec := RunSpec{Kind: "run", Timeout: 25 * time.Second}
	if override, ok := runSpecOverrides[slug]; ok {
		runSpec = mergeRunSpec(runSpec, override)
	}

	return Lesson{
		Index:       index,
		Title:       title,
		Dir:         slug,
		SourceFile:  sourceFile,
		Source:      string(sourceData),
		Stage:       stage,
		Intro:       meta.Intro,
		Concepts:    meta.Concepts,
		Explanation: meta.Explanation,
		Mistake:     meta.Mistake,
		Exercise:    meta.Exercise,
		Output:      steps,
		OutputNote:  outputNote,
		Run:         runSpec,
	}, nil
}

func stepsHaveOutput(steps []OutputStep) bool {
	for _, step := range steps {
		if len(step.Output) > 0 {
			return true
		}
	}
	return false
}

func joinNotes(a, b string) string {
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + " " + b
}

func mergeRunSpec(base, over RunSpec) RunSpec {
	if over.Kind != "" {
		base.Kind = over.Kind
	}
	if over.Args != nil {
		base.Args = over.Args
	}
	if over.Env != nil {
		base.Env = over.Env
	}
	if over.Stdin != "" {
		base.Stdin = over.Stdin
	}
	if over.TempFixtures != nil {
		base.TempFixtures = over.TempFixtures
	}
	if over.Timeout > 0 {
		base.Timeout = over.Timeout
	}
	if over.InterruptAfter > 0 {
		base.InterruptAfter = over.InterruptAfter
	}
	if over.NeedsNetwork {
		base.NeedsNetwork = true
	}
	if over.ManualReason != "" {
		base.ManualReason = over.ManualReason
	}
	if over.Note != "" {
		base.Note = over.Note
	}
	return base
}

func normalize(value string) string {
	var result strings.Builder
	separator := false

	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		// Apostrophes are omitted from slugs ("Exec'ing" -> execing).
		if r == '\'' || r == '’' {
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			result.WriteRune(r)
			separator = false
		} else if !separator && result.Len() > 0 {
			result.WriteByte('-')
			separator = true
		}
	}

	return strings.Trim(result.String(), "-")
}
