package main

import (
	"strings"
)

// parseOutputScript extracts commands and their expected output from a Go by
// Example shell script. It intentionally does not execute or interpret shell.
//
// Rules:
//   - Lines starting with "#" are commentary and are skipped.
//   - Lines starting with "$ " start a new command step.
//   - Every other line belongs to the most recent command as output.
//   - Consecutive blank lines collapse to one; leading/trailing blanks are
//     trimmed per step.
func parseOutputScript(script string) []OutputStep {
	script = strings.ReplaceAll(script, "\r\n", "\n")
	script = strings.ReplaceAll(script, "\r", "\n")

	var steps []OutputStep
	for _, raw := range strings.Split(script, "\n") {
		line := strings.TrimRight(raw, " \t")
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(line, "$ ") || trimmed == "$" {
			cmd := strings.TrimSpace(strings.TrimPrefix(trimmed, "$"))
			steps = append(steps, OutputStep{Command: cmd})
			continue
		}
		if len(steps) == 0 {
			continue
		}

		// Collapse runs of blank lines inside an output block.
		if trimmed == "" {
			out := steps[len(steps)-1].Output
			if len(out) == 0 || out[len(out)-1] == "" {
				continue
			}
		}
		steps[len(steps)-1].Output = append(steps[len(steps)-1].Output, line)
	}

	for i := range steps {
		out := steps[i].Output
		for len(out) > 0 && strings.TrimSpace(out[0]) == "" {
			out = out[1:]
		}
		for len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
			out = out[:len(out)-1]
		}
		steps[i].Output = out
	}

	return steps
}

// scriptHasAbbreviation reports whether the original script abbreviates output
// using an ellipsis line or trailing "...".
func scriptHasAbbreviation(steps []OutputStep) bool {
	for _, step := range steps {
		for _, line := range step.Output {
			t := strings.TrimSpace(line)
			if t == "..." || strings.HasSuffix(t, "...") {
				return true
			}
		}
	}
	return false
}
