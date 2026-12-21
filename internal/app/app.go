// Package app wires a workspace, its schema, store, components, and chat
// into one object shared by the CLI and the HTTP server.
package app

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/automate"
	"github.com/tristanlawrenceguy/sameway/internal/blocks"
	"github.com/tristanlawrenceguy/sameway/internal/chat"
	"github.com/tristanlawrenceguy/sameway/internal/content"
	"github.com/tristanlawrenceguy/sameway/internal/llm"
	"github.com/tristanlawrenceguy/sameway/internal/notify"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/render"
	"github.com/tristanlawrenceguy/sameway/internal/runner"
	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/store"
	"github.com/tristanlawrenceguy/sameway/internal/update"
	"github.com/tristanlawrenceguy/sameway/internal/workspace"
)

// App is a loaded workspace ready to serve.
type App struct {
	Workspace *workspace.Workspace
	Types     *schema.Set
	Store     *store.Store
	Registry  *render.Registry
	// Mirror keeps content/ as the portable form of every record.
	Mirror content.Mirror
	Chat   *chat.Service
	// Automate runs the person's actions. See internal/automate.
	Automate *automate.Service
	// Records are the workspace's records as every way in keeps them: the
	// same Book the chat is built on. See internal/records.
	Records *records.Book
	// Blocks is what a block is worked out from, for the pages, the
	// assistant and MCP alike. See internal/blocks.
	Blocks *blocks.Workspace
	// Jobs is the work done in the background while the workspace is
	// served, on this app's clock. See internal/runner.
	Jobs *runner.Runner

	schemaSeen schemaWatch // what schema/ held when last read; see reload.go
	opts       Options     // what it was opened with; options.go
	devices    deviceLink  // the home's broker, while served; devices.go
}

// Open opens the workspace at dir, as o says (options.go).
func Open(dir string, o Options) (*App, error) {
	ws, err := workspace.Load(dir)
	if err != nil {
		return nil, err
	}
	if o.Ntfy == "" {
		o.Ntfy = notify.NtfyServer
	}
	if o.LocalModels == nil {
		o.LocalModels = llm.DefaultCandidates
	}
	if o.Machine != (workspace.Machine{}) {
		ws.Machine = o.Machine
	}
	types, err := loadTypes(ws.SchemaDir())
	if err != nil {
		return nil, err
	}
	dbPath := ws.DBPath()
	if o.MemoryDB {
		dbPath = ":memory:"
	}
	st, err := store.Open(dbPath, types)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", dbPath, err)
	}
	reg, err := NewRegistry(ws.ComponentsDir())
	if err != nil {
		st.Close()
		return nil, err
	}
	// The time and the clock face are this app's, said by everything below.
	reg.Hours24 = ws.Hours24
	now := o.clock(ws.Zone) // the person's zone, read each time (workspace.Zone)
	a := &App{Workspace: ws, Types: types, Store: st, Registry: reg,
		Records: &records.Book{Store: st, Setting: ws.Get, Clock: now, Hours24: ws.Hours24},
		Blocks:  &blocks.Workspace{Store: st, Settings: ws, Clock: now}, opts: o}
	// The conversation, its questions and the log are history, not content;
	// everything else is written to content/ as it changes.
	a.Mirror = content.Mirror{Dir: ws.ContentDir(), Types: types, Skip: ownersTypes(types)}
	st.AfterWrite = a.Mirror.Changed
	st.Clock = a.Now // a record is made, and "tomorrow" read, by the app's clock
	a.share()
	records.Resay(st) // the log in today's words; see records/names.go
	a.Chat = &chat.Service{
		Book:         a.Records,
		Blocks:       a.Blocks,
		Registry:     reg,
		HistoryLimit: ws.Config.Chat.HistoryLimit,
		ExtraPrompt:  ws.Config.Chat.SystemPrompt,
		Needs:        ws.Config.UI.Needs,
		Language:     ws.Config.UI.Language,
		Measured:     chat.MeasuresIn(st),
	}
	a.Chat.Provider, a.Chat.ProviderErr = llm.New(a.LLMConfig())
	a.Automate = &automate.Service{Book: a.Records, Chat: a.Chat, Model: func() llm.Provider { return a.Chat.Provider },
		Allow: allowList(ws.Config.Actions.Allow), Workdir: ws.Dir, HTTP: o.HTTP}
	a.Chat.Automate = a.Automate
	a.Records.Switch = a.switchDevice
	a.Records.SetSetting = func(key, value string) error {
		if err := ws.Set(key, value); err != nil {
			return err
		}
		a.travel(key) // share.go: the person's, so the other copies' too
		a.Chat.Needs, a.Chat.Language = ws.Config.UI.Needs, ws.Config.UI.Language
		if key == "actions.allow" {
			a.Automate.Allow = allowList(ws.Config.Actions.Allow)
		}
		a.settingChanged(key) // devices.go: a new model or broker is used at once
		return nil
	}
	a.Chat.AddField, a.Chat.AddType, a.Chat.Reshape = a.AddField, a.AddType, a
	// Keeping the program current is the program's own business, not the
	// workspace's: the updater needs nothing from here.
	a.Chat.Update, a.Chat.Workdir, a.Chat.Ollama = update.Updater{}.Run, ws.Dir, o.Ollama
	a.Jobs = runner.New(runner.Clock{Now: a.Now, After: o.After})
	return a, nil
}

// switchDevice turns a device on or off through the hub, so one switched
// is undone by switching it back.
func (a *App) switchDevice(id string, on bool) (*records.Change, error) {
	_, c, err := a.Automate.SwitchDevice(id, on)
	return c, err
}

// Close releases the store, and with it what was kept for it.
func (a *App) Close() error {
	a.Automate.StopWorker() // nothing writes after the store is closed
	return a.Store.Close()
}

// Description is the machine-readable summary served at /api/describe and
// printed by `sameway describe --json`.
type Description struct {
	Workspace string `json:"workspace"`
	Dir       string `json:"dir"`
	// Now is the time it is for the person, with their zone's offset:
	// the day today, tomorrow and +7d are counted from (ui.zone).
	Now        string               `json:"now"`
	LLM        DescribedLLM         `json:"llm"`
	Types      []DescribedType      `json:"types"`
	Components []DescribedComponent `json:"components"`
	// Arrangements are whole pages of thought the assistant can apply.
	Arrangements []*render.Arrangement `json:"arrangements"`
	// Tools is what the chat assistant can do, straight from the tool loop,
	// so an agent reads the same list the model is given.
	Tools  []DescribedTool   `json:"tools"`
	Routes map[string]string `json:"routes"`
}

// DescribedLLM says which model the chat uses without exposing keys.
type DescribedLLM struct {
	Provider string `json:"provider"`
	Model    string `json:"model,omitempty"`
	Ready    bool   `json:"ready"`
	Problem  string `json:"problem,omitempty"`
}

// DescribedType is one content type with its JSON Schema.
type DescribedType struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Label       string         `json:"label"`
	Internal    bool           `json:"internal,omitempty"`
	Title       string         `json:"title_field,omitempty"`
	Fields      []schema.Field `json:"fields"`
	Schema      map[string]any `json:"schema,omitempty"` // not in the list of types; see describe.go
	Count       int            `json:"count"`
}

// DescribedComponent is one component's full manifest plus its source.
type DescribedComponent struct {
	Name        string `json:"name"`
	Source      string `json:"source"`
	Description string `json:"description"`
	// Use is the thought behind the component: when it serves a person.
	Use      *render.Use      `json:"use,omitempty"`
	Props    json.RawMessage  `json:"props"`
	A11y     json.RawMessage  `json:"a11y,omitempty"`
	Machine  json.RawMessage  `json:"machine,omitempty"`
	Examples []render.Example `json:"examples,omitempty"`
	PageOnly bool             `json:"pageOnly,omitempty"` // Sameway places it on its page; never a block
}

// Describe builds the description from live state.
func (a *App) Describe() Description {
	d := Description{
		Workspace: a.Workspace.Config.Name,
		Dir:       a.Workspace.Dir,
		Now:       a.Now().Format(time.RFC3339),
		LLM:       DescribedLLM{Provider: a.Workspace.Config.LLM.Provider, Model: a.Workspace.Config.LLM.Model, Ready: a.Chat.Provider != nil},
		Routes: withBuild(map[string]string{
			"describe":         "GET /api/describe is the index: how to build, the routes, the components and types in a line each. One part: GET /api/describe/{types|components|arrangements|tools|routes|llm}; one item: GET /api/describe/types/{name}, likewise components (props and an example), tools and routes. Everything at once: GET /api/describe?full=1",
			"list":             "GET /api/{type}; ?where=<condition> (repeatable) and ?order=<field|-field> take the same query a collection block does: status=draft, due<=+7d, title~garden, tags=health, notes= (empty); dates today, tomorrow, +7d, -1w, 2026-10-01. The list page /t/{type} takes the same ?where= and ?order=. &page=<n> gives one page (limit records, 50 when not said) with total, pages and next; without it, all of them. &fields=title,status on a list or a record gives only those fields, a name it does not have refused with the ones it has",
			"create":           "POST /api/{type} with a JSON object of fields, or a JSON array of them to make several as one change (all or none, one Undo); PATCH /api/{type} with {\"ids\": [...], \"fields\": {...}} makes the same change to several",
			"import":           "POST /api/import/{type} with {\"file\": <id of a file record>, \"mapping\": {column: field}} makes records from a CSV, a vCard or a mailbox the person added (upload first with POST /api/file/upload); the answer says how many were made, skipped and linked to people",
			"get":              "GET /api/{type}/{id}. A record comes back as id, type, title, created_at, updated_at and fields; title is what its page is headed with, worked out as the page does (a note's title, an entry's habit and how much: \"Read, 25 minutes\"). Each record from list, and the record a create or update answers with, has the same title",
			"update":           "PUT or PATCH /api/{type}/{id} with a JSON object of the fields to change; a field the type does not have is refused. Send If-Match with the updated_at you read (GET gives it as the ETag too) and a change made from an older version is refused with 412, nothing written, and current, the record as it is now; DELETE takes it the same way",
			"look":             "GET /api/look?path=/t/note: the page as a screen reader gets it (title, landmarks, headings, controls with where they lead, live regions, components, and text: what it says, passage by passage under the heading each falls under, ledes, badges, dates and messages included) and its structural problems; POST /api/look with {\"path\", \"method\", \"form\"} does what a person does and reads where they land, or with {\"component\", \"props\"} reads one component rendered from props. Controls say their value, whether they are checked or disabled, and which form they are in. Add scripts (?scripts=1, or \"scripts\": true) to read the page in a headless browser with its scripts run, and \"steps\" ([{\"press\": name}, {\"type\": words, \"into\": name}, {\"key\": \"Tab\"}, {\"wait\": ms}]) to do what a person does first: the answer adds scripts.did, scripts.focused, scripts.focus_order (Tab pressed for real, from the top) and scripts.errors. only (landmarks,headings,controls,live,components,text), kind and name narrow a long answer; problems always stay. On Home, a tab or a block's own page, measured is each block as the person's own browser drew it (height, width, top, and content hidden in a box that scrolls or clips, by screen), and with scripts the same in the look browser",
			"errors":           "every answer under /api is JSON, errors too: {\"error\": {\"code\", \"message\", \"fields\"}} with code bad_request (400), invalid (422, fields says which, expects what each takes with an example, describe where the type is described), not_found (404), kept (the activity log cannot be changed, 405), stale (412, changed since the If-Match you sent; current is it now), key_reused (422, an Idempotency-Key sent with a different change), unknown_key (401, an agent key nobody made or one taken away), cannot_try (422, a dry run of what reaches outside the workspace), slow_down (429, an agent key past its 60 changes a minute; Retry-After says how many seconds to wait), cannot_show (422, a block that could only say it is set up wrong) or no_browser (look with scripts, and no browser on this machine)",
			"delete":           "DELETE /api/{type}/{id}",
			"zone":             "days here are the person's, in the workspace's time zone, not the computer's: now above is the time there with its offset, and today, tomorrow, +7d, overdue, repeats, the morning brief and the weekly review are counted there. It is the setting ui.zone, a place's name such as Europe/Madrid (set_setting, or POST /zone with zone=Europe/Madrid, the owner's); empty is the computer's zone",
			"chat":             "POST /api/chat with {\"message\": \"...\"}, and optionally \"canvas\" (the tab to build on; Home without it) and \"file\" (the id of a file added with POST /api/file/upload, whose text goes to the assistant with the message, and a picture itself to a model that can see). Anything else is refused (422, fields says which). It answers when the turn is done; the person's own chat page follows a turn under way from GET /chat/live?turn=<id> (server-sent events, 204 when no turn runs), which an agent does not need",
			"clear":            "POST /api/chat/clear: clears all messages from the current conversation, leaving the canvas and other chats untouched",
			"mcp":              "sameway mcp (Model Context Protocol over stdio: the tools listed here, plus describe and get_record)",
			"html_list":        "GET /t/{type}",
			"html_detail":      "GET /t/{type}/{id}",
			"act":              "POST /act/{id} with from=<path to return to> runs one of the person's actions (a record of type action: a webhook, a command on this machine accepted once by the person, an arrangement, or a message to the assistant); POST /api/act/{id} runs it for an agent and answers with the result, or with waiting_for when the person's acceptance is needed first. A button block with action set to the id is the same press on the canvas",
			"hook":             "POST /hook/{word} runs the action whose trigger field is that word, from anywhere, and answers with the result: how something outside presses a button here. Actions also run on their own with every, at and on",
			"files":            "POST /t/file/upload (multipart, field file, optional title and from) adds a file: the original is kept and served at GET /files/{id}, and its contents are read into the record's text field as Markdown, at once for text, Markdown, CSV, HTML, EPUB, Word, Excel, PowerPoint and born-digital PDF, or by the converter named in workspace.yaml files.convert for that extension (status says converting until then). POST /api/file/upload with {\"title\": \"...\", \"filename\": \"...\", \"content\": \"<base64>\"} creates a complete record from an agent; its status is ready once text is read, converting while a converter works (GET /api/file/{id} again, or send \"wait\": true to be answered once it is done). A recording's transcript is written later, where this machine writes them down. Agents can also POST without content to create a stub file record, and POST /chat with a file part attaches it to the message and gives the assistant its text",
			"layout":           "GET /api/layout?canvas=<id> is how a tab reads in whole: reads (its rows and panes, how full each row is), to_look_at (every thing on it to look at: holes, a tall block beside short ones, headings out of order or saying the same, blocks over the same records, ones left over) and arrange, the POST /api/arrange that would fix the order and widths. A block write answers with the first three of these and how many more there are",
			"today":            "GET /api/today is the person's Today page as JSON: day, late, due, deadlines (projects due today), follow_ups (interactions whose follow-up is today; one later comes in ahead on its day with ?days=, one past its day in late), events and reminders (each with type, id, title, page, when, at, all_day, matters) and, on a long day, start_with (the three the page starts with, led by what is tagged start or important) and rest (how many more wait), and long_late, tasks late more than two weeks that POST /today/let-go keeps with no date in one change (never tick them done to clear Today); ?days=7 adds ahead, each next day as Today will list it on the day",
			"search":           "GET /api/search?q=words: every record of every content type and every block whose words match, with a snippet and its page; the same search a person has at /search and the assistant has as the search tool. Search everything first: total and counts say how many of each kind were found, said says it in words. Then &type=task shows only that kind (a kind that cannot be searched in is a 400 naming the ones that can). 50 at a time: page and pages say where you are, and next is the address of the next page when there is one",
			"undo":             "POST /activity/{id}/undo reverses one activity entry, as its Undo button does (with Accept: application/json, see actions). An entry that can be undone carries before, the thing as it was",
			"changes":          "GET /api/changes?since=<cursor, or a day: yesterday, -2w, 2026-10-01> is what changed after it, oldest first: at, action, type, id, title, version and page, and for the owner said (the log's sentence), entry and undo. cursor goes in the next ask; without since, the newest few and a cursor to start from. &wait=<seconds, up to 60> holds the ask open until something changes, rather than asking again and again. Each reads the changes to what they may read",
			"keys":             "an agent let in with a key of its own (the owner runs sameway agent add <name> --access view|edit|owner, which shows the key once) sends Authorization: Bearer sw_… here and at /mcp: the log names it by its key, and it may do what the key says. A key nobody made, or one taken away, is refused (401 unknown_key). Without a key, a request from this computer is the owner's. A key's changes are paced, 60 a minute, here and at /mcp (429 slow_down with Retry-After, or a tool error saying how long to wait); reading is not",
			"dry_run":          "send any change (POST, PUT, PATCH, DELETE, here or a page's form) with Sameway-Dry-Run: 1 and it is made on a throwaway copy of the workspace and answered as it would be here, refusals and all, with Sameway-Dry-Run: tried on a copy in the answer; nothing changes, and ids in the answer belong to the copy. What reaches outside the workspace (an action, a hook, the assistant, other workspaces, the phone, mail, calendars, the cloud folder, the model) is not tried (422 cannot_try). Over MCP the try tool does the same for a tool",
			"retries":          "send any change (POST, PUT, PATCH, DELETE, here or a page's form) with an Idempotency-Key header, a new one per change, and sending it again with the same key is safe: it is done once and the repeat gets the first answer, with Idempotent-Replayed: true; a repeat while the first is being done waits for it; the same key for a different change is refused (422 key_reused). Kept a day while the server runs",
			"jobs":             "GET /api/jobs says what Sameway does in the background while it runs: each job's name, every_seconds, runs, running, last_run, last_error (in words, empty when the last run went well), next_run, and waiting (true while what the job is for is not set up, such as a mailbox not connected, so it has nothing to do). Help shows the owner the same, in words, naming the waiting ones in one line. The owner's alone",
			"workspaces":       "GET /api/workspaces lists this workspace and the others on this machine, with running and url. The workspaces page's forms make and start them (POST /workspaces/new or /workspaces/copy with name, POST /workspaces/start with dir; see actions). The owner's alone, like the page",
			"actions":          "every form on a page is an agent's too: POST to the address in its action with Accept: application/json, the fields as a form or as a JSON object, and the answer is JSON instead of a page: {ok, title, text, location (where a person would land), undo (the address that takes it back, when it can be), fields (what stopped it, by field, with 422)}. GET /api/look on a page lists its controls, each with the form it is in",
			"export":           "GET /export/{type}.{csv|xlsx|vcf|ics} is a list as a file to keep, taking the list page's ?where= and ?order= (vcf for people, ics for anything with a date); GET /export/{type}/{id}.{md|html|docx|pdf} is one record as a document, and .ics or .vcf when it is a calendar entry or a contact; GET /export/all.ics is everything with a day as one calendar; GET /export/workspace.zip (the owner's) is the whole workspace: content/, files/ and a spreadsheet of each kind. Each answers with Content-Disposition: attachment. Pages offer them with the export component; hand a person the address rather than the file",
			"content":          "content/<type>/<id>.md in the workspace is every record as Markdown with front matter, written as it changes; share the folder with git. sameway import reads it back after a pull, sameway export rewrites it",
			"html_props":       "POST /t/{type}/{id}/props, form-encoded with each field named prop-<field>: the inline editor's route, which answers with the page rather than JSON. A field named html-<field> is the rich editor's HTML, turned into Markdown on the way in, with level-<field> the heading level it was shown at",
			"mcp_http":         "POST /mcp: the MCP server over HTTP, one JSON-RPC message or a batch per request, for a client elsewhere. Send Authorization: Bearer <key>: an agent key the owner made with sameway agent add <name> --access view|edit|owner, or the workspace token named by mcp.token_env in workspace.yaml (SAMEWAY_MCP_TOKEN) when one is set; someone Tailscale says the workspace let in needs neither. The same server over stdio is `sameway mcp`; `sameway connect <tool>` writes the configuration for a local client",
			"types":            "POST /api/types with {name, description, title, fields: [{name, type, description, values, to, required, default}]} makes a content type while the workspace runs: its schema file, its table, its pages; POST /api/types/{type}/fields with one field adds a property to a type and answers the type with existing, what the records it already had now hold in it (\"3 existing tasks get priority empty\"); POST /api/types/{name} with {label: \"...\"} sets or replaces the type's human-readable label; PATCH /api/types/{name} with {label: \"...\"} updates only that field on an existing type. The assistant has the same as add_type and add_field",
			"prose":            "POST /api/prose with {\"markdown\": \"...\", \"level\": 3} gives {\"html\"}: the page's rendering of that Markdown; with {\"html\": \"...\", \"level\": 3} gives {\"markdown\"}: the same words back as Markdown, headings at the level the source had",
			"canvas_props":     "POST /canvas/{block-id}/props, the same form for a block on the canvas: prop-label=Up next renames a collection (prop-caption a calendar or chart). A post with no prop- field is refused (400), not ignored. POST /canvas/{block-id}/keep with the collection's c-<block>-<choice> fields from its Show and sort form keeps those choices as the block's where and order",
			"css":              "GET /design/sameway.css",
			"proposal_accept":  "POST /proposal/{id}/accept with from=<path to return to>: accepts a pending proposal so the assistant's change goes through; after accepting the person is returned to the page they were on",
			"proposal_dismiss": "POST /proposal/{id}/dismiss with from=<path to return to>: rejects a pending proposal and does not make any changes; after dismissing the person is returned to the page they were on",
			"message":          "GET /api/message",
		}),
	}
	if a.Chat.ProviderErr != nil {
		d.LLM.Problem = a.Chat.ProviderErr.Error()
	}
	for _, t := range a.Types.Types {
		n, _ := a.Store.Count(t.Name)
		d.Types = append(d.Types, DescribedType{Name: t.Name, Description: t.Description, Label: t.Label, Internal: t.Internal, Title: t.Title, Fields: t.Fields, Schema: t.JSONSchema(), Count: n})
	}
	for _, c := range a.Registry.Components() {
		d.Components = append(d.Components, DescribedComponent{Name: c.Manifest.Name, Source: c.Source, Description: c.Manifest.Description, Use: c.Manifest.Use, Props: c.Manifest.Props, A11y: c.Manifest.A11y, Machine: c.Manifest.Machine, Examples: c.Manifest.Examples, PageOnly: c.Manifest.PageOnly})
	}
	d.Arrangements = a.Registry.Arrangements()
	d.Tools, d.Routes["tools"] = describeTools(a.Chat.Tools()), toolsRoute
	return d
}
