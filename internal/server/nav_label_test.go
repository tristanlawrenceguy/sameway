package server_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/app"
	"github.com/tristanlawrenceguy/sameway/internal/server"
	"github.com/tristanlawrenceguy/sameway/internal/testkit"
)

// NavCallsNavLabelNotPlural checks that navList in nav_nest.go calls
// t.NavLabel() instead of schema.Plural(t.Name), so navigation links
// can show human-readable labels when a type has one. This pins
// acceptance item 1: nav_nest.go calls t.NavLabel().
func TestNavCallsNavLabelNotPlural(t *testing.T) {
	t.Parallel()

	navNest, err := os.ReadFile("nav_nest.go")
	if err != nil {
		t.Fatalf("read nav_nest.go: %v", err)
	}

	source := string(navNest)

	// The old call must not be present in the navList function.
	if strings.Contains(source, "schema.Plural(t.Name)") {
		// Check that it's specifically in the navList link assignment.
		if idx := strings.Index(source, "func (s *Server) navList("); idx >= 0 {
			body := source[idx:]
			if endIdx := strings.Index(body, "\n}\n"); endIdx > 0 {
				body = body[:endIdx]
			}
			if strings.Contains(body, "schema.Plural(t.Name)") {
				t.Errorf("navList uses schema.Plural(t.Name) instead of t.NavLabel()\nsource:\n%s", body)
			}
		} else {
			t.Error("nav_nest.go should not contain schema.Plural(t.Name) in navList")
		}
	}

	// The new call must be present.
	if !strings.Contains(source, "t.NavLabel()") {
		t.Errorf("nav_nest.go should call t.NavLabel() for navigation link labels\nsource:\n%s", source)
	}
}

// NavShowsCustomLabelWhenSet creates a workspace with a type that has a label
// field and checks the main navigation renders that custom label instead of
// the pluralised key. This pins acceptance item 1: t.NavLabel() is wired into
// the sidebar so custom labels appear.
func TestNavShowsCustomLabelWhenSet(t *testing.T) {
	t.Parallel()

	// Build a workspace dir from the starter, then add a type with label.
	tmpDir := t.TempDir()
	starterDir := testkit.Starter(t)

	if err := copyDir(starterDir, tmpDir); err != nil {
		t.Fatal(err)
	}

	schemaDir := filepath.Join(tmpDir, "schema")
	os.MkdirAll(schemaDir, 0o755)

	typeYAML := `name: meeting_notes_template
description: Meeting notes templates.
fields:
  title:
    type: string
label: Templates
`
	if err := os.WriteFile(filepath.Join(schemaDir, "meeting_notes_template.yaml"), []byte(typeYAML), 0o644); err != nil {
		t.Fatal(err)
	}

	a, err := app.Open(tmpDir, app.Options{MemoryDB: true})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	h := server.New(a)

	// Create a record so the type shows in navigation.
	postJSON(t, h, "POST", "/api/meeting_notes_template", map[string]any{
		"title": "First template",
	})

	body := get(t, h, "/").Body.String()
	nav := mainNav(t, body)

	if !strings.Contains(nav, ">Templates<") {
		t.Errorf("nav link should show custom label 'Templates' for meeting_notes_template, got:\n%s", nav)
	}

	// The raw pluralised key must not appear as a nav label.
	if strings.Contains(nav, ">meeting notes templates<") ||
		strings.Contains(nav, ">Meeting Notes Templates<") {
		t.Errorf("nav should not show the raw type key; custom label 'Templates' is expected:\n%s", nav)
	}
}

// copyDir copies the folder from into to, which exists.
func copyDir(from, to string) error {
	return filepath.WalkDir(from, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		target := filepath.Join(to, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
