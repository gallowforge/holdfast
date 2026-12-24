package policy

import (
	"strings"
	"testing"

	"github.com/gallowforge/holdfast/internal/fact"
)

// Each test in this file holds a line that a mutation run showed could be
// changed without any test noticing. docs/mutation-testing.md has the run.

// A line of a policy file may be long: a command with many arguments, or a
// comment someone pasted. It is read whole up to a mebibyte.
func TestParseReadsALineOfAHundredKibibytes(t *testing.T) {
	p := mustParse(t, "# "+strings.Repeat("x", 100<<10)+"\nnet public\n")
	if len(p.Net) != 1 || p.Net[0].Class != "public" {
		t.Errorf("the rule after a long line was read as %s", dump(p))
	}
	if p, err := Parse("# " + strings.Repeat("x", 1<<20) + "\nnet public\n"); err == nil {
		t.Errorf("a line over a mebibyte was read: %s", dump(p))
	}
}

// Within leaves a refusal alone when it is exactly as long as the room it is
// given, and keeps the line to paste for as long as the reason beside it has
// the sixty characters it needs.
func TestWithinAtTheEdgesOfItsRoom(t *testing.T) {
	count := func(s string) int { return len([]rune(s)) }

	short := &Blocked{Why: "/etc/hosts is outside", Fix: "holdfast allow files /etc"}
	if got := short.Within(count(short.Error())); got != short {
		t.Errorf("a refusal of exactly the room it has was rewritten: %q", got.Error())
	}

	// A folder whose line leaves the reason exactly sixty characters of a
	// line of evidence, and one a character longer.
	folder := "/srv/" + strings.Repeat("a", fact.MaxDetail-leastWhy-count(told+"holdfast allow files /srv/"))
	got := Outside(folder+"/notes.txt", folder).Within(fact.MaxDetail)
	if got.Fix != "holdfast allow files "+folder || count(got.Why) != leastWhy || count(got.Error()) != fact.MaxDetail {
		t.Errorf("with room for exactly %d characters of reason: %d of reason, the line %q", leastWhy, count(got.Why), got.Fix)
	}
	folder += "a"
	got = Outside(folder+"/notes.txt", folder).Within(fact.MaxDetail)
	if !strings.HasPrefix(got.Fix, "by hand only. ") || count(got.Error()) != fact.MaxDetail {
		t.Errorf("with room for %d characters of reason the line is still suggested: %q", leastWhy-1, got.Error())
	}
}

func TestShortenAtItsEdges(t *testing.T) {
	const path = "/srv/projects/atlas/data/notes.txt" // 34 characters
	for _, tc := range []struct {
		name, in string
		n        int
		want     string
	}{
		{"a reason that ends in a space", path + " is outside ", 36, "/srv/projec…ta/notes.txt is outside "},
		{"two words as long as each other: the first gives way", "/srv/projects/atlas-one is not /srv/projects/atlas-two", 50,
			"/srv/proj…atlas-one is not /srv/projects/atlas-two"},
		{"a word left with exactly twelve characters", path + " is outside the folders the policy allows", 53,
			"/srv/…es.txt is outside the folders the policy allows"},
		{"a word that would be left with eleven", path + " is outside the folders the policy allows", 52,
			"/srv/projects/atlas/data/… folders the policy allows"},
	} {
		got := shorten(tc.in, tc.n)
		if got != tc.want {
			t.Errorf("%s: shorten(%q, %d) =\n%q, want\n%q", tc.name, tc.in, tc.n, got, tc.want)
		}
		if n := len([]rune(got)); n != tc.n {
			t.Errorf("%s: %d runes, want %d", tc.name, n, tc.n)
		}
	}
}

// Brackets around a host are dropped only as a pair, the way an IPv6 address
// is written in a URL. Half a pair is part of the name, and such a name is
// no host that a rule allows.
func TestHalfAPairOfBracketsIsNotDropped(t *testing.T) {
	p := mustParse(t, "net example.co ::1\n")
	for _, host := range []string{"[example.com", "example.com]", "[::1", "::1]"} {
		if got := verdict(t, p.Host(host)); got == allowed {
			t.Errorf("Host(%q) is allowed by a rule for another name", host)
		}
	}
	if got := verdict(t, p.Host("[::1]")); got != allowed {
		t.Errorf("Host(%q) = %s, want it allowed", "[::1]", got)
	}
}

// A refusal of exactly the length of a line of evidence still carries its
// line to paste; one character more and none is suggested.
func TestACommandWhoseRefusalIsExactlyALineOfEvidenceKeepsItsLine(t *testing.T) {
	p := mustParse(t, "")
	word := func(n int) string { return strings.Repeat("x", n-1) + "'" }
	refusal := func(n int) (string, string) {
		got := verdict(t, p.Command([]string{"python", "-c", word(n)}))
		_, fix, _ := strings.Cut(got, told)
		return got, fix
	}
	const n = 95
	got, fix := refusal(n)
	if len([]rune(got)) != fact.MaxDetail {
		t.Fatalf("the refusal is %d characters; the test needs exactly %d:\n%s", len([]rune(got)), fact.MaxDetail, got)
	}
	if want := "holdfast allow cmd python -c " + shellWord(word(n)); fix != want {
		t.Errorf("the line is %q, want %q", fix, want)
	}
	if _, fix := refusal(n + 1); fix != longFix {
		t.Errorf("one character more and the line is %q, want none", fix)
	}
}
