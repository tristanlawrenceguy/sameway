# Working in this repository as an AI agent

This file is for you. Humans should read README.md and CONTRIBUTING.md.

## Run and verify

```bash
go run ./tools/check -base origin/main   # function and file size, debt list only goes down, component folders, tokens
go test ./...                 # includes golden output for every component
go vet ./... && gofmt -l .    # both must be clean
go build -o bin/sameway ./cmd/sameway
./bin/sameway --workspace examples/workspaces/starter describe --json
SAMEWAY_CLAUDE_CODE_MODEL=haiku go test ./internal/server -run ClaudeCode   # one real turn through Claude Code
SAMEWAY_MCP_LOG=calls.log ./bin/sameway serve   # each MCP tool a model calls, ok or refused and why, one line each
SAMEWAY_BENCH_MODEL=haiku SAMEWAY_BENCH_RUNS=3 go test ./internal/bench -timeout 140m -v   # the assistant measured on everyday requests
```

`make check` runs all of it. CI runs the same plus the Node accessibility
runner in tools/a11y-runner.

## Where things live

| Path | What | Read before editing |
|---|---|---|
| `design/components/<name>/` | one component: manifest, template, css, examples, README | `design/README.md` |
| `design/tokens/tokens.json` | design tokens; regenerate css with `go run ./tools/tokens` | |
| `design/base/*.css` | foundation, one concern per file, loaded in filename order | `design/foundations/` |
| `design/base/*.js` | the page scripts every page needs, joined in filename order before the components' enhance.js; `00-sw.js` is the core they share: `sw.arm(selector, fn)` instead of listening for the refresh, `sw.on`/`sw.emit`, `sw.status`, `sw.refresh`; `01-connect.js` is the one connection to the server, `sw.listen` for /events and `sw.stream` for a turn. What they do is tested in a browser by `tools/a11y-runner/behave.mjs` | `design/base/00-sw.js` |
| `internal/schema/` | content type files to Go types, validation, JSON Schema | `schema.go` |
| `internal/store/` | SQLite, one table per type | `store.go` |
| `internal/render/` | component registry, props validation, page layout | `registry.go` |
| `internal/ui/` | the components the pages use most as Go types (`ui.Button`, `ui.Link`, `ui.Alert`, `ui.TextField`, `ui.Empty`, `ui.Status`), rendered in the server with `s.part(...)`, and `ui.Form`, `s.form(...)`, the one way to write a form that does an action: hidden fields escaped, `from` and `back` under the names the server reads, its button a submit button. A test holds each type's fields to its manifest. Any other component stays a map with `s.component` | `ui.go`, `form.go` |
| `internal/blocks/` | the page model without HTTP: what a block shows, resolved from its props, the records and where it is shown; one Kind per component (resolve, what it shows, its noun, height, heading), used by the pages, the assistant and MCP alike | `kind.go`, `kinds.go` |
| `internal/records/glance*.go`, `internal/server/views_rows.go` | what a record says beside its title, the same on its row, its page and the canvas, and a list's rows built from it | `design/foundations/glance.md` |
| `internal/blocks/apart.go` | records of one name told apart (by their day, when added, then first of 2), in a link's and a box's name as well as on screen: the names WCAG 2.4.9 asks to differ. A page that drops the words from a link breaks `names_apart_test.go` and the browser agent | `design/foundations/names.md` |
| `internal/fold/` | the one way words are compared: `String` to find (search, `title~`), `Key` for one name (`title=`, alike, told apart, tags), `Compare` for order (collation, Item 2 before Item 10), `Nearest` for did you mean. Never `strings.ToLower` or `EqualFold` on what a person wrote | `design/foundations/text.md` |
| `internal/look/`, `internal/render/htmltest/` | a page read as a screen reader or agent reads it: names, landmarks, problems, for the tests, `/api/look` and the CLI. They follow Chrome's accessibility tree, which the browser agent (`tools/a11y-runner/agent.mjs`, `make pages`) reads; change them only when they disagree with Chrome, never to make a check pass | `look.go` |
| `internal/relate/` | how one record connects to the others, worked out from the schema | `relate.go` |
| `internal/server/parts.go` | the parts of a page that are off until somebody asks: the keys, and who turned one on | `parts.go` |
| `internal/llm/` | provider-neutral chat + tools; openai.go and anthropic.go | `llm.go` |
| `internal/chat/` | the tool loop, and every operation the assistant, MCP and `POST /api/tools/{name}` offer, one `Op` each in one registry | `chat.go`, `op.go` |
| `internal/mcp/` | the Model Context Protocol server: the chat tools plus reading, over stdio | `server.go` |
| `internal/server/` | HTML pages and JSON API | `server.go`, `canvas.go` |
| `internal/web/` | what every handler shares: the route (who may use it, where what it changes is), the outcome a person is told and the way back to where they acted, a page's options, JSON answers, and `Deps`, the narrow face of the server a feature package's handlers are given | `route.go`, `deps.go` |
| `internal/server/media/` | files, recordings and meetings: a file kept and read, a picture and a recording on their pages, writing a recording down on this computer and telling its speakers apart, transcripts from Teams and Zoom. A feature package: its `Service` holds its state, its handlers get `media.Deps` (web.Deps and a few seams), its `Routes` go into the server's one route table (`server/features.go`) | `media.go`, `routes.go` |
| `internal/server/exchange/` | what comes in and goes out: records read from a file (CSV, contacts, a calendar, a mailbox), Bring your things, and a list, record, block or the whole workspace out as a spreadsheet, calendar, document or archive. A feature package like media, with `exchange.Deps` | `exchange.go`, `routes.go` |
| `internal/server/connect/` | connecting the assistant to an AI model: the card on the chat when there is none, each way of having one told as its own story, a pasted key checked and kept in the person's settings, a free model fetched through Ollama, the AI apps a person uses connected. A feature package that needs only `web.Deps` | `connect.go`, `routes.go` |
| `internal/server/channels/` | the ways in and out through the person's own accounts elsewhere: a Telegram bot that is their assistant on their phone and a way for anyone to ask them, and a phone number with Twilio whose calls and text messages the assistant answers and from which it rings a business with one question; each is connected by a pasted token kept in the person's keys, and whoever writes or rings is answered as a visitor to the published pages is. A feature package with `channels.Deps` (web.Deps and where the internet reaches the workspace) | `service.go`, `routes.go` |
| `internal/server/inbox/` | what comes in and waits to be sorted: email read from the person's mailbox and each mail service's own story for connecting it, an email's conversation and whose turn it is to reply, and on Today what came in to sort, the tags an action gave to check and what it suggested to make. A feature package like media, with `inbox.Deps` | `inbox.go`, `routes.go` |
| `internal/server/api/` | the JSON API for agents: the description, a record and a list of them a page or a few fields at a time, writes logged as the agent's and refused when stale (If-Match), a block held to what the assistant's are, the assistant's tools over REST, a chat turn, the changes since an agent last looked, the background jobs. A feature package with `api.Deps`; the API routes of another feature (search, look, prose, types, actions, workspaces) stay with it | `service.go`, `routes.go` |
| `internal/server/agenda/` | what is on: Today (late, due and on today, what waits for the person from the one list, three to start with when there is a lot, the box for everything in their head), the morning brief and the weekly review with the day it says it is ready. A feature package with `agenda.Deps` | `service.go`, `routes.go` |
| `internal/server/servertest/` | what the server's tests and its feature packages' tests share: `New`/`NewWith` (an app on a fresh starter workspace and the server serving it), requests (`Get`, `PostForm`, `As`, `After`...), `Said`, a model that answers from a script (`Scripted`, `ToolCall`), a handler reached as the network would reach it (`Served`), and `Main` for a test package's TestMain | `servertest.go` |
| `internal/cli/` | the sameway command | `root.go` |
| `internal/runner/` | the work done in the background while a workspace is served: one `Runner` per app (`App.Jobs`), each `Job` a name, a schedule and a `Run(ctx, now)`; it waits on the injected clock, keeps each job's last run, last error and next run, recovers a panic, and waits for the jobs at shutdown. `cli/background.go` starts it for serve and open alike | `runner.go` |
| `android/` | Sameway as an Android app: a small Java app that starts the same program on the phone (`libsameway.so`, built by Go for Android with `notailscale`), keeps it running with a notice, and shows its pages in a WebView; nothing of Sameway is written again for Android. `cmd/sameway/android.go` and `internal/resolve` have names looked up at the DNS servers the app passes in, which Go does not find on Android. On a phone the program is told so (`app.Options.Phone`, `App.Phone()`, set in `internal/cli/phone.go`): the model card offers a key only, Help says this phone and leaves out what a phone has no use for (`App.Here` rewords what the program itself says), and the assistant is told where it is (`chat/phone.go`). Built by `make android` and the android workflow | `android/README.md` |
| `internal/update/` | finding, checking and installing a release of sameway itself | `update.go` |
| `internal/bench/` | the assistant measured with a real model on everyday requests, each in a fresh workspace | `assistant_test.go` |
| `examples/workspaces/starter/` | what `sameway init` copies | |
| `design/brand/` | Sameway's icon in every form (svg, png, ico, icns, and the app's 192, 512 and square sizes); redraw with `go run ./tools/icons`; every page names /manifest.webmanifest (a standalone window, its icons) and a touch icon, so a browser installs Sameway as an app, which Help offers where it can (38-install.js) | `tools/icons/main.go`, `internal/server/app_install_test.go` |

## What the tests cover

The table of ways Sameway gets used, each with what is checked and where, is
split by area so parallel changes rarely touch the same file:

- [Components](docs/tests/components.md): each component on its own: rendered from props, read by its manifest, given hostile props, overridden, and seen, heard and used by keyboard in a real browser.
- [Canvas and tabs](docs/tests/canvas.md): the canvas the model builds: blocks, tabs, layout and its measuring, and blocks checked or set up wrong.
- [Pages people read](docs/tests/pages.md) (helpers for names on a page, `names`, `sameNames` and `seedTwins`, are in `internal/server/names_apart_test.go`): the HTML pages a person reads and uses: what a page says and leaves out, lists narrowed and sorted, editing, and no machine words.
- [Outside agents](docs/tests/agents.md): agents that use Sameway from outside: the JSON API, MCP, the CLI, look, keys, and doing what a page does.
- [The assistant](docs/tests/assistant.md): the model inside Sameway: its tools, its prompt, how it is measured, and what it asks before doing.
- [People and computers together](docs/tests/together.md): who may open a workspace and how copies on several computers, a phone and the internet stay in step.
- [The program on a computer](docs/tests/program.md): starting, updating, first run, backups, undo, reminders and telling the makers.
- [Records in and out](docs/tests/data.md): records coming in from files and other apps, going out again, repeating, holding other records, writing, and actions that run on changes.
- [Recordings and meetings](docs/tests/recordings.md): recordings played, written down and said by who spoke, and meetings recorded and written up.

When you add a component, the contract and enum-coverage tests tell you what
is missing. When you add a way to use the system, add a row and a test to the
area it belongs to, or a new file in `docs/tests/` linked here.

## Rules the tooling enforces

- **Short functions, files split by topic.** `tools/check` fails a non-test
  Go function over 80 lines (count from `func` to its closing brace) and a
  source file over 300 lines. Both are hard limits. Long functions from
  before the rule are listed in `tools/check/debt.go`; that list only goes
  down: CI (`go run ./tools/check -base <base>`) fails a change that adds
  an entry or raises a length there, so shorten or split the function
  instead, and lower or remove its entry when you do. A new file named
  `*_more.go`, `*_extra.go` or `*_helpers.go` fails: when a file grows,
  split by topic, moving a group of related functions into a file named
  after what it holds. Read the whole file before editing.
- **The app's clock.** In `internal/server`, `chat`, `automate`,
  `records`, `blocks`, `store` and `schema`, the time comes from the
  app's clock (`s.now()`, `Book.Now`, `Store.Now`), which a test
  fixes, and a day is worked out in its zone (`now.Location()`), the
  person's, not this computer's. `tools/check` fails a `time.Now()`,
  `time.Local` or `t.Local()` there unless its line says why it must be
  real time (`// wall clock: how long a request waits`).
  The files from before the rule are in `wallClock` in
  `tools/check/debt.go`, a list that only goes down.
- **Records are written one way.** `tools/check` fails a call that writes
  the store directly (Create, Update, Delete, Restore, Put) anywhere under
  internal, cmd or tools but store and records themselves: write through
  `records.Apply`, `ApplyOps` or `WriteAs`. The few that still do are in
  `storeWrites` in `tools/check/debt.go`, each with why, and that list
  only goes down.
- **Every API error code is described.** `tools/check` fails a `Code` an
  API error is sent with anywhere under internal that the `"errors"` entry
  of describe (`internal/app/app.go`) does not name.
- **Golden examples.** A component template must reproduce every example in
  its manifest byte for byte. After changing a template or manifest run
  `UPDATE_GOLDEN=1 go test ./internal/render/` and commit the example files.
- **Manifest completeness.** Every component needs props, a11y, machine, and
  examples sections plus README.md.
- **Tokens only.** `tools/check` fails a raw colour or `outline: none` in a
  component's `style.css`; colours are `var(--sw-...)` tokens.

## Rules the tooling cannot enforce

- One concern per file. If you cannot say what a file does in one sentence, split it.
- Every CLI command supports `--json`. Every error says how to fix it.
- Accessibility is not optional: visible label, keyboard path, 44px target,
  7:1 contrast, no colour-only meaning. When unsure, use a native element.
  The browser suites in tools/a11y-runner enforce all five; a component
  that truly cannot meet one says why in `examples/a11y-waivers.json`.
- Do not add a frontend framework or client-side rendering. Pages are
  server-rendered HTML; progressive enhancement only, in a component's
  own `enhance.js`. Only what is not one component's (the core, the
  connection, following, the turn, editing) is in `design/base/*.js`,
  each file with a number of its own, in load order. Arm with `sw.arm`,
  never a listener for the refresh, and test what a script does in
  `tools/a11y-runner/behave-*.mjs`, not by reading its source.
- Do not add a dependency for something the standard library does.
- Tests run side by side: a new test starts with `t.Parallel()`. What an
  app takes from where it runs (the clock, this computer's folders, the
  webhook client, ntfy, Ollama and the model servers looked for) comes in through `app.Options`
  (`newAppWith(t, app.Options{...})` in internal/server, `servertest.NewWith`), never a package
  variable or an environment variable. A test that must set one anyway
  leaves out `t.Parallel()` and puts it back before it ends. What a
  package keeps for one open workspace lives on its store (`store.Keep`)
  or its server, never in a package map keyed by it, so two open side by
  side share nothing and it goes when the store closes.
- A package whose tests can reach the person's own folders (anything
  that calls `os.UserConfigDir` or `os.UserHomeDir`) has a TestMain
  calling `testhome.Run` (or `servertest.Main`), which points them at a
  temp folder for the run; `tools/check` fails one without it.
- An outside service has one shape. Where it answers and the client that
  reaches it come in through `app.Options`, the zero value its real
  address (`Ollama`, `KeyCheck`, `Meetings`, `HTTP`, `Pages`, `Ntfy`).
  What it is doing is said in one plain sentence: work in the background
  is a runner job that returns what went wrong, which Help and
  `GET /api/jobs` say; one a person sets up says so on its own line where
  it is set up. The settings a person gives it (a link, a key, an
  account) stay theirs, in the workspace or the keys file, not in Options.
- Motion explains a change and never moves focus. A person's own action
  moves in `motion-base` or less, transform and opacity only; under
  reduced motion and the still pace it may cross-fade but not travel
  (design/foundations/motion.md).
- New surfaces (MCP, export/import) are generated from the schema and
  manifests, never hand-written per type or component.

## What agents need: the checklist

The 22 checks from the agent accessibility audit (2026-09-28), each with where
it is checked, are in [docs/tests/agent-checklist.md](docs/tests/agent-checklist.md).

## Adding a component

```bash
./bin/sameway --workspace examples/workspaces/starter component new callout
```

Then fill in the manifest (props schema first), the template, the css, the
README, and add examples to the manifest. Run the golden update and
`go run ./tools/check`. Move the folder into `design/components/` when it is
meant to be built in.

## Adding a content type

Add `schema/<name>.yaml` to a workspace. A running server takes it within a
second (it looks at `schema/` on each request and every second, and open
pages follow); no restart and no code change needed.
If a field type is missing, add it in `internal/schema/validate.go`
(coerce + JSONSchema), `internal/store/crud.go` (encode/decode), and
`internal/server/views.go` (control), in that order, with a test.
