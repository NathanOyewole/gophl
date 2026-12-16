package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestRenderBoxExactWidths(t *testing.T) {
	for _, width := range []int{20, 34, 48, 60, 76} {
		for _, suffix := range []string{"", "1-10/42"} {
			lines := renderBoxTitled("SOURCE CODE", suffix, []string{"hello", "world"}, width, 5)
			if len(lines) != 5 {
				t.Fatalf("height = %d, want 5", len(lines))
			}
			for i, line := range lines {
				if w := ansi.StringWidth(line); w != width {
					t.Errorf("width %d suffix %q line %d width = %d, want %d: %q",
						width, suffix, i, w, width, ansi.Strip(line))
				}
			}
		}
	}
}

func TestWrapANSIRespectsWidth(t *testing.T) {
	cases := []struct {
		text  string
		width int
	}{
		{strings.Repeat("hello world ", 20), 30},
		{"supercalifragilisticexpialidocious", 10},
		{"a\nb", 5},
	}
	for _, tc := range cases {
		for _, line := range wrapANSI(tc.text, tc.width) {
			if w := ansi.StringWidth(line); w > tc.width {
				t.Errorf("wrapANSI(%q, %d) produced width %d: %q", tc.text, tc.width, w, line)
			}
		}
	}
}

func TestScrollBounds(t *testing.T) {
	if got := scrollBounds(10, 5, 5); got != 0 {
		t.Errorf("scrollBounds = %d, want 0", got)
	}
	if got := scrollBounds(3, 5, 5); got != 0 {
		t.Errorf("scrollBounds = %d, want 0", got)
	}
	if got := scrollBounds(8, 20, 5); got != 8 {
		t.Errorf("scrollBounds = %d, want 8", got)
	}
	if got := scrollBounds(100, 20, 5); got != 15 {
		t.Errorf("scrollBounds = %d, want 15", got)
	}
}
