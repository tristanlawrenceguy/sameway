package chat

import (
	"fmt"

	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// A block put "at the top" was given position 0, and so was the one before
// it, and the one before that: a tab held thirteen blocks at 0, drawn in
// the order they were made, so the newest "top" block was the thirteenth
// thing on the page and the person who asked for it did not find it. The
// assistant is also told where a block went in the page's own terms, so
// its reply says what is true: which tab, and how far down.

// above puts a new block before every block on its tab when it asks for
// the top: position 0 or less, or one at or under the lowest there. It
// takes one less than the lowest. Any other position is left as asked.
func (s *Service) above(fields map[string]any, canvas string) {
	want, ok := fields["position"].(int)
	if !ok {
		return
	}
	lowest, any := 0, false
	for _, b := range s.onTab(canvas) {
		if p, ok := b.Fields["position"].(int64); ok && (!any || int(p) < lowest) {
			lowest, any = int(p), true
		}
	}
	if any && (want <= 0 || want <= lowest) {
		fields["position"] = lowest - 1
	}
}

// onTab is the blocks of one tab, in the order the page draws them.
func (s *Service) onTab(canvas string) []*store.Record {
	all, err := s.Store.List(records.BlockType, store.ListOptions{OrderBy: "position"})
	if err != nil {
		return nil
	}
	return records.OnCanvas(all, canvas)
}

// tabSaid is a tab as the person knows it: Home, or its name.
func (s *Service) tabSaid(canvas string) string {
	for _, c := range s.Canvases() {
		if c.ID == canvas && c.Name != "" {
			return c.Name
		}
	}
	return "Home"
}

// placeSaid is how far down its tab a block is, counted as the page draws
// them: "at the top of 12 blocks", "block 9 of 12 from the top".
func (s *Service) placeSaid(canvas, id string) string {
	on := s.onTab(canvas)
	for i, b := range on {
		if b.ID == id && i == 0 {
			return fmt.Sprintf("at the top of %d blocks", len(on))
		} else if b.ID == id {
			return fmt.Sprintf("block %d of %d from the top", i+1, len(on))
		}
	}
	return fmt.Sprintf("one of %d blocks", len(on))
}
