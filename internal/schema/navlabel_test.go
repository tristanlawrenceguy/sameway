package schema

import "testing"

// TestNavLabelReturnsLabelWhenSet checks that NavLabel returns the type's
// Label field exactly as stored, without lowercasing. Covers acceptance item 2:
// NavLabel() returns t.Label when non-empty.
func TestNavLabelReturnsLabelWhenSet(t *testing.T) {
	t.Parallel()
	typ := &Type{Name: "meeting_notes_template", Label: "Templates"}
	if got := typ.NavLabel(); got != "Templates" {
		t.Errorf("NavLabel() with Label set = %q, want %q", got, "Templates")
	}
}

// TestNavLabelReturnsExactCasedLabel checks that NavLabel does not modify the
// casing of a label. Covers acceptance item 2: returns t.Label when non-empty.
func TestNavLabelPreservesLabelCasing(t *testing.T) {
	t.Parallel()
	typ := &Type{Name: "note", Label: "My Notes"}
	if got := typ.NavLabel(); got != "My Notes" {
		t.Errorf("NavLabel() preserves casing = %q, want %q", got, "My Notes")
	}
}

// TestNavLabelFallsBackToPluralWords checks that NavLabel returns the plural
// of Words(t.Name) when Label is empty. Covers acceptance item 2: otherwise
// returns Plural(Words(t.Name)).
func TestNavLabelFallbackEmptyLabel(t *testing.T) {
	t.Parallel()
	typ := &Type{Name: "meeting_notes_template"}
	want := Plural(Words(typ.Name)) // "meeting notes templates"
	if got := typ.NavLabel(); got != want {
		t.Errorf("NavLabel() fallback = %q, want %q", got, want)
	}
}

// TestNavLabelFallbackSimpleName checks that a single-word type name falls back
// to its pluralised form. Covers acceptance item 2: Plural(Words(t.Name)).
func TestNavLabelFallbackSimpleName(t *testing.T) {
	t.Parallel()
	typ := &Type{Name: "note"}
	if got := typ.NavLabel(); got != "notes" {
		t.Errorf("NavLabel() for note = %q, want %q", got, "notes")
	}
}

// TestNavLabelFallbackCompoundName checks that a compound type name (underscores)
// falls back to the full pluralised form — all words, not just the last. Covers
// acceptance item 2: Plural(Words(t.Name)), not "only last word".
func TestNavLabelFallbackCompoundName(t *testing.T) {
	t.Parallel()
	typ := &Type{Name: "meeting_notes_template"}
	want := Plural(Words(typ.Name)) // "meeting notes templates"
	if got := typ.NavLabel(); got != want {
		t.Errorf("NavLabel() for meeting_notes_template = %q, want %q (full form, not only last word)", got, want)
	}
}

// TestLabelParsedFromYAML checks that the Label field is read from a schema's
// yaml file. Covers acceptance item 1: Type.Label with yaml tag label.
func TestLabelParsedFromYAML(t *testing.T) {
	t.Parallel()
	src := `name: note
label: My Notes
fields:
  title: {type: string}
`
	typ, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if typ.Label != "My Notes" {
		t.Errorf("Label from YAML = %q, want %q", typ.Label, "My Notes")
	}
}
