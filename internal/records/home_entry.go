package records

import (
	"fmt"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/relate"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// SeedHomeEntry creates a link block on Home (canvas="") that points to the
// newly created record. The block has component "link", actor "system", and a
// label from the record's title or name field so it appears in Home's list
// alongside other links. It is called after any content type is created via
// CLI, API, or chat (project, canvas).
func SeedHomeEntry(st *store.Store, typeName string, id string, fields map[string]any) error {
	if id == "" {
		return nil
	}
	switch typeName {
	case CanvasType:
	default:
		if typeName != "project" {
			return nil
		}
	}

	var label string
	titleField := "title"
	if typeName == CanvasType {
		titleField = "name"
	}
	if s, ok := fields[titleField].(string); ok {
		label = strings.TrimSpace(s)
	}
	if label == "" {
		label = "Untitled"
	}

	// If there are other records of the same type with the same title,
	// add a disambiguating suffix so every link on Home has a unique name.
	if dupes := countByTitle(st, typeName, label); dupes > 1 {
		label = label + " (" + id[:4] + ")"
	}

	var href string
	if typeName == CanvasType {
		href = CanvasPath(id)
	} else {
		href = relate.Page(typeName, id)
	}
	_, err := ApplyOps(st, Op{
		Type: BlockType,
		After: map[string]any{
			"component": "link",
			"props":     map[string]any{"href": href, "label": label},
			"canvas":    "",
			"actor":     "system",
		},
	})
	if err != nil {
		return fmt.Errorf("creating home-entry link for %s: %w", typeName, err)
	}
	return nil
}

// countByTitle returns how many records of the given type have the given title.
func countByTitle(st *store.Store, typeName, title string) int {
	recs, _ := st.List(typeName, store.ListOptions{})
	n := 0
	for _, r := range recs {
		if s, ok := r.Fields[titleFieldFor(typeName)].(string); ok && strings.TrimSpace(s) == title {
			n++
		}
	}
	return n
}

func titleFieldFor(typeName string) string {
	if typeName == CanvasType {
		return "name"
	}
	return "title"
}
