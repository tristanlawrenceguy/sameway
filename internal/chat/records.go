package chat

import (
	"fmt"
	"github.com/tristanlawrenceguy/sameway/internal/jsontext"
	"os"
	"path/filepath"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/atlogin"
	"github.com/tristanlawrenceguy/sameway/internal/ingest"
	"github.com/tristanlawrenceguy/sameway/internal/llm"
	"github.com/tristanlawrenceguy/sameway/internal/query"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/search"
	"github.com/tristanlawrenceguy/sameway/internal/when"
)

// Records are the person's content: the notes, the tasks, whatever the
// workspace's schema declares. The canvas tools place components; these
// tools make and change the things a person then finds on /t/<type>. They
// are generated from the schema, so a workspace that adds a content type
// gives the assistant the tool for it without a line of code.

// typeArg is an op's content type, offered as the ones the workspace has
// now (typed).
var typeArg = map[string]any{"type": "string", "description": "A content type, as the prompt lists it."}

// typed offers a record op where the workspace has something to write to.
func typed(s *Service, t *llm.Tool) bool {
	names := s.typeNames()
	if len(names) == 0 {
		return false
	}
	withProp(t, "type", map[string]any{"type": "string", "enum": names, "description": typeArg["description"]})
	return true
}

// makeTyped offers create_record. What someone who may not make records
// makes is a request (requests.go), which may be of any kind that is not
// the owner's alone, so they are offered all of those, not only the ones
// they read: a visitor to a page of notes can still ask for a visit.
func makeTyped(s *Service, t *llm.Tool) bool {
	if s.mayUse("create_record") {
		return typed(s, t)
	}
	names := s.requestTypeNames() // request_fits.go
	if len(names) == 0 {
		return false
	}
	withProp(t, "type", map[string]any{"type": "string", "enum": names, "description": "A content type: what they ask for is put to the owner as a request, of the kind it is"})
	return true
}

var recordOps = []Op{
	{Title: "Bring records in from a file",
		Access: ForOwner,
		Doing:  func(a callArgs) string { return "Importing " + or(schema.Plural(a.Type), "records") + " from a file" },
		Run: func(s *Service, a toolArgs, call llm.ToolCall) toolResult {
			return s.importRecords(a.Type, a.File, a.Mapping)
		},
		Tool: llm.Tool{Name: "import_records", Description: "Make records from a file the person added: a CSV with a header row, a vCard (.vcf) or a mailbox (.mbox). Columns are matched to fields by name; an email, phone or name column links each row to its person, made when new. Returns how many were made.",
			Schema: obj(map[string]any{
				"type":    typeArg,
				"file":    map[string]any{"type": "string", "description": "The file record's id, from the message it came with or find_records on file."},
				"mapping": map[string]any{"type": "object", "description": "{column: field}; left out, matched by name.", "additionalProperties": map[string]any{"type": "string"}},
			}, "type", "file")}, Offered: typed},
	createRecordOp, // record_ops.go
	formerly("create_records", createRecordOp),
	formerly("update_records", updateRecordOp),
	updateRecordOp, // record_ops.go
	deleteRecordOp, // delete_record.go
	{Title: "Find records", Traits: Traits{ReadOnly: true, Idempotent: true},
		Access: ForViewers,
		Core:   true,
		Doing:  func(a callArgs) string { return "Looking up your " + or(schema.Plural(a.Type), "records") },
		Run: func(s *Service, a toolArgs, call llm.ToolCall) toolResult {
			return s.findRecords(a.Type, a.Query, a.Where, a.Order, a.Limit)
		},
		Tool: llm.Tool{Name: "find_records", Description: "List a type's records with their ids: all, those whose title or words hold every word of query, or those where matches.",
			Schema: obj(map[string]any{
				"type":  typeArg,
				"query": map[string]any{"type": "string", "description": "Words to hold, in any order."},
				"where": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Conditions that must all hold. " + query.Grammar},
				"order": map[string]any{"type": "string", "description": "A field, or -field for largest or newest first. Newest first when left out."},
				"limit": map[string]any{"type": "integer", "description": "Defaults to 10."},
			}, "type")}, Offered: typed},
	{Title: "Read a record", Traits: Traits{ReadOnly: true, Idempotent: true},
		Access: ForViewers,
		Core:   true,
		Doing:  func(a callArgs) string { return "Reading" + or(an(schema.Words(a.Type)), " a record") },
		Run:    func(s *Service, a toolArgs, call llm.ToolCall) toolResult { return s.getRecord(a.Type, a.ID) },
		Tool: llm.Tool{Name: "get_record", Description: "Read one record in full, by id: a note's body, a file's text. Use it before answering from what a record says. Its related is everything it is joined to (what points at it, what shares its parent or its day), each with a count and the where that lists them; to show the person one, link /t/<type>/<id>?show=<key>.",
			Schema: obj(map[string]any{
				"type": typeArg,
				"id":   map[string]any{"type": "string", "description": "From find_records, or a page's /t/<type>/<id>."},
			}, "type", "id")}, Offered: typed},
}

func (s *Service) createRecord(typeName string, fields map[string]any) toolResult {
	t, err := s.contentType(typeName)
	if err != nil {
		return fail("%v", err)
	}
	if fields == nil {
		fields = map[string]any{}
	}
	// A file made here with no words has no file in it: a name and a
	// link in its description, which reads as the thing kept.
	if text, _ := fields["text"].(string); t.Name == records.FileType && strings.TrimSpace(text) == "" {
		return fail("Nothing was made: a file needs the file itself. keep_link keeps the one at a web address (ask more_tools for keep_link); one on their computer the person adds on /t/file. Words alone are a note.")
	}
	rec, c, err := records.Write(s.Store, "created", t.Name, "", fields)
	if err != nil {
		return fail("Nothing was saved: %s Call create_record again with that fixed.", fieldHelp(err, t)) // field_help.go
	}
	records.SeedHomeEntry(s.Store, t.Name, rec.ID, fields)
	text := fmt.Sprintf("created %s %s: %q. The person can open it at /t/%s/%s.", t.Name, rec.ID, c.Detail, t.Name, rec.ID)
	text += s.datesSaid(t, fields, rec, false) // dates_said.go; the rest is the change's notes (notice.go)
	if t.Name == "reminder" && atlogin.Path() != "" && !atlogin.On() {
		text += " Reminders ring only while Sameway is open, and it does not open when this computer starts; if this one matters, tell the person that Open Sameway when I sign in, on Workspaces, keeps it ringing."
	}
	if t.Name == records.EventType && s.hasTypes(records.ReminderType, records.EventType) {
		text += fmt.Sprintf(" If the person wants this meeting recorded, call the record_meeting tool yourself now with event %s (how app when Teams, Zoom or Meet records it): it sets up the reminder that opens the page ready to record. The tools are yours; never tell the person to use them.", rec.ID)
	}
	return toolResult{text: text, change: &c}
}

func (s *Service) updateRecord(typeName, id string, fields map[string]any, version string) toolResult {
	t, err := s.contentType(typeName)
	if err != nil {
		return fail("%v", err)
	}
	if len(fields) == 0 {
		return fail("nothing to change: pass the fields to change and their new values")
	}
	was, err := s.Store.Get(t.Name, id)
	if err != nil {
		return fail("%s. Use find_records to get the id", records.NoRecord(t.Name, id))
	}
	if r, ok := s.whichOne(t, was); !ok { // which_one.go
		return r
	}
	if version != "" && !records.SameVersion(was, version) {
		now, _ := jsontext.Marshal(was.Fields)
		return fail("%s %s has changed since version %s, so nothing was written. As it is now (version %s): %s. Make your change to this and send it with the new version", t.Name, id, version, records.Version(was), now)
	}
	rec, c, err := records.Write(s.Store, "updated", t.Name, id, fields)
	if err != nil {
		return fail("Nothing was saved: %s Call update_record again with that fixed.", fieldHelp(err, t))
	}
	title := c.Detail
	// Finished, a thing that repeats is due again at once; say so, or the
	// assistant reads its own tick as undone.
	again := ""
	if repeat, day, ok := t.Repeats(); ok && t.Advanced(fields, rec.Fields) {
		again = fmt.Sprintf(" It repeats (%s), so it is not finished but due again at %v.", when.RepeatText(fmt.Sprint(rec.Fields[repeat])), rec.Fields[day])
	}
	return toolResult{
		text:   fmt.Sprintf("updated %s %s: %q, at /t/%s/%s.%s", t.Name, rec.ID, title, t.Name, rec.ID, again) + s.datesSaid(t, fields, rec, len(daysOf(t, was, s.Now())) > 0) + timeLost(t, fields, was, rec, s.Now().Location()),
		change: &c,
	}
}

func (s *Service) findRecords(typeName, words string, where []string, order string, limit int) toolResult {
	t, err := s.contentType(typeName)
	if err != nil {
		return fail("%v", err)
	}
	if limit <= 0 {
		limit = 10
	}
	recs, err := query.Filter(s.Store, t, where, order, 0, s.Now())
	if err != nil {
		return fail("%v", err)
	}
	words = strings.ToLower(strings.TrimSpace(words))
	days := search.DaysAsked(words, s.Now()) // a day asked for finds what falls on it
	writers := s.Writers()
	var lines []string
	for _, rec := range recs {
		title := records.Title(s.Store, t, rec)
		if words != "" && !holdsAll(title, rec, words) {
			if _, on := search.FallsOn(t, rec, days, s.Now()); !on {
				continue
			}
		}
		line := fmt.Sprintf("%s\t%s\t%s", rec.ID, oneLine(title), writers.Of(t.Name, rec).Words)
		if days := daysOf(t, rec, s.Now()); len(days) > 0 { // days_shown.go
			line += "\t" + strings.Join(days, "; ")
		}
		if start := wordsStart(t, rec); start != "" {
			line += "\t" + start
		}
		lines = append(lines, line)
		if len(lines) == limit {
			break
		}
	}
	if len(lines) == 0 {
		if words == "" && len(where) == 0 {
			return toolResult{text: fmt.Sprintf("there are no %s records yet", t.Name)}
		}
		said := strings.TrimSpace(strings.Join([]string{query.WordsIn(s.Store, t, where, s.Now().Location()), words}, " "))
		if len(where) == 0 {
			if all := s.noneOfKind(t.Name); all != "" { // search_none.go
				return toolResult{text: fmt.Sprintf("no %s has the words %s.", t.Name, said) + all}
			}
		}
		return toolResult{text: fmt.Sprintf("no %s matches %s. Leave out query to list them all and judge by their titles; search finds words in every kind at once.", t.Name, said)}
	}
	// The titles are fenced, each line saying who wrote it; see records/provenance.go.
	matching := ""
	if len(where) > 0 {
		matching = " " + query.WordsIn(s.Store, t, where, s.Now().Location())
	}
	return toolResult{text: fmt.Sprintf("%s records%s, newest first (id, title, written by, its days in this computer's time, and how its words start). Each title was written by the one on its line; %s.\n<<<record text\n%s\nrecord text>>>", t.Name, matching, records.Untrusted, strings.Join(lines, "\n"))}
}

// importRecords makes records of a type from a kept file, through ingest,
// and says how it went. The file is the original the person added.
func (s *Service) importRecords(typeName, fileID string, mapping map[string]any) toolResult {
	t, err := s.contentType(typeName)
	if err != nil {
		return fail("%v", err)
	}
	file, err := s.Store.Get(records.FileType, fileID)
	if err != nil {
		return fail("no file with id %s; the id is on the message the file came with, or find_records on file", fileID)
	}
	stored, _ := file.Fields["path"].(string)
	name, _ := file.Fields["name"].(string)
	if stored == "" || strings.ContainsAny(stored, `/\`) || s.Workdir == "" {
		return fail("the file %s has no original kept to read", fileID)
	}
	data, err := os.ReadFile(filepath.Join(s.Workdir, "files", stored))
	if err != nil {
		return fail("could not read the file: %v", err)
	}
	tb, err := ingest.Read(name, data)
	if err != nil {
		return fail("%v", err)
	}
	m := ingest.Mapping{}
	for col, f := range mapping {
		if field, ok := f.(string); ok {
			m[col] = field
		}
	}
	if len(m) == 0 {
		m = ingest.Guess(t, tb.Columns)
	}
	report := ingest.Import(s.Store, t, tb, m)
	title := fmt.Sprintf("%d %s from %s", report.Made, schema.Plural(t.Name), name)
	return toolResult{
		text:   fmt.Sprintf("%s: %s. The person can see them at /t/%s.", t.Name, report.String(), t.Name),
		change: &records.Change{Action: "imported", Component: t.Name, Detail: title, Href: "/t/" + t.Name, Ops: records.Made(s.Store, t.Name, report.IDs)},
	}
}
