package tape

import (
	"testing"
	"time"
)

func TestAnAnswerHasATimeAlsoWhenTheClockDidNotMove(t *testing.T) {
	r := NewRecorder("fast", nil)
	still := time.Date(2026, 7, 28, 9, 0, 0, 0, time.UTC)
	r.now = func() time.Time { return still }
	r.Add(Entry{From: Client, Msg: []byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}`)})
	if e := r.Add(Entry{From: Server, Msg: []byte(`{"jsonrpc":"2.0","id":1,"result":{}}`)}); e.Ms <= 0 {
		t.Errorf("it took %v ms", e.Ms)
	}
}
