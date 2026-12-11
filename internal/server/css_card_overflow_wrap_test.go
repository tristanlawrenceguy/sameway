package server_test

import (
	"strings"
	"testing"
)

// TestCardTitleOverflowWrapNormal checks that .sw-card__title uses
// overflow-wrap: normal so text wraps between words first instead of
// breaking at any point and stacking inline children onto separate lines.
// Covers acceptance items 1, 2, 3 — natural wrapping at narrow widths.
func TestCardTitleOverflowWrapNormal(t *testing.T) {
	t.Parallel()
	css := cardCSS(t)

	// The rule .sw-card__title must use overflow-wrap: normal.
	if !strings.Contains(css, ".sw-card__title") && strings.Contains(css, "overflow-wrap: normal") {
		// Not a real failure path; the check below is sufficient.
	}
	if !strings.Contains(css, "overflow-wrap: normal") {
		t.Error("card title should use 'overflow-wrap: normal' for natural word-boundary wrapping at narrow viewports like 320px; current value causes each inline child (text nodes and <mark> elements) to stack vertically on its own line")
	}

	// The rule .sw-card__title must not use overflow-wrap: anywhere.
	if strings.Contains(css, "overflow-wrap: anywhere") {
		t.Error("card title still uses 'overflow-wrap: anywhere' which breaks text at any point and causes vertical stacking of inline children (text nodes and <mark> elements) onto separate lines at narrow widths; change to 'overflow-wrap: normal' so words wrap between spaces first")
	}

	// Verify that overflow-wrap: normal appears on the .sw-card__title line.
	lines := strings.Split(css, "\n")
	foundTitleRule := false
	for _, line := range lines {
		if strings.Contains(line, ".sw-card__title ") && !strings.Contains(line, ".sw-card__title a") {
			foundTitleRule = true
			if !strings.Contains(line, "overflow-wrap: normal") {
				t.Errorf("the .sw-card__title rule should contain 'overflow-wrap: normal', got line: %s", strings.TrimSpace(line))
			}
		}
	}
	if !foundTitleRule {
		t.Error("could not find the .sw-card__title CSS rule in card style.css")
	}
}

// TestCardMetaOverflowWrapNormal checks that .sw-card__meta also uses
// overflow-wrap: normal so its text wraps naturally at narrow widths.
// Covers acceptance item 3 — meta text should not stack vertically either.
func TestCardMetaOverflowWrapNormal(t *testing.T) {
	t.Parallel()
	css := cardCSS(t)

	// Verify that overflow-wrap: normal appears on the .sw-card__meta line.
	lines := strings.Split(css, "\n")
	foundMetaRule := false
	for _, line := range lines {
		if strings.Contains(line, ".sw-card__meta ") && !strings.Contains(line, ".sw-card__meta") == false {
			foundMetaRule = true
			if !strings.Contains(line, "overflow-wrap: normal") {
				t.Errorf("the .sw-card__meta rule should contain 'overflow-wrap: normal', got line: %s", strings.TrimSpace(line))
			}
		}
	}
	if !foundMetaRule {
		t.Error("could not find the .sw-card__meta CSS rule in card style.css")
	}

	// The entire file should have overflow-wrap: normal for both rules.
	if strings.Contains(css, "overflow-wrap: anywhere") {
		t.Error("card meta still uses 'overflow-wrap: anywhere' which causes vertical stacking of inline children at narrow viewports; change to 'overflow-wrap: normal' so words wrap between spaces first")
	}
}
