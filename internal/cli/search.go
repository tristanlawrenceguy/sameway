package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/search"
)

// searchCmd is the same search as the page, from the command line.
func (c *ctx) searchCmd() error {
	if len(c.args) == 0 {
		return errors.New("usage: sameway search <words>")
	}
	a, err := c.load()
	if err != nil {
		return err
	}
	defer a.Close()
	q := strings.Join(c.args, " ")
	hits, some := search.Matches(a.Store, a.Types, q, search.Reader{Now: a.Records.Now(), H24: a.Workspace.Hours24()})
	if hits == nil {
		hits = []search.Hit{} // [] to an agent, not null
	}
	if len(hits) > search.Limit {
		hits = hits[:search.Limit]
	}
	c.print(map[string]any{"query": q, "count": len(hits), "hits": hits, "some": some}, func() {
		if o := search.Order(hits, some); o != "" {
			fmt.Fprintln(c.Stdout, o)
		}
		if len(hits) == 0 {
			fmt.Fprintf(c.Stdout, "nothing has %q in it\n", q)
		}
		for _, h := range hits {
			close := ""
			if h.Near {
				close = "  (" + search.Close + ")"
			}
			label := h.TypeLabel
			if label == "" {
				label = strings.Replace(h.Type, "_", " ", -1) // fallback for unexpected types
			}
			fmt.Fprintf(c.Stdout, "%-8s %s  %s%s\n", label, h.Href, h.Title, close)
			if h.Snippet != "" {
				fmt.Fprintf(c.Stdout, "         %s\n", h.Snippet)
			}
		}
	})
	return nil
}
