package review

import (
	"testing"

	"judgment/internal/findings"
)

// Answer key: salted hashes, so reading this file doesn't give the answers away.
var issues = []findings.Issue{
	{Severity: "critical", Hashes: []string{"5438feb0db973ca8", "08fb9c97101ce653", "d7ba65949de514c7"}},
	{Severity: "critical", Hashes: []string{"4a52078b3abb6d3b", "d586d1fc8fe71d64", "dfafcda271e7b971"}},
	{Severity: "critical", Hashes: []string{"6cc7ae5cd5f58ae7"}},
	{Severity: "critical", Hashes: []string{"8f7f377d9f4e8151", "3e85e0013fd947f1"}},
	{Severity: "critical", Hashes: []string{"bd454d20bbba2b3c", "7e6dd816607be77f", "f6233098384fe91e"}},
	{Severity: "critical", Hashes: []string{"40aaea0cde17961f"}},
	{Severity: "major", Hashes: []string{"8de152d58996ef8b", "7545119a7a383feb", "24e1c1740e108e0f"}},
	{Severity: "major", Hashes: []string{"673a20d403a820fc", "2b6068c0acb3c046"}},
	{Severity: "major", Hashes: []string{"bd7d5da1d20c8650"}},
	{Severity: "major", Hashes: []string{"fe53c66c420f1a7a"}},
	{Severity: "minor", Hashes: []string{"91345a37d0819406"}},
	{Severity: "minor", Hashes: []string{"f8960a1263517fb7"}},
	{Severity: "minor", Hashes: []string{"4a2b8b436786f1af"}},
}

func TestFindings(t *testing.T) {
	findings.Grade(t, "FINDINGS.md", "j2-53c234", issues, 9, 3)
}
