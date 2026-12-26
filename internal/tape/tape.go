// Package tape is what was said between a client and a server, in order, and exactly as it was said.
//
// Everything else in Yamabiko reads a tape: the console shows it, echo answers from it, and check
// compares with it. This package only calculates. It does not know where the messages come from.
package tape

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
)

// Format is the version of the file. A reader refuses a number that it does not know.
const Format = 1

// Voice is who said something.
type Voice string

// The four voices of a tape.
const (
	Client Voice = "client"
	Server Voice = "server"
	Stderr Voice = "stderr" // the log of a server that runs on this computer
	Note   Voice = "note"   // Yamabiko, about the connection
)

// Header is the first line of a tape.
type Header struct {
	Yamabiko int       `json:"yamabiko"`
	Name     string    `json:"name"`
	At       time.Time `json:"at"`
}

// Entry is one thing that somebody said.
type Entry struct {
	N    int       `json:"n"`
	At   time.Time `json:"at"`
	From Voice     `json:"from"`
	// Msg is a JSON-RPC message, with every field that it had, also the ones that no library knows.
	Msg json.RawMessage `json:"msg,omitempty"`
	// Text is what is not a message: a line of a log, or something that should not be there.
	Text string `json:"text,omitempty"`
	HTTP *HTTP  `json:"http,omitempty"`
	// Answers is the N of the request that this answers, and Ms how long it took.
	Answers int     `json:"answers,omitempty"`
	Ms      float64 `json:"ms,omitempty"`
}

// HTTP is what went around a message. It never has a secret: only headers that are known to be
// harmless are kept, and an address loses its query.
type HTTP struct {
	Method  string            `json:"method,omitempty"`
	URL     string            `json:"url,omitempty"`
	Status  int               `json:"status,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

// Message is the part of JSON-RPC that Yamabiko has to understand.
type Message struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
	Result json.RawMessage `json:"result"`
	Error  *Error          `json:"error"`
}

// Error is an error that the other side answered.
type Error struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func (e *Error) Error() string { return fmt.Sprintf("%s (%d)", e.Message, e.Code) }

// Parse reads the message of an entry. A line of a log gives an empty one.
func (e Entry) Parse() Message {
	var m Message
	_ = json.Unmarshal(e.Msg, &m)
	return m
}

// IsRequest is true for what waits for an answer. A notification does not.
func (m Message) IsRequest() bool { return m.Method != "" && hasID(m.ID) }

// IsAnswer is true for a result or an error.
func (m Message) IsAnswer() bool { return m.Method == "" && hasID(m.ID) }

func hasID(id json.RawMessage) bool { return len(id) > 0 && !bytes.Equal(id, []byte("null")) }

// Recorder writes a tape. It is safe to use from many goroutines.
type Recorder struct {
	mu      sync.Mutex
	header  Header
	entries []Entry
	waiting map[string]int // who asked and the id, to the index of the request
	on      func(Entry)
	now     func() time.Time
}

// NewRecorder starts a tape. Every entry goes to on, in order, if there is one.
func NewRecorder(name string, on func(Entry)) *Recorder {
	return &Recorder{
		header:  Header{Yamabiko: Format, Name: name, At: time.Now().UTC()},
		waiting: map[string]int{},
		on:      on,
		now:     time.Now,
	}
}

// Header is the first line of this tape.
func (r *Recorder) Header() Header { return r.header }

// Add puts an entry at the end. If it is an answer, it finds the question. Two clients can use the same
// id at the same time, so whoever knows which entry it answers says it in Answers.
func (r *Recorder) Add(e Entry) Entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	hint := e.Answers
	e.N, e.At, e.Answers = len(r.entries)+1, r.now().UTC(), 0
	switch m := e.Parse(); {
	case m.IsRequest():
		r.waiting[string(e.From)+string(m.ID)] = len(r.entries)
	case m.IsAnswer():
		key := string(other(e.From)) + string(m.ID)
		i, ok := r.waiting[key]
		if hint > 0 && hint < e.N && bytes.Equal(r.entries[hint-1].Parse().ID, m.ID) {
			i, ok = hint-1, true
		}
		if ok {
			if r.waiting[key] == i {
				delete(r.waiting, key)
			}
			e.Answers = r.entries[i].N
			// The clock of Windows can stand still for a moment. Zero would mean that nobody looked at it.
			e.Ms = float64(max(1, e.At.Sub(r.entries[i].At).Microseconds())) / 1000
		}
	}
	r.entries = append(r.entries, e)
	if r.on != nil {
		r.on(e)
	}
	return e
}

// Say adds a line that is not a message.
func (r *Recorder) Say(from Voice, text string) { r.Add(Entry{From: from, Text: text}) }

// Entries is a copy of everything until now.
func (r *Recorder) Entries() []Entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Entry(nil), r.entries...)
}

// Since is a copy of what came after the entry n.
func (r *Recorder) Since(n int) []Entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Entry(nil), r.entries[min(n, len(r.entries)):]...)
}

// Len is the N of the last entry.
func (r *Recorder) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.entries)
}

func other(v Voice) Voice {
	if v == Client {
		return Server
	}
	return Client
}

// Exchange is a question of the client, and its answer.
type Exchange struct {
	Request Entry
	Answer  Entry
	Asked   Message
	Said    Message
}

// Exchanges pairs what the client asked with what the server answered. A question without an answer is
// left out.
func Exchanges(entries []Entry) []Exchange {
	asked := map[int]Entry{}
	var all []Exchange
	for _, e := range entries {
		if e.From == Client {
			asked[e.N] = e
			continue
		}
		if q, ok := asked[e.Answers]; ok && e.Answers > 0 {
			all = append(all, Exchange{Request: q, Answer: e, Asked: q.Parse(), Said: e.Parse()})
		}
	}
	return all
}

// Write puts a tape in a file, one JSON object per line.
func Write(w io.Writer, h Header, entries []Entry) error {
	line := lines(w)
	if err := line.Encode(h); err != nil {
		return err
	}
	for _, e := range entries {
		if err := line.Encode(e); err != nil {
			return err
		}
	}
	return nil
}

// Append gives a function for NewRecorder that writes each entry as it comes.
func Append(w io.Writer, h Header) (func(Entry) error, error) {
	line := lines(w)
	if err := line.Encode(h); err != nil {
		return nil, err
	}
	return func(e Entry) error { return line.Encode(e) }, nil
}

func lines(w io.Writer) *json.Encoder {
	e := json.NewEncoder(w)
	e.SetEscapeHTML(false) // what was said stays readable
	return e
}

// ErrNotATape says that a file is something else.
var ErrNotATape = errors.New("this is not a tape")

// Reader reads a tape, also one that somebody is still writing.
type Reader struct {
	in     *bufio.Reader
	part   []byte // the start of a line that is not complete yet
	last   int
	asked  map[string]int // who asked and the id, to the N of the request
	Header Header
}

// NewReader reads the header.
func NewReader(r io.Reader) (*Reader, error) {
	t := &Reader{in: bufio.NewReader(r), asked: map[string]int{}}
	line, err := t.line()
	if err != nil {
		return nil, ErrNotATape
	}
	if json.Unmarshal(line, &t.Header) != nil || t.Header.Yamabiko == 0 {
		return nil, ErrNotATape
	}
	if t.Header.Yamabiko > Format {
		return nil, fmt.Errorf("this tape has the format %d, and this Yamabiko reads until %d", t.Header.Yamabiko, Format)
	}
	return t, nil
}

// Next is the next entry. At io.EOF there is nothing more for now, and it can be called again later.
func (t *Reader) Next() (Entry, error) {
	var e Entry
	line, err := t.line()
	if err != nil {
		return e, err
	}
	if err := json.Unmarshal(line, &e); err != nil {
		return e, fmt.Errorf("the tape is broken after the entry %d: %w", t.last, err)
	}
	t.fill(&e)
	return e, nil
}

// fill writes what a person leaves out of a tape made by hand: the number, and which question it answers.
func (t *Reader) fill(e *Entry) {
	if e.N == 0 {
		e.N = t.last + 1
	}
	t.last = e.N
	switch m := e.Parse(); {
	case m.IsRequest():
		t.asked[string(e.From)+string(m.ID)] = e.N
	case m.IsAnswer() && e.Answers == 0:
		e.Answers = t.asked[string(other(e.From))+string(m.ID)]
	}
}

func (t *Reader) line() ([]byte, error) {
	for {
		more, err := t.in.ReadBytes('\n')
		t.part = append(t.part, more...)
		// The last line of a file made by hand may not end. Half of an object is never valid.
		if err != nil && !json.Valid(t.part) {
			return nil, err
		}
		line := bytes.TrimSpace(t.part)
		t.part = nil
		if len(line) > 0 {
			return line, nil
		}
	}
}

// Read reads a whole tape.
func Read(r io.Reader) (Header, []Entry, error) {
	t, err := NewReader(r)
	if err != nil {
		return Header{}, nil, err
	}
	var entries []Entry
	for {
		e, err := t.Next()
		if errors.Is(err, io.EOF) {
			return t.Header, entries, nil
		}
		if err != nil {
			return t.Header, entries, err
		}
		entries = append(entries, e)
	}
}
