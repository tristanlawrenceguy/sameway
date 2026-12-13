package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/app"
	"github.com/tristanlawrenceguy/sameway/internal/export"
	"github.com/tristanlawrenceguy/sameway/internal/fold"
	"github.com/tristanlawrenceguy/sameway/internal/query"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/store"
	"github.com/tristanlawrenceguy/sameway/internal/workspace"
)

// setFlags collects repeated --set key=value pairs.
type setFlags []string

func (s *setFlags) String() string     { return strings.Join(*s, ",") }
func (s *setFlags) Set(v string) error { *s = append(*s, v); return nil }

// contentCmd handles `sameway <type> <verb> ...` for every content type.
func (c *ctx) contentCmd(typeName string) error {
	a, t, err := c.contentType(typeName)
	if err != nil {
		return err
	}
	defer a.Close()
	if len(c.args) == 0 {
		return fmt.Errorf("usage: sameway %s list|get|create|update|delete", t.Name)
	}
	verb, rest := c.args[0], c.args[1:]
	fs := flag.NewFlagSet(t.Name+" "+verb, flag.ContinueOnError)
	fs.SetOutput(c.Stderr)
	var sets setFlags
	fs.Var(&sets, "set", "field=value (repeatable)")
	data := fs.String("data", "", "JSON object of fields")
	var wheres setFlags
	fs.Var(&wheres, "where", "condition (repeatable): status=draft, due<+7d, title~garden")
	order := fs.String("order", "", "field to order by, or -field for the largest or newest first")
	limit := fs.Int("limit", 0, "max records")
	format := fs.String("format", "", "list as a file: csv, xlsx, vcf (people) or ics (anything with a date), written to stdout")
	positional, err := parseMixed(fs, rest)
	if err != nil {
		return err
	}
	switch verb {
	case "list":
		recs, err := query.Filter(a.Store, t, wheres, *order, *limit, a.Now())
		if err != nil {
			return err
		}
		if *format != "" {
			f, ok := export.ByExt(t, strings.TrimPrefix(*format, "."))
			if !ok {
				var names []string
				for _, f := range export.For(t) {
					names = append(names, f.Ext)
				}
				return fmt.Errorf("%s cannot be listed as %s; it can be %s", t.Name, *format, schema.Names(names))
			}
			return export.Write(c.Stdout, f, t, recs, func(f schema.Field, id string) string {
				if r, err := a.Store.Get(f.To, id); err == nil {
					if t2, ok := a.Types.Get(f.To); ok {
						if s, _ := r.Fields[t2.Title].(string); s != "" {
							return s
						}
					}
				}
				return id
			}, a.Now().Location())
		}
		c.print(listedOf(a, t, recs), func() {
			if len(recs) == 0 {
				fmt.Fprintf(c.Stdout, "no %s records\n", t.Name)
			}
			for _, r := range recs {
				fmt.Fprintf(c.Stdout, "%s  %s\n", r.ID, summary(r, t.Title))
			}
		})
	case "get":
		if len(positional) != 1 {
			return fmt.Errorf("usage: sameway %s get <id>", t.Name)
		}
		rec, err := a.Store.Get(t.Name, positional[0])
		if err != nil {
			return notFound(err, t.Name, positional[0])
		}
		c.print(viewOf(a, t, rec), func() { printRecord(c, rec) })
	case "create":
		fields, err := fieldsFrom(sets, *data)
		if err != nil {
			return err
		}
		rec, _, err := records.WriteAs(a.Store, cliWho, "created", t.Name, "", fields)
		if err != nil {
			return notFound(err, t.Name, "")
		}
		c.print(rec, func() { fmt.Fprintf(c.Stdout, "created %s %s\n", t.Name, rec.ID) })
		if e := c.seedCanvasHomeEntry(a.Store, t.Name, rec.ID, fields); e != nil {
			return e
		}
	case "update":
		if len(positional) != 1 {
			return fmt.Errorf("usage: sameway %s update <id> --set field=value", t.Name)
		}
		fields, err := fieldsFrom(sets, *data)
		if err != nil {
			return err
		}
		rec, _, err := records.WriteAs(a.Store, cliWho, "updated", t.Name, positional[0], fields)
		if err != nil {
			return notFound(err, t.Name, positional[0])
		}
		c.print(rec, func() { fmt.Fprintf(c.Stdout, "updated %s %s\n", t.Name, rec.ID) })
	case "delete":
		return c.cmdDelete(a.Store, t.Name, positional)
	default:
		return badVerb(verb, t.Name)
	}
	return nil
}

// contentType opens the workspace and finds the type a command names, or
// says what was meant: a command misspelt, or a type.
func (c *ctx) contentType(typeName string) (*app.App, *schema.Type, error) {
	a, err := c.load()
	if err != nil {
		if near := fold.Nearest(typeName, names()); near != "" {
			return nil, nil, misused("%q is not a command. Did you mean sameway %s?", typeName, near)
		}
		if errors.Is(err, workspace.ErrNotFound) {
			return nil, nil, fmt.Errorf("%q is not one of sameway's commands (sameway help lists them), so it is read as a content type, which needs a workspace: %w", typeName, err)
		}
		return nil, nil, err
	}
	if t, ok := a.Types.Get(typeName); ok {
		return a, t, nil
	}
	a.Close()
	if near := fold.Nearest(typeName, append(names(), a.Types.Names()...)); near != "" {
		return nil, nil, misused("%q is not a command or a content type. Did you mean sameway %s?", typeName, near)
	}
	return nil, nil, misused("unknown command or content type %q (types: %s). Run `sameway help`", typeName, strings.Join(a.Types.Names(), ", "))
}

// badVerb says the verb a type's command most likely meant, or all five.
func badVerb(verb, typ string) error {
	if near := fold.Nearest(verb, []string{"list", "get", "create", "update", "delete"}); near != "" {
		return misused("unknown verb %q for %s. Did you mean sameway %s %s?", verb, typ, typ, near)
	}
	return misused("unknown verb %q for %s (use list, get, create, update, delete)", verb, typ)
}

// notFound says which record was not found and how to see those there are.
func notFound(err error, typ, id string) error {
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("%s. sameway %s list says those there are", records.NoRecord(typ, id), typ)
	}
	return err
}

// cliWho is the person at the command line, as the log says it.
var cliWho = records.Who{Actor: "human", Via: records.ThroughCLI}

func fieldsFrom(sets []string, data string) (map[string]any, error) {
	fields := map[string]any{}
	if data != "" {
		if err := json.Unmarshal([]byte(data), &fields); err != nil {
			return nil, errors.New("--data must be a JSON object: " + err.Error())
		}
	}
	for _, kv := range sets {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return nil, fmt.Errorf("--set needs field=value, got %q", kv)
		}
		fields[strings.TrimSpace(k)] = v
	}
	if len(fields) == 0 {
		return nil, errors.New("nothing to save: pass --set field=value or --data '{...}'")
	}
	return fields, nil
}

func summary(r *store.Record, title string) string {
	if title != "" {
		if s, ok := r.Fields[title].(string); ok {
			return strings.SplitN(s, "\n", 2)[0]
		}
	}
	b, _ := json.Marshal(r.Fields)
	return string(b)
}

// cmdDelete handles the delete verb for contentCmd. It requires exactly one positional argument (the record ID).
func (c *ctx) cmdDelete(s *store.Store, typ string, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: sameway %s delete <id>", typ)
	}
	if _, _, err := records.WriteAs(s, cliWho, "deleted", typ, args[0], nil); err != nil {
		return notFound(err, typ, args[0])
	}
	c.print(map[string]any{"deleted": args[0]}, func() { fmt.Fprintf(c.Stdout, "deleted %s %s\n", typ, args[0]) })
	return nil
}

// seedCanvasHomeEntry creates a link block on Home (canvas="") that points to
// the newly created canvas. It is called only when t.Name == CanvasType and rec.ID
// is non-empty. The block has component "link", actor "system", and a label from
// the canvas name so it appears in Home's list alongside other links.
func (c *ctx) seedCanvasHomeEntry(s *store.Store, typeName, canvasID string, fields map[string]any) error {
	if typeName != records.CanvasType || canvasID == "" {
		return nil
	}
	name := strings.TrimSpace(fmt.Sprintf("%v", fields["name"]))
	if name == "" {
		name = "Untitled"
	}
	_, err := records.ApplyOps(s, records.Op{
		Type: records.BlockType,
		After: map[string]any{
			"component": "link",
			"props":     map[string]any{"href": "/c/" + canvasID, "label": name},
			"canvas":    "",
			"actor":     "system",
		},
	})
	if err != nil {
		return fmt.Errorf("creating home-entry link for canvas: %w", err)
	}
	return nil
}

func printRecord(c *ctx, r *store.Record) {
	fmt.Fprintf(c.Stdout, "id: %s\ncreated: %s\nupdated: %s\n", r.ID, r.CreatedAt.Format("2006-01-02 15:04:05"), r.UpdatedAt.Format("2006-01-02 15:04:05"))
	for k, v := range r.Fields {
		fmt.Fprintf(c.Stdout, "%s: %v\n", k, v)
	}
}
