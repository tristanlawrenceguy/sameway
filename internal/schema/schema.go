// Package schema loads content type definitions from a workspace.
//
// A content type is one YAML file in workspace/schema/. It is the single
// contract from which the store, the CLI, the JSON API, the HTML views, and
// later the MCP tools are generated.
package schema

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// FieldTypes lists every supported field type, in documentation order.
var FieldTypes = []string{"string", "text", "markdown", "int", "float", "bool", "enum", "list", "json", "datetime", "repeat", "ref"}

var nameRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

// Field describes one field of a content type.
type Field struct {
	Name string `yaml:"-" json:"name"`
	// Label is what a form calls this field, when the field name alone
	// would read as jargon. Falls back to the name.
	Label       string   `yaml:"label,omitempty" json:"label,omitempty"`
	Type        string   `yaml:"type" json:"type"`
	Description string   `yaml:"description,omitempty" json:"description,omitempty"`
	Required    bool     `yaml:"required,omitempty" json:"required,omitempty"`
	Default     any      `yaml:"default,omitempty" json:"default,omitempty"`
	Values      []string `yaml:"values,omitempty" json:"values,omitempty"`
	// Labels names an enum's values in a person's words, where the value
	// itself is a word for the machine: reach is "At least the target".
	// A value without one is shown as itself, made readable (ValueLabel).
	Labels map[string]string `yaml:"labels,omitempty" json:"labels,omitempty"`
	Of     string            `yaml:"of,omitempty" json:"of,omitempty"`
	// To is the content type a ref field points at: the field holds one
	// record's id, and the page shows that record's title as a link.
	To string `yaml:"to,omitempty" json:"to,omitempty"`
	// Listed is a ref whose records the page of the record it points at
	// lists, under its own heading: a task's project, so a project's page
	// lists its tasks. Any other ref is a connection opened when asked.
	Listed    bool `yaml:"listed,omitempty" json:"listed,omitempty"`
	MaxLength int  `yaml:"maxLength,omitempty" json:"maxLength,omitempty"`
	// Multiline asks forms to give this field room: a textarea rather than
	// one line, and one item per line for a list.
	Multiline bool `yaml:"multiline,omitempty" json:"multiline,omitempty"`
	// ReadOnly is a field the system keeps, such as where a file is
	// stored or whether a command was accepted: shown, never offered to
	// a person to change by hand. The assistant and the API still set it.
	ReadOnly bool `yaml:"readonly,omitempty" json:"readonly,omitempty"`
	// Hidden is a field taken off the pages without losing what it holds:
	// what a person asked for instead of deleting it. The assistant no
	// longer fills it in; showing it again brings everything back.
	Hidden bool `yaml:"hidden,omitempty" json:"hidden,omitempty"`
}

// Type is one content type.
type Type struct {
	Name        string  `yaml:"name" json:"name"`
	Description string  `yaml:"description,omitempty" json:"description,omitempty"`
	Fields      []Field `yaml:"-" json:"fields"`
	// Title names the field used as a record's display title. Defaults to
	// the first string field.
	Title string `yaml:"title,omitempty" json:"title,omitempty"`
	// Label is a human-readable name for this type, used in navigation and
	// headings where a person reads it. When set, it overrides the
	// auto-generated label (the plural of Words(t.Name)).
	Label string `yaml:"label,omitempty" json:"label,omitempty"`
	// Internal types are used by the system (chat messages, canvas blocks)
	// and are hidden from the main navigation.
	Internal bool `yaml:"internal,omitempty" json:"internal,omitempty"`
	// Provided types come with the system for people to use, such as
	// actions: a workspace that predates one gets it, like an internal type,
	// but it is shown and edited like any other.
	Provided bool `yaml:"provided,omitempty" json:"provided,omitempty"`
	// Hidden is a type taken off the pages and the assistant's hands,
	// its records kept, until it is shown again.
	Hidden bool `yaml:"hidden,omitempty" json:"hidden,omitempty"`
	// Kept is a kind Sameway alone writes, from what really happened, such
	// as payments, which only a press of the owner's makes and only Stripe
	// marks paid: no person, assistant, API call or request makes, changes
	// or removes one (records/writes.go). KeptBy says how one is made.
	Kept   bool   `yaml:"kept,omitempty" json:"kept,omitempty"`
	KeptBy string `yaml:"kept_by,omitempty" json:"kept_by,omitempty"`
	// Owners marks what is the owner's alone wherever it is read: every
	// chat, the assistant's questions and the log of what was done and
	// said. Someone let in reads none of it, on a page, over the API, in
	// search or an export, and it is not written to content/.
	Owners bool `yaml:"owners,omitempty" json:"owners,omitempty"`
	// File is the YAML path the type was loaded from, for error messages.
	File string `yaml:"-" json:"-"`
}

// Content says whether a type is the person's own content, as a list, a
// search, an export and the assistant's record tools all mean it: not the
// system's (internal) and not taken off the pages (hidden).
func (t *Type) Content() bool { return !t.Internal && !t.Hidden }

// NavLabel is this type's name as a person reads it in navigation. It returns
// Label if set, otherwise Plural(Words(t.Name)).
func (t *Type) NavLabel() string {
	if t.Label != "" {
		return t.Label
	}
	return Plural(Words(t.Name))
}

// Set is every content type in a workspace, sorted by name.
type Set struct {
	Types  []*Type
	byName map[string]*Type
}

// Load reads every *.yaml file in dir. A missing dir yields an empty set.
func Load(dir string) (*Set, error) {
	return load(os.DirFS(dir), ".", func(name string) string { return filepath.Join(dir, name) })
}

// LoadFile parses and validates one content type file.
func LoadFile(path string) (*Type, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	t, err := Parse(src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	t.File = path
	return t, nil
}

// Parse decodes YAML into a validated Type, preserving field order.
func Parse(src []byte) (*Type, error) {
	var t Type
	if err := yaml.Unmarshal(src, &t); err != nil {
		return nil, err
	}
	var raw struct {
		Fields yaml.Node `yaml:"fields"`
	}
	if err := yaml.Unmarshal(src, &raw); err != nil {
		return nil, err
	}
	if raw.Fields.Kind != 0 && raw.Fields.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("fields must be a mapping of name to definition")
	}
	for i := 0; i+1 < len(raw.Fields.Content); i += 2 {
		var f Field
		if err := raw.Fields.Content[i+1].Decode(&f); err != nil {
			return nil, fmt.Errorf("field %s: %w", raw.Fields.Content[i].Value, err)
		}
		f.Name = raw.Fields.Content[i].Value
		t.Fields = append(t.Fields, f)
	}
	if err := t.validate(); err != nil {
		return nil, err
	}
	return &t, nil
}

func (t *Type) validate() error {
	if !nameRe.MatchString(t.Name) {
		return fmt.Errorf("name %q must be lowercase letters, digits, or underscores", t.Name)
	}
	if len(t.Fields) == 0 {
		return fmt.Errorf("type %s has no fields", t.Name)
	}
	for _, f := range t.Fields {
		if !nameRe.MatchString(f.Name) || f.Name == "id" || strings.HasSuffix(f.Name, "_at") {
			return fmt.Errorf("type %s: field name %q is invalid or reserved", t.Name, f.Name)
		}
		if !contains(FieldTypes, f.Type) {
			return fmt.Errorf("type %s: field %s has unknown type %q (use one of %s)", t.Name, f.Name, f.Type, strings.Join(FieldTypes, ", "))
		}
		if f.Type == "enum" && len(f.Values) == 0 {
			return fmt.Errorf("type %s: enum field %s needs values", t.Name, f.Name)
		}
		for v := range f.Labels {
			if !contains(f.Values, v) {
				return fmt.Errorf("type %s: field %s labels %q, which is not one of its values (%s)", t.Name, f.Name, v, strings.Join(f.Values, ", "))
			}
		}
		if f.Type == "list" && f.Of == "" {
			f.Of = "string"
		}
		if f.Type == "ref" && f.To == "" {
			return fmt.Errorf("type %s: ref field %s needs to: the type it points at", t.Name, f.Name)
		}
		if f.Type == "list" && f.Of == "ref" && f.To == "" {
			return fmt.Errorf("type %s: list field %s of refs needs to: the type its items point at", t.Name, f.Name)
		}
	}
	if t.Title == "" {
		for _, f := range t.Fields {
			if f.Type == "string" {
				t.Title = f.Name
				break
			}
		}
	}
	return nil
}

// Get returns a type by name.
func (s *Set) Get(name string) (*Type, bool) {
	t, ok := s.byName[name]
	return t, ok
}

// Names lists type names in sorted order.
func (s *Set) Names() []string {
	names := make([]string, 0, len(s.Types))
	for _, t := range s.Types {
		names = append(names, t.Name)
	}
	return names
}

// Field returns a field by name.
func (t *Type) Field(name string) (*Field, bool) {
	for i := range t.Fields {
		if t.Fields[i].Name == name {
			return &t.Fields[i], true
		}
	}
	return nil, false
}

// Shown are the fields a page shows: all but the hidden ones.
func (t *Type) Shown() []Field {
	out := make([]Field, 0, len(t.Fields))
	for _, f := range t.Fields {
		if !f.Hidden {
			out = append(out, f)
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// RefTo is the type a field points at, whether it holds one record (ref)
// or several (a list of refs), or "" for a field that points nowhere.
func (f Field) RefTo() string {
	if f.Type == "ref" || f.Type == "list" && f.Of == "ref" {
		return f.To
	}
	return ""
}

// RefList says whether a field holds several records: a list of refs.
func (f Field) RefList() bool { return f.Type == "list" && f.Of == "ref" }
