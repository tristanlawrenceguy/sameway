package render_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/design"
	"github.com/tristanlawrenceguy/sameway/internal/render"
)

// TestPaginationHasNoAriaHidden asserts that no pagination output contains an
// aria-hidden element.  Intermediate page numbers must be visible to screen
// readers — finding 1015.
func TestPaginationHasNoAriaHidden(t *testing.T) {
	t.Parallel()
	reg := render.New()
	if err := reg.LoadFS(design.FS, "components", "builtin"); err != nil {
		t.Fatal(err)
	}
	out, err := reg.Render("pagination", map[string]any{
		"href":  "/search?q=fern",
		"page":  6,
		"pages": 12,
	})
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	if strings.Contains(got, `aria-hidden`) {
		t.Errorf("pagination must not hide page numbers from readers; got aria-hidden in output:\n%s", got)
	}
}

// TestPaginationMiddleExampleHasNoAriaHidden reads the checked-in middle.html
// golden file and asserts it does not contain aria-hidden.  After the fix,
// UPDATE_GOLDEN=1 regenerates this file without gap elements; a test that
// checks the live render against the file on disk will pass once both are
// updated together.
func TestPaginationMiddleExampleHasNoAriaHidden(t *testing.T) {
	t.Parallel()
	example := readExample(t, "pagination", "examples/middle.html")
	if strings.Contains(example, `aria-hidden`) {
		t.Errorf("middle.html must not contain aria-hidden; intermediate pages are hidden from readers\n%s", example)
	}
}

func readExample(t *testing.T, component, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "design", "components", component, rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return strings.TrimSpace(string(data))
}
