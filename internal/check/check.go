// Package check asks a server what a tape asked, and compares the answers.
package check

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/Joaopedroaquino/yamabiko/internal/client"
	"github.com/Joaopedroaquino/yamabiko/internal/tape"
)

// Verdict is what happened to one question.
type Verdict string

// Skipped is for a question that Yamabiko cannot ask alone, because a person answered in the middle.
const (
	Same      Verdict = "same"
	Different Verdict = "different"
	Skipped   Verdict = "skipped"
)

// Result is one question of the tape, and what changed in its answer.
type Result struct {
	N       int          `json:"n"`
	Method  string       `json:"method"`
	What    string       `json:"what,omitempty"`
	Verdict Verdict      `json:"verdict"`
	Changes []Difference `json:"changes,omitempty"`
	Ms      float64      `json:"ms,omitempty"`
}

// Difference is a place in the answer. Was is nil for something new, and Is for something that is gone.
type Difference struct {
	Path string `json:"path"`
	Was  any    `json:"was,omitempty"`
	Is   any    `json:"is,omitempty"`
}

// How is what counts as different.
type How struct {
	Shape  bool     // only the fields and their types matter, and not the values
	Ignore []string // paths, where * is one part
}

// Asker is a server. A client.Session is one.
type Asker interface {
	Request(ctx context.Context, method string, params json.RawMessage) (client.Answer, error)
}

var asked = []string{
	"tools/list", "tools/call", "resources/list", "resources/templates/list", "resources/read", "prompts/list", "prompts/get",
}

// Run asks everything again, in order. The error is for a server that is not there any more.
func Run(ctx context.Context, server Asker, entries []tape.Entry, how How, each func(Result)) error {
	for _, x := range tape.Exchanges(entries) {
		if !slices.Contains(asked, x.Asked.Method) {
			continue
		}
		r := Result{N: x.Request.N, Method: x.Asked.Method, What: what(x.Asked.Params)}
		if withPerson(x) {
			r.Verdict = Skipped
			each(r)
			continue
		}
		a, err := server.Request(ctx, x.Asked.Method, without(x.Asked.Params, "_meta"))
		if err != nil {
			return fmt.Errorf("%s %s: %w", r.Method, r.What, err)
		}
		r.Ms = a.Ms
		r.Changes = Compare(answer(x.Said.Result, x.Said.Error), answer(a.Result, a.Error), how)
		r.Verdict = Same
		if len(r.Changes) > 0 {
			r.Verdict = Different
		}
		each(r)
	}
	return nil
}

// without takes a field out. The meta of a question says who asked it that time, and in which version.
func without(params json.RawMessage, field string) json.RawMessage {
	var p map[string]json.RawMessage
	if json.Unmarshal(params, &p) != nil {
		return params
	}
	delete(p, field)
	b, _ := json.Marshal(p)
	return b
}

func withPerson(x tape.Exchange) bool {
	var asked struct {
		Responses json.RawMessage `json:"inputResponses"`
	}
	var said struct {
		Type string `json:"resultType"`
	}
	_ = json.Unmarshal(x.Asked.Params, &asked)
	_ = json.Unmarshal(x.Said.Result, &said)
	return asked.Responses != nil || said.Type == "input_required"
}

func what(params json.RawMessage) string {
	var p struct{ Name, URI string }
	_ = json.Unmarshal(params, &p)
	return p.Name + p.URI
}

// answer is what matters in an answer. The rest is about the transport or the version of the protocol.
func answer(result json.RawMessage, err *tape.Error) any {
	if err != nil {
		return map[string]any{"error": map[string]any{"code": json.Number(strconv.Itoa(err.Code)), "message": err.Message}}
	}
	d := json.NewDecoder(bytes.NewReader(result))
	d.UseNumber()
	var v any
	_ = d.Decode(&v)
	if m, ok := v.(map[string]any); ok {
		for _, k := range []string{"_meta", "resultType", "ttlMs", "cacheScope"} {
			delete(m, k)
		}
	}
	return v
}

// Compare finds every place where two answers are different.
func Compare(was, is any, how How) []Difference {
	var found []Difference
	add := func(at string, was, is any) {
		for _, pattern := range how.Ignore {
			// path.Match stops at a slash, so that a * is one part.
			if ok, _ := path.Match(slashes(pattern), slashes(at)); ok {
				return
			}
		}
		found = append(found, Difference{at, was, is})
	}
	var walk func(at string, was, is any)
	walk = func(at string, was, is any) {
		switch w := was.(type) {
		case map[string]any:
			i, ok := is.(map[string]any)
			if !ok {
				add(at, was, is)
				return
			}
			names := slices.Sorted(maps.Keys(w))
			for name := range i {
				if _, ok := w[name]; !ok {
					names = append(names, name)
				}
			}
			slices.Sort(names)
			for _, name := range names {
				before, had := w[name]
				now, has := i[name]
				if here := strings.TrimPrefix(at+"."+name, "."); had && has {
					walk(here, before, now)
				} else {
					add(here, before, now)
				}
			}
		case []any:
			i, ok := is.([]any)
			if !ok {
				add(at, was, is)
				return
			}
			if how.Shape { // a list can have more or less, but the first says what is in it
				w, i = w[:min(len(w), 1)], i[:min(len(i), 1)]
				if len(w) != len(i) {
					return
				}
			}
			for n := range max(len(w), len(i)) {
				here := at + "[" + strconv.Itoa(n) + "]"
				switch {
				case n >= len(i):
					add(here, w[n], nil)
				case n >= len(w):
					add(here, nil, i[n])
				default:
					walk(here, w[n], i[n])
				}
			}
		default:
			if how.Shape && fmt.Sprintf("%T", was) == fmt.Sprintf("%T", is) {
				return
			}
			if fmt.Sprintf("%T %v", was, was) != fmt.Sprintf("%T %v", is, is) {
				add(at, was, is)
			}
		}
	}
	walk("", was, is)
	return found
}

func slashes(at string) string {
	return strings.NewReplacer("[*]", "/*", ".", "/", "[", "/", "]", "").Replace(at)
}
