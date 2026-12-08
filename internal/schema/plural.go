package schema

import (
	"strconv"
	"strings"
)

// irregular plurals English does not form by rule.
var irregular = map[string]string{"person": "people", "child": "children", "mouse": "mice", "man": "men", "woman": "women"}

// Words is a content type's name as a person reads it: a name is stored
// with underscores (test_type) and said with spaces (test type). Every
// place a type is named to people, in a button, a heading, a crumb or a
// log line, says it through this or through Plural, which uses it.
func Words(name string) string {
	return strings.ReplaceAll(name, "_", " ")
}

// DisplayName is the same as Words but with each word capitalised, for
// activity entries where a type name appears to people: test_type → Test
// Type, meeting notes template → Meeting Notes Template. Use this only
// where a type identifier sits in an activity entry's detail field.
func DisplayName(name string) string {
	words := strings.Split(strings.ReplaceAll(name, "_", " "), " ")
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(string(w[0])) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

// Plural is the plural of a content type's name, for headings, navigation
// and sentences: activity, activities; box, boxes; person, people;
// test_type, test types. A name that already ends in s is taken to be
// plural already (news, series).
func Plural(name string) string {
	name = Words(name)
	if p, ok := irregular[name]; ok {
		return p
	}
	switch {
	case name == "" || strings.HasSuffix(name, "s"):
		return name
	case strings.HasSuffix(name, "x"), strings.HasSuffix(name, "z"):
		return name + "es"
	case strings.HasSuffix(name, "ch"), strings.HasSuffix(name, "sh"):
		return name + "es"
	case strings.HasSuffix(name, "y") && len(name) >= 2 && !strings.ContainsRune("aeiou", rune(name[len(name)-2])):
		return name[:len(name)-1] + "ies"
	}
	return name + "s"
}

// Count is how many of a type there are, in words: 1 task, 3 tasks, 0
// tasks, 2 people. Every count of records said to a person or an agent
// goes through it, so none says "1 tasks" or "2 persons".
func Count(n int, name string) string {
	if n == 1 {
		return "1 " + Words(name)
	}
	return strconv.Itoa(n) + " " + Plural(name)
}

// Noun is a type's name for a count of it, without the count: change for
// 1, changes for 2, as Count says them, for where the number is shown on
// its own.
func Noun(n int, name string) string {
	if n == 1 {
		return Words(name)
	}
	return Plural(name)
}

// Singular returns name as a person reads one of it: Words(t.Name) when no
// label is set, t.Label otherwise. A caller that only has a raw type name
// calls this directly; a caller with a *Type can use DisplayLabel(false).
func Singular(name string) string {
	return Words(name)
}

// DisplayLabel returns the human-readable label for a type. When plural is
// true it returns the plural form (like NavLabel); when false the singular.
// It always uses t.Label when set, falling back to Plural(Words(t.Name)) or
// Words(t.Name) respectively. For custom labels in plural form, appends "s"
// unless the label already ends with a common plural suffix.
func (t *Type) DisplayLabel(plural bool) string {
	if t.Label != "" {
		if plural {
			return pluralizeLabel(t.Label)
		}
		return t.Label
	}
	if plural {
		return Plural(Words(t.Name))
	}
	return Words(t.Name)
}

// pluralizeLabel adds an 's' to a custom label when it needs to be plural,
// leaving labels that already look plural unchanged. A last word ending in
// s, x, z, ch or sh is taken to be plural already (notes, boxes, series).
func pluralizeLabel(label string) string {
	words := strings.Fields(strings.ToLower(label))
	if len(words) == 0 {
		return label + "s"
	}
	last := words[len(words)-1]
	if strings.HasSuffix(last, "s") || strings.HasSuffix(last, "x") ||
		strings.HasSuffix(last, "z") || strings.HasSuffix(last, "ch") ||
		strings.HasSuffix(last, "sh") {
		return label // already looks plural
	}
	return label + "s"
}

// DisplayNoun is like Noun but uses the type's custom label when set.
func (t *Type) DisplayNoun(n int) string {
	if t.Label != "" {
		return t.Label // labels are uncountable: "Updated Label", not "Updated Labels" for 1
	}
	return Noun(n, t.Name)
}
