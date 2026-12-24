package engine

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gallowforge/holdfast/internal/fact"
	"github.com/gallowforge/holdfast/internal/sim"
	"github.com/gallowforge/holdfast/internal/store"
)

// Each test in this file holds a line that a mutation run showed could be
// changed without any test noticing. docs/mutation-testing.md has the run.

// The limit on a check is the longest check that is still taken.
func TestRememberTakesACheckOfExactlyTheLongestLength(t *testing.T) {
	b := newBench(t)
	const head = "not contains go.mod "
	check := head + strings.Repeat("z", fact.MaxCheck-len(head))
	if len(check) != fact.MaxCheck {
		t.Fatalf("the test's check is %d characters, want %d", len(check), fact.MaxCheck)
	}
	if v := b.remember("The module file holds no run of z", check); v.Status != fact.Holds {
		t.Errorf("a check of %d characters was stored as %s, want holds", fact.MaxCheck, v.Status)
	}
	_, _, err := b.Remember(context.Background(), Claim{Claim: "One character more", Check: check + "z"})
	if why := refusal(t, err); !strings.Contains(why, "the limit is 1000") {
		t.Errorf("a check of %d characters was refused with %q", fact.MaxCheck+1, why)
	}
}

// When there are more matches than the limit lets through, the ones left out
// are the weakest matches, and among equal matches the ones that hold.
func TestRecallKeepsTheBestMatchesWhenItsLimitCutsTheList(t *testing.T) {
	t.Run("the best match", func(t *testing.T) {
		b := newBench(t)
		b.remember("Ports below 1024 need root", "")
		b.later(time.Second)
		b.remember("The API port is 8080", "port localhost:8080")
		b.later(time.Second)
		b.remember("The API is written in Go", "file go.mod")

		r := b.recall("api port", 1)
		if got, want := claims(r.Facts), "The API port is 8080"; got != want || r.Matched != 3 {
			t.Errorf("with room for one of %d matches the answer is %q, want %q", r.Matched, got, want)
		}
		r = b.recall("api port", 2)
		if got, want := claims(r.Facts), "The API port is 8080 | The API is written in Go"; got != want {
			t.Errorf("with room for two the answer is %q, want %q", got, want)
		}
	})

	t.Run("among equal matches, what needs attention", func(t *testing.T) {
		b := newBench(t)
		b.change(func(w *sim.World) { w.Ports["localhost:5432"] = true })
		b.remember("The database port is 5432", "port localhost:5432")
		b.later(time.Second)
		b.remember("The API port is 8080", "port localhost:8080")

		// The database stops, and a verify writes that down.
		b.later(time.Minute)
		b.change(func(w *sim.World) { w.Ports["localhost:5432"] = false })
		b.verify()

		r := b.recall("port", 1)
		if len(r.Facts) != 1 || r.Facts[0].Claim != "The database port is 5432" || r.Facts[0].Status != fact.Broken {
			t.Errorf("with room for one of two equal matches the answer is %q, want the broken one", claims(r.Facts))
		}
	})
}

// A fact that came with a clone has no proof on this machine yet. Its check
// runs on the first recall, whatever kind of check it is.
func TestRecallProvesAFactThatWasNeverProvedOnThisMachine(t *testing.T) {
	b := newBench(t)
	c, err := fact.ParseCheck("port localhost:8080")
	if err != nil {
		t.Fatal(err)
	}
	b.store.Seed(store.Event{T: start, Op: "add", ID: "f-abc234",
		Fact: &fact.Fact{Claim: "The API listens on port 8080", Check: c, Created: start}})
	if v := b.view("f-abc234"); v.Status != fact.Blocked || v.CheckedAt != nil {
		t.Fatalf("before any check the fact is %s, checked at %v; want blocked and never checked", v.Status, v.CheckedAt)
	}

	r := b.recall("api", 0)
	if len(r.Facts) != 1 {
		t.Fatalf("%d facts recalled, want 1", len(r.Facts))
	}
	if v := r.Facts[0]; v.Status != fact.Holds || !v.Fresh || v.Detail != "localhost:8080 accepts connections" {
		t.Errorf("recalled as %s (fresh %v): %q; want it proved in this call", v.Status, v.Fresh, v.Detail)
	}
}

// A list marked with a call says "checked just now" only for a fact whose
// check ran in that call, and only while the list shows that very proof.
func TestMarkCallsFreshOnlyTheProofTheCallItselfGot(t *testing.T) {
	b := newBench(t)
	ran := b.remember("The API listens on port 8080", "port localhost:8080")
	kept := b.remember("Go is pinned to 1.24", `contains go.mod "go 1.24"`)
	b.later(time.Minute)
	proved := b.verify(ran.ID)
	if len(proved.Facts) != 1 || !proved.Facts[0].Fresh {
		t.Fatalf("the verify came back as %+v", proved.Facts)
	}

	// The call's answer, and beside it a fact as last known that the call
	// never touched.
	l := b.list(false)
	if late := l.Mark(append(proved.Facts, b.view(kept.ID))); late != 0 {
		t.Errorf("Mark = %d, want nothing late", late)
	}
	fresh := map[string]bool{}
	for _, v := range l.Facts {
		fresh[v.ID] = v.Fresh
	}
	if !fresh[ran.ID] {
		t.Error("the fact whose check ran in the call is not marked fresh")
	}
	if fresh[kept.ID] {
		t.Error("a fact whose check did not run in the call is marked fresh")
	}

	// A list that holds no proof of a fact cannot show the call's proof of it.
	at := b.clock.now()
	bare := Listed{Facts: []View{{ID: ran.ID, Claim: ran.Claim, Status: fact.Blocked}}}
	bare.Mark([]View{{ID: ran.ID, Status: fact.Holds, Fresh: true, CheckedAt: &at}})
	if bare.Facts[0].Fresh {
		t.Error("a fact the list has no proof for is marked fresh")
	}
}

// Short words carry meaning in a project ("go", "db", "ci"), so two letters
// are enough to match on. One letter is not, unless it is a digit.
func TestWordsOfTwoLettersAreMatchedOn(t *testing.T) {
	if got, want := strings.Join(tokens("Is the DB on Go 1.24, v 2 or x?"), " "), "db go 1 24 2"; got != want {
		t.Errorf("tokens = %q, want %q", got, want)
	}

	b := newBench(t)
	b.remember("The API is written in Go", "file go.mod")
	b.remember("Deploys happen on Fridays", "")
	if r := b.recall("go", 0); claims(r.Facts) != "The API is written in Go" {
		t.Errorf("recall of \"go\" = %q", claims(r.Facts))
	}
}

// Two words are near when one begins the other: any ending after four
// letters, and at most two more letters after three.
func TestNear(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"port", "ports", true},
		{"listen", "listening", true},
		{"port", "portable", true},
		{"log", "logs", true},
		{"log", "login", true},
		{"log", "logged", false},
		{"go", "got", false},
		{"db", "dbs", false},
		{"port", "sport", false},
		{"deploy", "depend", false},
	} {
		if got := near(tc.a, tc.b); got != tc.want {
			t.Errorf("near(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
		if got := near(tc.b, tc.a); got != tc.want {
			t.Errorf("near(%q, %q) = %v, want %v: the order must not matter", tc.b, tc.a, got, tc.want)
		}
	}
}

// A vouch counts as a confirmation when it gave the note a new life. One
// dated no later than the note itself (a journal merged from another branch
// can hold such a line) did not, and the text does not claim it.
func TestAVouchThatDidNotRestartANoteIsNotCalledAConfirmation(t *testing.T) {
	v := noteView
	v.By, v.VouchedBy = "claude", "alex"
	want := "UNPROVEN  f-dddddd  Deploys happen on Fridays\n" +
		"          a note by claude, 6d old; it has no check, so nothing proves it"
	if got := v.Text(start); got != want {
		t.Errorf("text =\n%s\nwant\n%s", got, want)
	}
}

// The exported document counts a note's age from when it was last vouched
// for, as every other answer does.
func TestTheMarkdownOfAVouchedNoteGivesItsAgeSinceTheVouch(t *testing.T) {
	v := noteView
	v.Created = start.Add(-41 * day)
	l := Listed{Facts: []View{v}, Counts: Counts{Total: 1, Unproven: 1}}
	want := "- **Deploys happen on Fridays** (`f-dddddd`)  \n  a note, 6d old, with no check\n"
	if md := l.Markdown(start); !strings.HasSuffix(md, want) {
		t.Errorf("markdown =\n%s\nwant it to end with\n%s", md, want)
	}
}

// Within one status the newest change comes first, and what changes a note
// is somebody vouching for it.
func TestAListPutsANoteThatWasJustVouchedForBeforeANewerNote(t *testing.T) {
	b := newBench(t)
	older := b.remember("Deploys happen on Fridays", "")
	b.later(day)
	b.remember("The staging box is rebuilt on Sundays", "")
	if got, want := claims(b.list(false).Facts), "The staging box is rebuilt on Sundays | Deploys happen on Fridays"; got != want {
		t.Fatalf("before the vouch the list is %q, want %q", got, want)
	}
	b.later(day)
	if _, err := b.Vouch(older.ID, "alex"); err != nil {
		t.Fatal(err)
	}
	if got, want := claims(b.list(false).Facts), "Deploys happen on Fridays | The staging box is rebuilt on Sundays"; got != want {
		t.Errorf("after the vouch the list is %q, want %q", got, want)
	}
}
