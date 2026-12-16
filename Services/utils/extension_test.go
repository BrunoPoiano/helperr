package utils

import "testing"

func TestParseUndesiredExtentions(t *testing.T) {
	for _, input := range []string{"", "[]", "[ , ]"} {
		if got := ParseUndesiredExtentions(input); len(got) != 0 {
			t.Errorf("ParseUndesiredExtentions(%q) = %v, want empty", input, got)
		}
	}
	got := ParseUndesiredExtentions("[.exe, .rar, ]")
	if len(got) != 2 || !got[".exe"] || !got[".rar"] || got[""] {
		t.Errorf("unexpected extensions: %v", got)
	}
}
