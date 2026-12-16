package server_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoDirectPropsTypeAssertion checks that canvas.go no longer contains a
// direct type assertion on b.Fields["props"].(map[string]any). This is the
// core fix from backlog #1445: props stored as JSON strings were silently
// failing because the only place using blockProps was canvasBlock, but the
// same pattern remained in blockItem and canvasDelete. Acceptance item 2.
func TestNoDirectPropsTypeAssertion(t *testing.T) {
	t.Parallel()

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working dir: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(cwd, "canvas.go"))
	if err != nil {
		t.Fatalf("read canvas.go: %v", err)
	}
	src := string(data)

	// The blockProps helper itself is allowed to use the direct assertion;
	// we only forbid call sites that should be using blockProps instead.
	lines := strings.Split(src, "\n")
	inBlockProps := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.Contains(trimmed, "func blockProps") {
			inBlockProps = true
		}
		if inBlockProps && strings.HasPrefix(trimmed, "}") {
			inBlockProps = false
		}
		if !strings.Contains(trimmed, `["props"]`) || inBlockProps {
			continue
		}
		if strings.Contains(trimmed, ".(map[string]any)") {
			t.Errorf("canvas.go:%d: direct type assertion on props field found (should use blockProps):\n\t%s", i+1, trimmed)
		}
	}
}
