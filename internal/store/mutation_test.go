//go:build unix

package store

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gallowforge/holdfast/internal/fact"
	"github.com/gallowforge/holdfast/internal/policy"
)

// Each test in this file holds a line that a mutation run showed could be
// changed without any test noticing. docs/mutation-testing.md has the run.

// A journal that was changed underneath the store is read again from the
// start even when its size gives nothing away: git can check out a file of
// exactly the same length, and an editor can save one.
func TestAJournalChangedWithoutChangingItsSizeIsReadAgain(t *testing.T) {
	api := func(port string) Event {
		return Event{T: t0, Op: "add", ID: "f-abc234", Fact: &fact.Fact{Claim: "the API listens on port " + port, Created: t0}}
	}
	same := Event{T: t0, Op: "add", ID: "f-def567", Fact: &fact.Fact{Claim: "this line is the same on both branches, word for word", Created: t0}}
	const torn = `{"t":"2026-03-01T09:00:00Z","op":"add","id":"f-ghj`

	tests := []struct {
		name   string
		change func(t *testing.T, d *Dir, path string)
	}{
		{"replaced by a file that ends in the same line", func(t *testing.T, d *Dir, path string) {
			tmp := path + ".new"
			writeFile(t, tmp, line(t, api("9090"))+line(t, same))
			if err := os.Rename(tmp, path); err != nil {
				t.Fatal(err)
			}
		}},
		{"rewritten in place with its lines the other way round", func(t *testing.T, d *Dir, path string) {
			writeFile(t, path, line(t, same)+line(t, api("9090")))
		}},
		{"rewritten in place after a write that was cut short", func(t *testing.T, d *Dir, path string) {
			appendFile(t, path, torn)
			if got := mustGet(t, d, "f-abc234").Claim; got != "the API listens on port 8080" {
				t.Fatalf("with a torn last line the fact reads %q", got)
			}
			writeFile(t, path, line(t, same)+line(t, api("9090"))+torn)
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := newDir(t)
			path := filepath.Join(d.Path(), FactsFile)
			writeFile(t, path, line(t, api("8080"))+line(t, same))
			if got := mustGet(t, d, "f-abc234").Claim; got != "the API listens on port 8080" {
				t.Fatalf("before the change the fact reads %q", got)
			}
			tc.change(t, d, path)

			if got := mustGet(t, d, "f-abc234").Claim; got != "the API listens on port 9090" {
				t.Errorf("after the change the fact reads %q, want what the file now says", got)
			}
			if all := mustFacts(t, d); len(all) != 2 || d.Damaged() != 0 {
				t.Errorf("after the change: %d facts, %d damaged lines; want 2 and 0", len(all), d.Damaged())
			}
		})
	}
}

// A store that cannot write says so. Nothing is reported as done that is not
// in the journal, and what the store knew stays as it was.
func TestAJournalThatCannotBeWrittenIsAnErrorAndChangesNothing(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes everything")
	}
	d := newDir(t)
	first := evidence(fact.Holds, t0)
	proved := mustAdd(t, d, checked(t, "go.mod is there", "file go.mod", t0), &first)
	noted := mustAdd(t, d, note("deploys happen on Fridays", t0), nil)
	for _, name := range []string{FactsFile, EvidenceFile} {
		if err := os.Chmod(filepath.Join(d.Path(), name), 0o444); err != nil {
			t.Fatal(err)
		}
	}

	if err := d.Retract(noted.ID, fact.Retraction{At: at(time.Minute), By: "alex", Reason: "no longer so"}); err == nil {
		t.Error("Retract reported success with a journal it cannot write")
	}
	if err := d.Vouch(noted.ID, "alex", at(time.Minute)); err == nil {
		t.Error("Vouch reported success with a journal it cannot write")
	}
	if err := d.Record([]Proof{{ID: proved.ID, Ev: evidence(fact.Broken, at(time.Minute))}}); err == nil {
		t.Error("Record reported success with a journal it cannot write")
	}
	if _, err := d.Add(note("one more", t0), nil); err == nil {
		t.Error("Add reported success with a journal it cannot write")
	}

	if f := mustGet(t, d, noted.ID); f.Retracted != nil || f.VouchedBy != "" {
		t.Errorf("the note changed all the same: %s", asJSON(t, f))
	}
	if f := mustGet(t, d, proved.ID); f.Last == nil || f.Last.Status != fact.Holds {
		t.Errorf("the proof changed all the same: %s", asJSON(t, f))
	}
	if all := mustFacts(t, d); len(all) != 2 {
		t.Errorf("%d facts, want the 2 from before", len(all))
	}
}

// Unwidened is for a policy nobody approved. The file Init writes says what
// the defaults say and is approved as well, and the approval is why it is in
// force.
func TestAnApprovedPolicyIsNotCalledUnapprovedForSayingOnlyTheDefaults(t *testing.T) {
	d := newDir(t)
	if _, approved, err := d.PolicyText(); err != nil || !approved {
		t.Fatalf("the policy Init wrote: approved %v, %v", approved, err)
	}
	if d.Unwidened() {
		t.Error("a policy that was approved is reported as in force without approval")
	}
}

// Replacing a fact leaves one live fact where there was one, however often
// it is done, so replacements never fill the store.
func TestReplacingAFactOverAndOverNeverFillsTheStore(t *testing.T) {
	m := NewMemory(policy.Default())
	f := mustAdd(t, m, note("the release is 1.0.0", t0), nil)
	for i := 1; i <= MaxFacts/2+1; i++ {
		next := note(fmt.Sprintf("the release is 1.0.%d", i), t0)
		next.Replaces = f.ID
		f = mustAdd(t, m, next, nil)
	}
	live := 0
	for _, f := range mustFacts(t, m) {
		if f.Live() {
			live++
		}
	}
	if live != 1 {
		t.Errorf("%d live facts after replacing one fact again and again, want 1", live)
	}
}
