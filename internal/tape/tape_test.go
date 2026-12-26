package tape

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func said(from Voice, msg string) Entry { return Entry{From: from, Msg: []byte(msg)} }

func TestAnAnswerFindsItsQuestion(t *testing.T) {
	r := NewRecorder("shop", nil)
	r.Add(said(Client, `{"jsonrpc":"2.0","id":1,"method":"a"}`))
	r.Add(said(Client, `{"jsonrpc":"2.0","id":"1","method":"b"}`)) // another id: a string
	r.Add(said(Server, `{"jsonrpc":"2.0","id":1,"method":"from the server"}`))
	b := r.Add(said(Server, `{"jsonrpc":"2.0","id":"1","result":{}}`))
	back := r.Add(said(Client, `{"jsonrpc":"2.0","id":1,"result":{}}`))
	a := r.Add(said(Server, `{"jsonrpc":"2.0","id":1,"error":{"code":-1,"message":"no"}}`))
	again := r.Add(said(Server, `{"jsonrpc":"2.0","id":1,"result":{}}`))
	if b.Answers != 2 || back.Answers != 3 || a.Answers != 1 || again.Answers != 0 {
		t.Errorf("they answer %d, %d, %d and %d", b.Answers, back.Answers, a.Answers, again.Answers)
	}
	if x := Exchanges(r.Entries()); len(x) != 2 || x[0].Asked.Method != "b" || x[1].Said.Error.Message != "no" {
		t.Errorf("the exchanges are %+v", x)
	}
}

func TestAFileGivesBackWhatWasSaid(t *testing.T) {
	r := NewRecorder("shop", nil)
	r.Add(said(Client, `{"jsonrpc":"2.0","id":90071992547409931,"method":"a","params":{"html":"<b>&"}}`))
	r.Say(Stderr, "chá 茶")
	var file bytes.Buffer
	if err := Write(&file, r.Header(), r.Entries()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(file.String(), `90071992547409931`) || !strings.Contains(file.String(), `<b>&`) {
		t.Errorf("the file changed what was said:\n%s", file.String())
	}
	h, entries, err := Read(&file)
	if err != nil || h.Name != "shop" || len(entries) != 2 || entries[1].Text != "chá 茶" {
		t.Errorf("it read %+v, %+v, %v", h, entries, err)
	}
}

func TestATapeCanBeReadWhileItIsWritten(t *testing.T) {
	var file bytes.Buffer
	file.WriteString(`{"yamabiko":1,"name":"shop"}` + "\n" + `{"n":1,"from":"server","te`)
	r, err := NewReader(&file)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Next(); !errors.Is(err, io.EOF) {
		t.Fatalf("half of a line gave %v", err)
	}
	file.WriteString(`xt":"hi"}` + "\n")
	if e, err := r.Next(); err != nil || e.Text != "hi" {
		t.Errorf("the whole line gave %+v, %v", e, err)
	}
}

func TestOtherFilesAreRefused(t *testing.T) {
	for _, text := range []string{"", "hello\n", `{"a":1}` + "\n", `{"yamabiko":99,"name":"x"}` + "\n"} {
		if _, _, err := Read(strings.NewReader(text)); err == nil {
			t.Errorf("%q was read as a tape", text)
		}
	}
}

func TestTheLastLineCountsWithoutItsEnd(t *testing.T) {
	const file = `{"yamabiko":1,"name":"a"}
{"from":"client","msg":{"id":1,"method":"ping"}}
{"from":"server","msg":{"id":1,"result":{}}}`
	if _, entries, err := Read(strings.NewReader(file)); err != nil || len(Exchanges(entries)) != 1 {
		t.Errorf("it read %+v, %v", entries, err)
	}
	if _, entries, err := Read(strings.NewReader(file[:len(file)-3])); err != nil || len(entries) != 1 {
		t.Errorf("of half a line it read %+v, %v", entries, err)
	}
}
