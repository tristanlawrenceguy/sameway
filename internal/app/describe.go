package app

import (
	"fmt"
	"sort"
	"strings"
)

// Parts names the sections of a Description that can be read on their own.
var Parts = []string{"types", "components", "arrangements", "tools", "routes", "llm", "index", "full"}

// Part is one section of the description, or one named item in a section,
// so an agent reads what it needs without the whole document: the fields of
// one type before creating a record, or the routes alone. Every surface that
// serves the description (HTTP, MCP, the command line) cuts it here, so a
// part means the same thing everywhere.
//
// With nothing asked it is the index, a few kilobytes; "full" is the whole
// description, and a name without a part is looked for in every part.
// Components come compact (the props a writer gives and one example)
// unless full is asked, as ?full=1 does over HTTP, and the list of types
// without each one's JSON Schema, which a type asked for by name has.
func (d Description) Part(part, name string) (any, error) { return d.part(part, name, false) }

// FullPart is Part with components whole, manifest and all.
func (d Description) FullPart(part, name string) (any, error) { return d.part(part, name, true) }

func (d Description) part(part, name string, full bool) (any, error) {
	switch {
	case part == "" && name == "" && full, part == "full":
		return d, nil
	case part == "" && name == "", part == "index":
		return d.Index(), nil
	case part == "":
		for _, p := range []string{"components", "types", "tools", "routes", "arrangements"} {
			if v, err := d.part(p, name, full); err == nil {
				return v, nil
			}
		}
		return nil, fmt.Errorf("describe has no part, component, type, tool, route or arrangement named %q; the parts are %s, and the index (GET /api/describe, or describe with no arguments) names the rest", name, strings.Join(Parts, ", "))
	}
	if v, ok := d.whole(part, full); ok && name == "" {
		return v, nil
	}
	found, items, ok := d.named(part, name, full)
	if !ok {
		return nil, fmt.Errorf("describe has no part %q; the parts are %s", part, strings.Join(Parts, ", "))
	}
	if found == nil {
		sort.Strings(items)
		return nil, fmt.Errorf("describe has no %s named %q; the names are %s", strings.TrimSuffix(part, "s"), name, strings.Join(items, ", "))
	}
	return found, nil
}

// whole is a part with no name asked for: all of it, the types without
// their schemas and the components as summaries unless full.
func (d Description) whole(part string, full bool) (any, bool) {
	switch part {
	case "llm":
		return d.LLM, true
	case "routes":
		return d.Routes, true
	case "arrangements":
		return d.Arrangements, true
	case "tools":
		return d.Tools, true
	case "types":
		if full {
			return d.Types, true
		}
		list := make([]DescribedType, len(d.Types))
		for i, t := range d.Types {
			t.Schema = nil
			list[i] = t
		}
		return list, true
	case "components":
		if full {
			return d.Components, true
		}
		var list []ComponentSummary
		for _, c := range d.Components {
			list = append(list, ComponentSummary{c.Name, c.Description, c.Use})
		}
		return list, true
	}
	return nil, false
}

// named is the one thing of a part called name, nil when there is none,
// with the names the part does have; ok is false for a part there is not.
func (d Description) named(part, name string, full bool) (found any, items []string, ok bool) {
	switch part {
	case "llm":
	case "routes":
		for k, v := range d.Routes {
			items = append(items, k)
			if k == name {
				found = v
			}
		}
	case "types":
		for _, t := range d.Types {
			items = append(items, t.Name)
			if t.Name == name {
				found = t
			}
		}
	case "components":
		for _, c := range d.Components {
			items = append(items, c.Name)
			if c.Name == name && full {
				found = c
			} else if c.Name == name {
				found = c.Compact()
			}
		}
	case "arrangements":
		for _, a := range d.Arrangements {
			items = append(items, a.Name)
			if a.Name == name {
				found = a
			}
		}
	case "tools":
		for _, t := range d.Tools {
			items = append(items, t.Name)
			if t.Name == name {
				found = t
			}
		}
	default:
		return nil, nil, false
	}
	return found, items, true
}
