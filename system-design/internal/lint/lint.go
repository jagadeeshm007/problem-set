// Package lint checks that a DESIGN.md has the shape of a complete system-design answer. It can't judge
// whether the design is GOOD (Claude does that in "review design N"), only that nothing is missing.
package lint

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Sections every design must have (matched by "## <n>." prefix) and their minimum word counts.
var Sections = []struct {
	Num, Name string
	MinWords  int
}{
	{"1", "Requirements", 60},
	{"2", "Capacity estimates", 40},
	{"3", "API", 20},
	{"4", "Data model", 30},
	{"5", "High-level design", 60},
	{"6", "Deep dives", 150},
	{"7", "Scaling & bottlenecks", 60},
	{"8", "Failure modes & reliability", 60},
	{"9", "Trade-offs & alternatives", 50},
	{"10", "Observability & operations", 40},
}

var (
	comments = regexp.MustCompile(`(?s)<!--.*?-->`)
	heading  = regexp.MustCompile(`(?m)^## (\d+)\.`)
	number   = regexp.MustCompile(`\d[\d,.]*\s*(k|K|M|B|G|T|ms|s|%|/s|QPS|qps|RPS|rps|GB|TB|MB|KB|PB|bytes|x|×)`)
	arrow    = regexp.MustCompile(`-->|->|→|==>`)
	bullet   = regexp.MustCompile(`(?m)^\s*[-*] `)
)

// Topic is satisfied if ANY of its alternatives appears (case-insensitive).
type Topic []string

func Check(t *testing.T, path string, topics []Topic) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doc := comments.ReplaceAllString(string(raw), "")
	locs := heading.FindAllStringSubmatchIndex(doc, -1)
	body := map[string]string{}
	for i, l := range locs {
		end := len(doc)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		body[doc[l[2]:l[3]]] = doc[l[1]:end]
	}
	for _, s := range Sections {
		b, ok := body[s.Num]
		if !ok {
			t.Errorf("missing section \"## %s. %s\"", s.Num, s.Name)
			continue
		}
		if n := len(strings.Fields(b)); n < s.MinWords {
			t.Errorf("section %s (%s): %d words, need at least %d", s.Num, s.Name, n, s.MinWords)
		}
	}
	if n := len(number.FindAllString(body["2"], -1)); n < 5 {
		t.Errorf("capacity estimates: found %d numbers with units (QPS, GB, ms, …), need at least 5: show the math", n)
	}
	if !strings.Contains(body["5"], "```") || len(arrow.FindAllString(body["5"], -1)) < 4 {
		t.Error("high-level design: add a diagram in a ``` block (mermaid or ASCII) with at least 4 arrows")
	}
	if n := len(bullet.FindAllString(body["9"], -1)); n < 3 {
		t.Errorf("trade-offs: %d bullets, need at least 3 (\"chose X over Y because …; cost: …\")", n)
	}
	if n := len(bullet.FindAllString(body["8"], -1)); n < 4 {
		t.Errorf("failure modes: %d bullets, need at least 4 (what fails → impact → mitigation)", n)
	}
	lower := strings.ToLower(doc)
	for _, tp := range topics {
		hit := false
		for _, alt := range tp {
			hit = hit || strings.Contains(lower, strings.ToLower(alt))
		}
		if !hit {
			t.Errorf("not addressed: %s", strings.Join(tp, " / "))
		}
	}
}
