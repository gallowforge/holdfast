package proof

import (
	"context"
	"net/netip"
	"testing"
	"time"

	"github.com/gallowforge/holdfast/internal/fact"
	"github.com/gallowforge/holdfast/internal/world"
)

// Each test in this file holds a line that a mutation run showed could be
// changed without any test noticing. docs/mutation-testing.md has the run.

// A command is given ten seconds and every other check five. The world is
// handed a context that ends then, which is what stops a check that hangs.
func TestEveryCheckIsGivenItsOwnTimeLimit(t *testing.T) {
	var left time.Duration
	note := func(ctx context.Context) {
		left = -1
		if end, ok := ctx.Deadline(); ok {
			left = time.Until(end)
		}
	}
	w := &fake{World: machine(),
		dial: func(ctx context.Context) error { note(ctx); return nil },
		run:  func(ctx context.Context) (int, []byte, error) { note(ctx); return 0, []byte("active\n"), nil },
	}
	for _, tc := range []struct {
		line  string
		limit time.Duration
	}{
		{"port db.internal:5432", Timeout},
		{"cmd systemctl is-active docker", CommandTimeout},
		{"says active systemctl is-active docker", CommandTimeout},
	} {
		left = 0
		if ev := Run(bg, w, open(), parse(t, tc.line)); ev.Status != fact.Holds {
			t.Fatalf("%s = %s: %s", tc.line, ev.Status, ev.Detail)
		}
		if left > tc.limit || left < tc.limit-3*time.Second {
			t.Errorf("%s was given %s, want %s", tc.line, left.Round(time.Second), tc.limit)
		}
	}
}

// A resolver may answer without an error and without an address. That is a
// name that does not resolve, not one that resolves to nothing.
func TestANameWithNoAddressesDoesNotResolve(t *testing.T) {
	w := &fake{World: machine(), resolve: func(context.Context) ([]netip.Addr, error) { return nil, nil }}
	for _, line := range []string{"dns example.com", "dns example.com 93.184.216.34"} {
		ev := Run(bg, w, open(), parse(t, line))
		if ev.Status != fact.Broken || ev.Detail != "example.com does not resolve: no addresses" {
			t.Errorf("%s = %s: %q", line, ev.Status, ev.Detail)
		}
	}
	ev := Run(bg, w, open(), parse(t, "not dns example.com"))
	if ev.Status != fact.Holds || ev.Detail != "example.com does not resolve: no addresses" {
		t.Errorf("not dns example.com = %s: %q", ev.Status, ev.Detail)
	}
}

// Evidence lists up to four addresses, and counts the rest from the fifth on.
func TestFourAddressesAreListedWhole(t *testing.T) {
	w := machine()
	w.Names["four.test"] = addrs("192.0.2.1", "192.0.2.2", "192.0.2.3", "192.0.2.4")
	w.Names["five.test"] = addrs("192.0.2.1", "192.0.2.2", "192.0.2.3", "192.0.2.4", "192.0.2.5")
	for line, want := range map[string]string{
		"dns four.test": "four.test resolves to 192.0.2.1, 192.0.2.2, 192.0.2.3, 192.0.2.4",
		"dns five.test": "five.test resolves to 192.0.2.1, 192.0.2.2, 192.0.2.3, 192.0.2.4, and 1 more",
	} {
		if ev := Run(bg, w, open(), parse(t, line)); ev.Status != fact.Holds || ev.Detail != want {
			t.Errorf("%s = %s: %q\nwant %q", line, ev.Status, ev.Detail, want)
		}
	}
}

// The limit on a file to fingerprint is the largest file that still is.
func TestAFileOfExactlyTheLargestSizeIsFingerprinted(t *testing.T) {
	size := int64(MaxHash)
	w := &fake{World: machine(), stat: func(string) (world.FileInfo, error) {
		return world.FileInfo{Exists: true, Regular: true, Size: size, ModTime: noon}, nil
	}}
	check := parse(t, "unchanged LICENSE "+sum("MIT"))
	if ev := Run(bg, w, open(), check); ev.Status != fact.Holds {
		t.Errorf("a file of %d bytes = %s: %q", size, ev.Status, ev.Detail)
	}
	size++
	if ev := Run(bg, w, open(), check); ev.Status != fact.Blocked || ev.Detail != "LICENSE is larger than 1 GiB" {
		t.Errorf("a file of %d bytes = %s: %q", size, ev.Status, ev.Detail)
	}
}
