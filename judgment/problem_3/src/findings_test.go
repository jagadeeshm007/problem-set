package review

import (
	"testing"

	"judgment/internal/findings"
)

// Answer key: salted hashes, so reading this file doesn't give the answers away.
var issues = []findings.Issue{
	{Severity: "critical", Hashes: []string{"299f8db6b379fd0c", "b623951391c800a2"}},
	{Severity: "critical", Hashes: []string{"e94ee43f0ac20977"}},
	{Severity: "critical", Hashes: []string{"9078efcaea5c4843"}},
	{Severity: "critical", Hashes: []string{"65e89ceec34c1b50", "05199210529b4fdb"}},
	{Severity: "critical", Hashes: []string{"5c9b3182b9661d18", "e89aa30b6def8211"}},
	{Severity: "critical", Hashes: []string{"86871152b3eeb8ec", "ff126bade9fe7e34", "205473c4b276d080", "7fd4d65b90f69749", "d2a944a41c8336b3", "8b757529f9f0883c"}},
	{Severity: "critical", Hashes: []string{"462aeea187732c67", "85bbfa67080cf13c", "2f5b56a0b8029b67"}},
	{Severity: "major", Hashes: []string{"01967be6c868d14d"}},
	{Severity: "major", Hashes: []string{"e6c0bef363e07532", "56933836760121e8"}},
	{Severity: "major", Hashes: []string{"f3765d084ada5cd0", "995b149ae50a553e", "252e7fcdcf939bd7"}},
	{Severity: "major", Hashes: []string{"5ff660243cffaea0", "7a02847826c8eb92", "3f42f61f8c5f7a99"}},
	{Severity: "major", Hashes: []string{"f74457065d3f73b2"}},
	{Severity: "minor", Hashes: []string{"a31446f96aff6332", "0be4902d2bdf3686"}},
}

func TestFindings(t *testing.T) {
	findings.Grade(t, "FINDINGS.md", "j3-1121cf", issues, 9, 3)
}
