package prose

import (
	"regexp"
	"sort"
	"strings"
)

// A link to another site opened in Sameway's own tab, and the person had
// to find the browser's Back button to return (the key page on
// console.anthropic.com, met in the first minute). So a link to anywhere
// else opens in a new tab, and says so to a screen reader. A link inside
// Sameway is a path, never an address, and stays where it is.

var outwardLink = regexp.MustCompile(`(?s)<a ([^>]*?)href="(https?://[^"]*)"([^>]*)>(.*?)</a>`)

// NewTab is the note every link to another site carries.
const NewTab = `<span class="sw-visually-hidden"> (opens in a new tab)</span>`

// Outward makes each link to another site in html open in a new tab; one
// that already says where it opens is left as it is.
func Outward(html string) string {
	if !strings.Contains(html, `href="http`) {
		return html
	}
	return outwardLink.ReplaceAllStringFunc(html, func(a string) string {
		m := outwardLink.FindStringSubmatch(a)
		if strings.Contains(m[1]+m[3], "target=") {
			return a
		}
		return `<a ` + m[1] + `href="` + m[2] + `"` + m[3] + ` target="_blank" rel="noopener">` + m[4] + NewTab + `</a>`
	})
}

// Patterns for bare internal paths and external URLs found in rendered HTML
// text content (not inside <a> tags). Matches the same patterns as linkify.go.
var internalPathRe = regexp.MustCompile(`/t/[a-z]+/[a-zA-Z0-9][a-zA-Z0-9_-]*`)
var externalURLRe = regexp.MustCompile(`https?://[^\s<>"']+[a-zA-Z0-9]`)

// readablePath is an internal path as a person says it: /t/person/jane99 becomes
// "person jane99", so even unknown records read better than raw slashes.
func readablePath(raw string) string {
	if strings.HasPrefix(raw, "/t/") {
		parts := strings.Split(strings.TrimPrefix(raw, "/t/"), "/")
		if len(parts) >= 2 && parts[0] != "" && parts[len(parts)-1] != "" {
			return parts[0] + " " + strings.ReplaceAll(parts[len(parts)-1], "-", " ")
		}
	}
	return raw
}

// linkifyHTML takes goldmark-rendered HTML and wraps bare /t/{type}/{id} paths
// and external URLs that are not already inside <a>, <code>, or <pre><code>
// tags with anchor elements. Code blocks must stay literal so a path written as
// inline code stays unlinked (acceptance 1454: no clickable links in code).
func linkifyHTML(html string) string {
	// Find all text segments outside of <a>, <code>, and <pre><code> tags,
	// then linkify each one. Strategy: find every skip-range, sort them,
	// split HTML into safe text portions and copy ranges verbatim.

	skip := anchorRanges(html)
	skip = append(skip, codeRanges(html)...)
	sortRanges(skip)

	var result strings.Builder
	lastEnd := 0

	for _, idx := range skip {
		start, end := idx[0], idx[1]
		// Process text before this tag.
		if start > lastEnd {
			result.WriteString(linkifyText(html[lastEnd:start]))
		}
		// Copy the tag and its content verbatim.
		result.WriteString(html[start:end])
		lastEnd = end
	}
	// Process remaining text after all skip ranges.
	if lastEnd < len(html) {
		result.WriteString(linkifyText(html[lastEnd:]))
	}

	return result.String()
}

// sortRanges sorts non-overlapping [start, end) pairs in ascending order.
func sortRanges(ranges [][2]int) {
	sort.Slice(ranges, func(i, j int) bool { return ranges[i][0] < ranges[j][0] })
}

// codeRanges returns non-overlapping [start, end) byte indices of every
// <code>...</code> and <pre><code>...</code></pre> element in html. These
// blocks display literal text and must not be linkified.
func codeRanges(html string) [][2]int {
	var ranges [][2]int

	// Match fenced code: <pre ...><code ...>...</code></pre>.
	preRe := regexp.MustCompile(`(?s)<pre\b[^>]*?>.*?</pre>`)
	for _, m := range preRe.FindAllStringIndex(html, -1) {
		ranges = append(ranges, [2]int{m[0], m[1]})
	}

	// Match inline code: <code ...>...</code>, skipping those already in <pre>.
	codeRe := regexp.MustCompile(`(?s)<code\b[^>]*?>.*?</code>`)
	for _, m := range codeRe.FindAllStringIndex(html, -1) {
		skip := false
		for _, r := range ranges {
			if m[0] >= r[0] && m[1] <= r[1] {
				skip = true
				break
			}
		}
		if !skip {
			ranges = append(ranges, [2]int{m[0], m[1]})
		}
	}

	return ranges
}

// anchorRanges returns non-overlapping [start, end) byte indices of every
// <a ...>...</a> element in html. The ranges include the full opening and
// closing tags so they can be copied verbatim without modification.
func anchorRanges(html string) [][2]int {
	var ranges [][2]int
	re := regexp.MustCompile(`(?s)<a\b[^>]*?>.*?</a>`)
	for _, m := range re.FindAllStringIndex(html, -1) {
		ranges = append(ranges, [2]int{m[0], m[1]})
	}
	return ranges
}

// linkifyText finds bare internal paths and URLs in a text segment and wraps
// them with <a class="sw-link" href="...">humanized</a> tags.
func linkifyText(s string) string {
	type match struct {
		start, end int
		raw        string
	}

	var matches []match
	for _, idx := range internalPathRe.FindAllStringIndex(s, -1) {
		matches = append(matches, match{idx[0], idx[1], s[idx[0]:idx[1]]})
	}
	for _, idx := range externalURLRe.FindAllStringIndex(s, -1) {
		raw := s[idx[0]:idx[1]]
		if isValidURL(raw) {
			matches = append(matches, match{idx[0], idx[1], raw})
		}
	}

	if len(matches) == 0 {
		return s
	}

	// Sort by start position.
	for i := 1; i < len(matches); i++ {
		j := i
		for j > 0 && matches[j].start < matches[j-1].start {
			matches[j], matches[j-1] = matches[j-1], matches[j]
			j--
		}
	}

	// Deduplicate overlapping: keep the outermost one.
	var kept []match
	for _, m := range matches {
		if n := len(kept); n > 0 && m.start < kept[n-1].end && m.end <= kept[n-1].end {
			continue
		}
		for len(kept) > 0 && m.start <= kept[len(kept)-1].start && m.end >= kept[len(kept)-1].end {
			kept = kept[:len(kept)-1]
		}
		kept = append(kept, m)
	}

	// Replace from right to left so earlier offsets stay valid.
	for i := len(kept) - 1; i >= 0; i-- {
		m := kept[i]
		display := readablePath(m.raw)
		replacement := `<a class="sw-link" href="` + m.raw + `">` + display + `</a>`
		s = s[:m.start] + replacement + s[m.end:]
	}

	return s
}

// isValidURL checks that an external URL has a safe http(s) scheme.
func isValidURL(u string) bool {
	return strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://")
}
