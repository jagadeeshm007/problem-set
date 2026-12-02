// Package netkit: the networking toolkit an SRE/platform engineer keeps reaching for:
// subnet math (VPC planning) and an L7 load balancer with health checks.
// Use net/netip (not the older net.IP).
package netkit

import "errors"

// ErrNoSpace is returned by FindFreeSubnet when no block fits.
var ErrNoSpace = errors.New("netkit: no free subnet of that size")

// Contains reports whether ip is inside cidr ("10.0.0.0/16", "10.0.3.7").
func Contains(cidr, ip string) (bool, error) {
	// TODO: implement
	return false, nil
}

// Overlaps reports whether two prefixes share any address.
func Overlaps(a, b string) (bool, error) {
	// TODO: implement
	return false, nil
}

// Subnet works like Terraform's cidrsubnet(prefix, newbits, netnum):
// Subnet("10.0.0.0/16", 8, 2) = "10.0.2.0/24". Errors if netnum doesn't fit in newbits
// or the resulting prefix would exceed /32 (IPv4 only).
func Subnet(cidr string, newbits, netnum int) (string, error) {
	// TODO: implement
	return "", nil
}

// UsableHosts returns the usable IPv4 host count: /32 → 1, /31 → 2 (RFC 3021), otherwise 2^(32-p) - 2.
// IPv6 → error.
func UsableHosts(cidr string) (uint64, error) {
	// TODO: implement
	return 0, nil
}

// AWSUsableHosts is the usable count in an AWS VPC subnet: AWS reserves 5 addresses
// (network, router, DNS, future use, broadcast). AWS only allows /16 to /28 → error otherwise.
func AWSUsableHosts(cidr string) (uint64, error) {
	// TODO: implement
	return 0, nil
}

// Summarize merges adjacent and overlapping IPv4 prefixes into the minimal sorted list:
// ["10.0.0.0/25","10.0.0.128/25","10.0.1.0/24"] → ["10.0.0.0/23"].
func Summarize(cidrs []string) ([]string, error) {
	// TODO: implement
	return nil, nil
}

// FindFreeSubnet returns the lowest /prefixLen block inside vpc that overlaps none of used.
func FindFreeSubnet(vpc string, used []string, prefixLen int) (string, error) {
	// TODO: implement
	return "", nil
}
