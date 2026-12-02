// Package findings grades review drills. A finding is a line in FINDINGS.md:
//
//   - handler.go:42: [critical] HMAC compared with == leaks timing; use hmac.Equal
//
// The answer key holds salted hashes of "file:line" (±1 line) for every planted issue, so reading
// the test doesn't reveal the answers. Claude grades the *explanations* during "review judgment problem N".
package findings

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

type Issue struct {
	Severity string   // "critical" | "major" | "minor"
	Hashes   []string // salted hashes of acceptable file:line locations
}

type Finding struct {
	File string
	Line int
	Text string
}

var lineRE = regexp.MustCompile(`^\s*[-*]\s*([\w./-]+):(\d+):\s*(.+)$`)

func Parse(path string) ([]Finding, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Finding
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		m := lineRE.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[2])
		out = append(out, Finding{File: m[1], Line: n, Text: strings.TrimSpace(m[3])})
	}
	return out, sc.Err()
}

func Hash(salt, file string, line int) string {
	h := sha256.Sum256([]byte(salt + "|" + file + ":" + strconv.Itoa(line)))
	return hex.EncodeToString(h[:8])
}

// Grade fails the test unless every critical issue is found, at least minFound issues overall are found,
// and at most maxFalse findings match nothing.
func Grade(t *testing.T, findingsPath, salt string, issues []Issue, minFound, maxFalse int) {
	t.Helper()
	fs, err := Parse(findingsPath)
	if err != nil {
		t.Fatal(err)
	}
	found := make([]bool, len(issues))
	falsePos := 0
	for _, f := range fs {
		if len(f.Text) < 15 {
			t.Errorf("%s:%d: explain the problem and the fix (at least a sentence)", f.File, f.Line)
		}
		h := Hash(salt, f.File, f.Line)
		hit := false
		for i, is := range issues {
			for _, x := range is.Hashes {
				if x == h {
					found[i], hit = true, true
				}
			}
		}
		if !hit {
			falsePos++
		}
	}
	bySev := map[string][2]int{}
	total := 0
	for i, is := range issues {
		c := bySev[is.Severity]
		c[1]++
		if found[i] {
			c[0]++
			total++
		}
		bySev[is.Severity] = c
	}
	summary := fmt.Sprintf("found %d/%d issues (critical %d/%d, major %d/%d, minor %d/%d); %d findings matched nothing",
		total, len(issues), bySev["critical"][0], bySev["critical"][1], bySev["major"][0], bySev["major"][1],
		bySev["minor"][0], bySev["minor"][1], falsePos)
	t.Log(summary)
	if bySev["critical"][0] < bySev["critical"][1] || total < minFound || falsePos > maxFalse {
		t.Fatalf("%s\nneed: every critical, at least %d overall, at most %d unmatched (point at the line where the bug IS)", summary, minFound, maxFalse)
	}
}
