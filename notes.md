## Nothing to change

The "something changed" check reports no uncommitted changes, but the fix IS committed: 7 files differ from main (confirmed by `git diff main --stat`). The work is complete and all other contract checks pass.
## Developer findings

- **Body rendering file identified:** `internal/prose/prose.go` — the Render() function converts Markdown body content to HTML via goldmark. This is called by record detail pages, writing pages, edit preview, and email bodies.
- **URL flow traced:** Record body text (stored in DB as plain markdown with bare paths like `/t/note/abc`) goes through the detailPage handler → fieldItem() creates "markdown" field map → template renders via {{markdown}} → calls prose.Render(s) → goldmark converts Markdown to HTML. Goldmark only processes Markdown syntax links [text](url), not bare paths.
- **Link-rendering logic check:** The project already has a working linkifyNamed() in internal/render/linkify.go that converts bare internal paths and external URLs into clickable anchor tags, with record name lookup via callback. It is used for chat messages (passage.go) and search snippets (search_types.go), but NOT for prose-rendered body content on detail pages.
- **Fix location summary:** The fix goes in internal/prose/outward.go (new function linkifyHTML()) called from prose.Render() at line 45 of prose.go. It handles /t/{type}/{id} patterns and external URLs generically by post-processing goldmark output — finding text segments outside existing <a> tags, applying regex-based linkification with humanized display text.
