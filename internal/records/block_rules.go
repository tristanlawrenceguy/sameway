package records

import (
	"encoding/json"

	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// What holds for a block whichever way it is written: a page, the
// assistant, the API, the command line. Each is checked here, where
// every change is applied (Book.applyOne), so no way in has a copy of
// its own and no reader has to cope with what one of them let through.

// blockFits holds a block about to be written to those rules.
func (b *Book) blockFits(op Op) error {
	if err := PropsObject(op.After); err != nil {
		return err
	}
	if op.ID != "" || op.After["component"] != ComponentName {
		return nil
	}
	// A tab has one conversation: a second would say every message twice,
	// under the same ids. One put back by undo has its id and is let be.
	blocks, _ := b.Store.List(BlockType, store.ListOptions{})
	on, _ := op.After["canvas"].(string)
	for _, k := range OnCanvas(blocks, on) {
		if k.Fields["component"] == ComponentName {
			return &schema.ValidationError{Problems: map[string]string{"component": "this tab already has its conversation, block " + k.ID + ", and has one only; move or restyle that one instead"}}
		}
	}
	return nil
}

// PropsObject holds a block's props to the one form they are kept in: an
// object. One sent as text (the command line's --set props='{...}') is
// read here, once, into fields; text that holds no object, a number or a
// list is refused. Props used to be kept as whatever JSON came, so text
// wrapped twice was kept as text and every reader saw a block with no
// props. Nothing but an object is kept now, so readers read one.
func PropsObject(fields map[string]any) error {
	v, sent := fields["props"]
	if !sent || v == nil {
		return nil
	}
	props, ok := v.(map[string]any)
	if !ok {
		text, isText := v.(string)
		if !isText {
			raw, _ := json.Marshal(v)
			text = string(raw)
		}
		if json.Unmarshal([]byte(text), &props) != nil {
			return &schema.ValidationError{Problems: map[string]string{"props": `must be an object of the component's props, such as {"label": "Tasks"}, not text, a number or a list`}}
		}
	}
	fields["props"] = props
	return nil
}
