package mcp

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gallowforge/holdfast/internal/store"
)

// Each test in this file holds a line that a mutation run showed could be
// changed without any test noticing. docs/mutation-testing.md has the run.

// filling is a store whose disk fills up when the test says so: from then on
// it cannot write evidence down.
type filling struct {
	store.Store
	full *atomic.Bool
}

func (f filling) Record(proofs []store.Proof) error {
	if f.full.Load() {
		return errors.New("the disk is full")
	}
	return f.Store.Record(proofs)
}

// A call its client cancelled is not a problem worth a line in the log. A
// fault inside that call still is: the cancellation did not cause it, and
// the person who reads the log has to hear of it.
func TestAFaultInACallThatWasCancelledIsStillLogged(t *testing.T) {
	var full atomic.Bool
	s := open(t, func(srv *Server) {
		srv.Engine.Store = filling{Store: srv.Engine.Store, full: &full}
	})
	s.remember("The API listens on port 8080", "port localhost:8080")
	s.clock.add(time.Minute)
	s.world.hang.Store(true)
	full.Store(true)
	s.write(`{"jsonrpc":"2.0","id":41,"method":"tools/call","params":{"name":"verify","arguments":{}}}` + "\n")
	select {
	case <-s.world.started:
	case <-time.After(wait):
		t.Fatal("the verify never got as far as its check")
	}
	s.notify("notifications/cancelled", map[string]any{"requestId": 41})

	// The client no longer wants an answer, so none is written.
	s.silence()
	if got, want := s.log.String(), "holdfast mcp: verify: the disk is full\n"; got != want {
		t.Errorf("the log is %q, want %q", got, want)
	}
}
