package server_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// cardCSS reads design/components/card/style.css for this package.
func cardCSS(t *testing.T) string {
	t.Helper()
	// The path is relative to the repo root; tests in subdirectories
	// need it anchored so go test ./... works from any package.
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working dir: %v", err)
	}
	// Walk up until we find the repo root (the directory with design/).
	for {
		if _, err := os.Stat(filepath.Join(cwd, "design")); err == nil {
			break
		}
		parent := filepath.Dir(cwd)
		if parent == cwd {
			t.Fatal("cannot find repo root (directory containing design/)")
		}
		cwd = parent
	}
	b, err := os.ReadFile(filepath.Join(cwd, "design", "components", "card", "style.css"))
	if err != nil {
		t.Fatalf("read card CSS: %v", err)
	}
	return string(b)
}

// TestCardTitleLinkIsBlockDisplay checks that the title link uses block
// display so its content flows as continuous inline text — words wrap
// naturally across lines instead of each becoming a flex item that stacks
// vertically.  Covers acceptance items 1, 2, 3.
func TestCardTitleLinkIsBlockDisplay(t *testing.T) {
	t.Parallel()
	css := cardCSS(t)

	// The rule .sw-card__title a must not use display: inline-flex.
	if strings.Contains(css, ".sw-card__title a { display: inline-flex") {
		t.Error("card title link uses 'display: inline-flex' which turns every child (text nodes and <mark> elements) into separate flex items that stack vertically at narrow widths; change to 'display: block' so text wraps naturally between words")
	}

	// It must use display: block.
	if !strings.Contains(css, ".sw-card__title a { display: block") {
		t.Error("card title link should use 'display: block' for natural inline wrapping of mixed text and <mark> elements at narrow widths like 320px")
	}
}

// TestCardTitleLinkHasNoAlignItemsCenter checks that the flex-specific
// align-items property is removed from the title link rule, because it
// has no effect on a block-level element and signals the old flex layout.
func TestCardTitleLinkHasNoAlignItemsCenter(t *testing.T) {
	t.Parallel()
	css := cardCSS(t)

	// The .sw-card__title a rule must not contain align-items: center.
	lines := strings.Split(css, "\n")
	for _, line := range lines {
		if strings.Contains(line, ".sw-card__title a") &&
			strings.Contains(line, "align-items: center") {
			t.Error("card title link still has 'align-items: center' which belongs to the old inline-flex layout; remove it when changing to display: block")
		}
	}
}

// TestCardTitleLinkPreservesAccessibilityTarget checks that min-height for
// the 44px accessible target is preserved after the display change.
func TestCardTitleLinkPreservesAccessibilityTarget(t *testing.T) {
	t.Parallel()
	css := cardCSS(t)

	// The rule must still include min-height: var(--sw-size-target).
	if !strings.Contains(css, ".sw-card__title a") ||
		!strings.Contains(css, "min-height: var(--sw-size-target)") {
		t.Error("card title link should keep 'min-height: var(--sw-size-target)' for the 44px accessible target (WCAG 2.5.5)")
	}

	// It must still include color and text-decoration properties.
	for _, prop := range []string{"color: var(--sw-color-accent)", "text-decoration-thickness: 1px", "text-underline-offset: 0.2em"} {
		if !strings.Contains(css, prop) {
			t.Errorf("card title link should still include %q for accessible styling", prop)
		}
	}
}
