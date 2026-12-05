## Already true

The implementation for both acceptance criteria is already in place, so all new
tests pass rather than fail. The evidence:

1. **TypeYAML has Label field** — `internal/schema/edit.go:79` contains
   `Label string \`yaml:"label,omitempty"\`` in the inline struct. Verified by
   reading the source file and confirmed by passing API tests that round-trip a
   label through POST → describe.

2. **SetTypeStringYAML exists and works** — `internal/schema/edit_type.go:35–49`
   implements it, using `fieldsNode` to parse YAML as a node tree, preserving
   comments and order. Verified by the new unit tests in
   `edit_type_test.go` (all 3 pass).

3. **API handlers persist labels to disk** — POST/PATCH `/api/types/{name}` calls
   `SetLabel` → `rewrite(SetTypeStringYAML(...))` which writes YAML and re-parses.
   Verified by reading the new schema files from disk in
   `TestPostTypeLabelWritesToYAMLFile` and
   `TestPatchTypeLabelUpdatesYAMLFile`.

4. **Full test suite passes** — `go test ./...` runs clean (all ok).

The new tests I wrote serve as regression guards: if someone removes the Label
field from TypeYAML or breaks SetTypeStringYAML, these tests will fail with clear
error messages about missing label values in YAML output or file content.