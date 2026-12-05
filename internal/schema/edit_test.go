package schema

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// TestTypeYAMLIncludesLabel serializes a type with its Label set and checks
// that the YAML output contains the label key. Covers acceptance item 1:
// TypeYAML includes a Label field with yaml:"label,omitempty".
func TestTypeYAMLIncludesLabel(t *testing.T) {
	t.Parallel()

	typ := &Type{
		Name:        "note",
		Label:       "Notes",
		Title:       "title",
		Description: "A type for notes",
	}
	out, err := TypeYAML(typ)
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	if src == "" {
		t.Fatal("TypeYAML returned empty output")
	}

	var parsed struct {
		Name        string `yaml:"name"`
		Label       string `yaml:"label,omitempty"`
		Description string `yaml:"description,omitempty"`
		Title       string `yaml:"title,omitempty"`
	}
	if err := yaml.Unmarshal(out, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Label != "Notes" {
		t.Errorf("TypeYAML label = %q, want %q", parsed.Label, "Notes")
	}
	if parsed.Name != "note" {
		t.Errorf("TypeYAML name = %q, want %q", parsed.Name, "note")
	}
	if parsed.Description != "A type for notes" {
		t.Errorf("TypeYAML description = %q, want %q", parsed.Description, "A type for notes")
	}
	if parsed.Title != "title" {
		t.Errorf("TypeYAML title = %q, want %q", parsed.Title, "title")
	}

	// Verify the label key is literally present in the YAML text.
	for _, line := range []string{"label: Notes", "name: note"} {
		if !strings.Contains(src, line) {
			t.Errorf("YAML output missing %q; got:\n%s", line, src)
		}
	}
}

// TestTypeYAMLLabelRoundTrip serializes a type with TypeYAML then parses the
// result back through Parse; the label must survive the full memory → YAML →
// memory round-trip. This is the regression guard for backlog item 1213:
// labels were lost on disk because TypeYAML omitted them from serialization.
func TestTypeYAMLLabelRoundTrip(t *testing.T) {
	t.Parallel()

	orig := &Type{
		Name:        "habit",
		Label:       "Habit tracker",
		Title:       "aim",
		Description: "A daily habit to track",
		Fields:      []Field{{Name: "aim", Type: "string"}},
	}
	yamlOut, err := TypeYAML(orig)
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := Parse(yamlOut)
	if err != nil {
		t.Fatalf("Parse(TypeYAML(...)) failed: %v\noutput:\n%s", err, yamlOut)
	}
	if parsed.Label != "Habit tracker" {
		t.Errorf("round-trip label = %q, want %q", parsed.Label, "Habit tracker")
	}
	if parsed.Name != "habit" {
		t.Errorf("round-trip name = %q, want %q", parsed.Name, "habit")
	}
	if parsed.Title != "aim" {
		t.Errorf("round-trip title = %q, want %q", parsed.Title, "aim")
	}
	if parsed.Description != "A daily habit to track" {
		t.Errorf("round-trip description = %q, want %q", parsed.Description, "A daily habit to track")
	}
}

// TestTypeYAMLOmitsEmptyLabel verifies that when a type has no Label set, the
// YAML output does not include an empty label key (omitempty). This keeps
// generated files clean and matches the yaml tag on the struct.
func TestTypeYAMLLabelOmittedWhenEmpty(t *testing.T) {
	t.Parallel()

	typ := &Type{
		Name:  "task",
		Title: "title",
	}
	out, err := TypeYAML(typ)
	if err != nil {
		t.Fatal(err)
	}
	src := string(out)
	if strings.Contains(src, "label:") {
		t.Errorf("TypeYAML with empty Label should omit label key; got:\n%s", src)
	}
}

// TestSetTypeStringYAMLLabel adds a label to an existing type YAML and checks
// the result contains the label key. This is used by App.SetLabel which calls
// SetTypeStringYAML before TypeYAML writes the file.
func TestSetTypeStringYAMLLabel(t *testing.T) {
	t.Parallel()

	src := []byte(`name: note
fields:
  title: {type: string}
`)
	out, err := SetTypeStringYAML(src, "label", "Notes")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "label: Notes") {
		t.Errorf("SetTypeStringYAML(label) missing from output:\n%s", out)
	}

	// Parse it back to verify round-trip.
	parsed, err := Parse(out)
	if err != nil {
		t.Fatalf("Parse(SetTypeStringYAML(...)) failed: %v\noutput:\n%s", err, out)
	}
	if parsed.Label != "Notes" {
		t.Errorf("SetTypeStringYAML round-trip label = %q, want %q", parsed.Label, "Notes")
	}
}
