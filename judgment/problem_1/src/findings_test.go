package review

import (
	"testing"

	"judgment/internal/findings"
)

// Answer key: salted hashes, so reading this file doesn't give the answers away.
var issues = []findings.Issue{
	{Severity: "critical", Hashes: []string{"5bf9fe7e8157d284", "8f766e7a4dbdc222", "1adca011cb13cfc1"}},
	{Severity: "critical", Hashes: []string{"1adca011cb13cfc1", "59af451e3cc19d25", "923b4b34fad7ccd7", "a53422708ced8ef1"}},
	{Severity: "critical", Hashes: []string{"3fec46ea799ea5bf", "2ad5c3e91130be3b", "7459f92016365141", "25b856130668a038", "dcd160f4fb05aa32", "d19855587d1c0c01"}},
	{Severity: "critical", Hashes: []string{"33a19a7ab4832dbe", "a2c4b86c2f047d14"}},
	{Severity: "critical", Hashes: []string{"103511f2fad3b6c0", "6ae86bc4a7876963", "c956ac298845b502"}},
	{Severity: "critical", Hashes: []string{"54bafd61a2f69faa", "1f9e04c205a34b1b", "af3707beb0365d54"}},
	{Severity: "major", Hashes: []string{"73f31ae6439ad0ad"}},
	{Severity: "major", Hashes: []string{"1c32bc25b0fcafce", "232b2e777aff1357"}},
	{Severity: "major", Hashes: []string{"7459f92016365141"}},
	{Severity: "major", Hashes: []string{"24127bde0ca2238d", "28cea35b69a1f055"}},
	{Severity: "major", Hashes: []string{"12aad4b7137a80fb", "3789af0d0f0d5bfd"}},
	{Severity: "minor", Hashes: []string{"92aa1ba1527bab6e"}},
}

func TestFindings(t *testing.T) {
	findings.Grade(t, "FINDINGS.md", "j1-c9e2a7", issues, 8, 3)
}
