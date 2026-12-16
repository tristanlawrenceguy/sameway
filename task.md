# Investigate raw URL references in body text rendering

Goal step: 0160
Backlog: 1454
Kind: bug

## Developer findings

- **Body rendering file identified:** `internal/prose/prose.go` — the Render() function renders body text content as HTML via goldmark. This is called by record detail pages (fields template), writing pages, edit preview, and email bodies.
- **URL flow traced:** The stored URL flows through rendering to HTML output: Record body text (stored in DB as plain markdown with bare paths like `/t/note/abc`) → `detailPage` handler → `fieldItem()` creates `"markdown": val` field map → template renders via `{{markdown .markdown}}` → calls `prose.Render(s, num(base))` → goldmark converts Markdown to HTML. Goldmark only processes **Markdown syntax** links (`[text](url)`), not bare paths.
- **Link-rendering logic check:** Confirmed whether existing link-rendering logic exists: The project already has a working `linkifyNamed()` in `internal/render/linkify.go` that converts bare internal paths and external URLs into `<a class="sw-link">...</a>` tags, with record name lookup via callback. It is used for chat messages (`passage.go`) and search snippets (`search_types.go`), but NOT for prose-rendered body content on detail pages.
- **Fix location summary:** The fix should go in `internal/prose/outward.go` at the end of `prose.Render()` (line 45 of prose.go), handling URL patterns like `/t/{type}/{id}` generically by post-processing goldmark output — finding text segments outside existing `<a>` tags, applying regex-based linkification with humanized display text.
