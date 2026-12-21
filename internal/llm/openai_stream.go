package llm

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// Streamer is a provider that can say its reply as it comes. on gets each
// piece in order; the whole reply comes back as usual, tool calls
// included, so a turn runs the same way whether it streamed or not.
type Streamer interface {
	Stream(ctx context.Context, req Request, on func(Delta)) (*Response, error)
}

// Delta is one piece of a streamed reply: some of its text, or the name of
// a tool the model has begun to call. The name is known well before the
// arguments have all arrived, so a page can show the step while the model
// is still writing what it wants; the call itself comes with the Response.
type Delta struct {
	Text string
	Call string
}

// oaCallPiece is a piece of one tool call: which call it is of, and what
// more of its id, name or arguments has come.
type oaCallPiece struct {
	Index    int    `json:"index"`
	ID       string `json:"id"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// oaChunk is one server-sent piece of a streamed completion.
type oaChunk struct {
	Choices []struct {
		Delta struct {
			Content   string        `json:"content"`
			ToolCalls []oaCallPiece `json:"tool_calls"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// Stream asks for the completion as server-sent events and hands each
// piece of text on as it arrives. Tool calls come in pieces too, by index,
// and are put back together here.
func (o *OpenAI) Stream(ctx context.Context, req Request, on func(Delta)) (*Response, error) {
	body := o.body(req)
	body.Stream = true
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	resp, err := o.send(ctx, payload, true) // openai_send.go
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	out := &Response{}
	var text strings.Builder
	calls := callPieces{calls: map[int]*ToolCall{}, args: map[int]*strings.Builder{}}
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64<<10), 8<<20)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var chunk oaChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if chunk.Error != nil {
			return nil, fmt.Errorf("model server: %s", chunk.Error.Message)
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		c := chunk.Choices[0]
		if c.Delta.Content != "" {
			text.WriteString(c.Delta.Content)
			if on != nil {
				on(Delta{Text: c.Delta.Content})
			}
		}
		for _, tc := range c.Delta.ToolCalls {
			calls.add(tc, on)
		}
		if c.FinishReason != "" {
			out.StopReason = c.FinishReason
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("the model's reply broke off: %w", err)
	}
	out.Text = text.String()
	out.ToolCalls = calls.whole()
	return out, nil
}

// callPieces are the tool calls of a streamed reply as they come, by
// index, in the order each was first seen.
type callPieces struct {
	calls map[int]*ToolCall
	args  map[int]*strings.Builder
	order []int
}

// add takes one more piece, and says a call's name the first time it has one.
func (p *callPieces) add(tc oaCallPiece, on func(Delta)) {
	call, ok := p.calls[tc.Index]
	if !ok {
		call = &ToolCall{}
		p.calls[tc.Index], p.args[tc.Index] = call, &strings.Builder{}
		p.order = append(p.order, tc.Index)
	}
	if tc.ID != "" {
		call.ID = tc.ID
	}
	if tc.Function.Name != "" {
		named := call.Name != ""
		call.Name += tc.Function.Name
		if !named && on != nil {
			on(Delta{Call: call.Name})
		}
	}
	p.args[tc.Index].WriteString(tc.Function.Arguments)
}

// whole is the calls put back together: no arguments is an empty object,
// and a call the server gave no id has one made from its place.
func (p *callPieces) whole() []ToolCall {
	var out []ToolCall
	for _, i := range p.order {
		a := strings.TrimSpace(p.args[i].String())
		if a == "" {
			a = "{}"
		}
		call := *p.calls[i]
		if call.ID == "" {
			call.ID = fmt.Sprintf("call_%d", i)
		}
		call.Args = json.RawMessage(a)
		out = append(out, call)
	}
	return out
}
