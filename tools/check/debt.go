package main

// Debt the checks know about. These lists say where the code is harder to
// read than the rules allow today; they are information, not exceptions to
// copy. The lists only go down: lower a length when a function gets
// shorter, and take an entry out when it meets the rule. CI runs
// `go run ./tools/check -base <base>` and fails a change that adds an entry
// or raises a length here; shorten or split the code instead.

// longFuncs are non-test functions over MaxFuncLines, keyed by package
// directory and Name or Recv.Name, with their length when the cap came in
// (2026-10-08, updated at the merge with main that day). check fails if one grows.
// None is left: a function that passes the cap is shortened or split.
var longFuncs = map[string]int{}

// splitByName are files named for being split by size (*_more, *_extra,
// *_helpers) from before the rule. Renaming one for what it does, or
// folding it back where it belongs, takes it out of this list. None is
// left.
var splitByName = map[string]bool{}

// wallClock are files under clockDirs that read time.Now() where the app's
// clock belongs, with how many times, when the rule came in (2026-10-10).
// None is left: a new one uses the app's clock, or marks a use that must
// be real time `// wall clock: <reason>`.
var wallClock = map[string]int{}

// storeWrites are the functions that write the store directly rather than
// through records.Apply, ApplyOps or WriteAs, each with why (writes.go).
// Keyed by file and function. Like the lists above it only goes down.
var storeWrites = map[string]string{
	"internal/app/schema_change.go App.RemoveType":     "a type deleted drops its whole table in one statement, logged as the schema change; its records go with their type, not one by one",
	"internal/content/mirror.go Mirror.Import":         "a record read back from its file keeps the created and updated times the file says, which Apply cannot set; the caller logs the whole import as one change with its ops (cli/portable.go)",
	"internal/server/servertest/fixtures.go SeedTasks": "a test fixture seeding a fresh workspace; nothing to log or undo",
}
