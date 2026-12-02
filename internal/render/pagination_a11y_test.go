package render

import "testing"

// TestPagesOfReturnsAllPages asserts that pagesOf enumerates every page —
// no windowing, no gaps.  When there are twelve pages and the user is on
// six, all twelve numbers appear as links so a screen reader can jump to any.
func TestPagesOfReturnsAllPages(t *testing.T) {
	t.Parallel()
	const href = "/t/note"

	for _, c := range []struct {
		page, pages int
		wantN       int // expected number of item entries
	}{
		{1, 3, 3},
		{1, 12, 12},
		{6, 12, 12},
		{12, 12, 12},
	} {
		p := pagesOf(href, c.page, c.pages)
		if got := len(p.Items); got != c.wantN {
			t.Errorf("pages %d/%d: got %d items, want %d (all pages must be listed)",
				c.page, c.pages, got, c.wantN)
		}
		// Every page number from 1..n must appear.
		for i := 1; i <= c.pages; i++ {
			found := false
			for _, item := range p.Items {
				if item.N == i {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("page %d/%d: page %d is missing from items",
					c.page, c.pages, i)
			}
		}
	}
}
