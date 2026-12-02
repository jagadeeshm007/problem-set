# Problem 12 — Networking for SREs: Subnet Math + an L7 Load Balancer (Go)

**DevOps Day 6 · Hard · ~2h**

## Why this one is for you
VPC/subnet planning on AWS and GCP, "why can't this pod reach that service", and "design a load balancer" all
need networking fundamentals at your fingertips. This problem uses your strongest tool, Go, to make the theory concrete.

## Part A — `src/cidr.go`
`Contains`, `Overlaps`, `Subnet` (= Terraform's `cidrsubnet`), `UsableHosts`, `AWSUsableHosts` (AWS reserves 5 IPs and allows /16–/28),
`Summarize` (route aggregation), `FindFreeSubnet` (IPAM). Use **`net/netip`** (`ParsePrefix`, `Masked`, `Addr.Next`, `As4`).

## Part B — `src/balancer.go`
An `http.Handler` reverse proxy: round robin over healthy backends, passive + active health checks,
safe retries only for idempotent methods, 502 vs 503 semantics, `X-Forwarded-For`. `httputil.ReverseProxy` is allowed
(set its `ErrorHandler` and `Transport`), or write the proxying yourself with `http.Client`.

## Concepts
CIDR/prefix math, bit operations on IPv4 as uint32 · RFC 1918 ranges · AWS/GCP subnet rules ·
L4 vs L7 load balancing · health checks (active vs passive, outlier detection) · idempotency & retries ·
`X-Forwarded-For` / `Forwarded` · `atomic` counters for round robin · `httputil.ReverseProxy`

<details><summary>Hint — Subnet</summary>

```go
p, _ := netip.ParsePrefix(cidr); p = p.Masked()
bits := p.Bits() + newbits
base := binary.BigEndian.Uint32(p.Addr().AsSlice())
n := base | uint32(netnum)<<(32-bits)
```
</details>

<details><summary>Hint — Summarize</summary>

Sort by address and then by length. Drop prefixes contained in the previous one. Then repeatedly merge pairs
`x/n` + `y/n` where `x` is aligned to `/n-1` and `y` is the next block, until nothing changes.
</details>

## Interview drill (networking is a classic SRE round)
1. What happens, step by step, when you `curl https://api.example.com` from a pod? (DNS via CoreDNS → TCP handshake → TLS → kube-proxy/iptables or IPVS/eBPF → pod)
2. TCP three-way handshake; what are TIME_WAIT and CLOSE_WAIT, and which one points to an application bug?
3. L4 (NLB) vs L7 (ALB/Envoy): when do you need each? What's connection draining?
4. Why does a GCP/AWS VPC need non-overlapping CIDRs for peering? How would you plan CIDRs for 30 EKS clusters?
5. MTU/fragmentation issues across VPNs: symptoms and fixes.
6. How do Kubernetes Services work at the packet level (ClusterIP DNAT, conntrack)?

## Stretch
- Least-connections and EWMA-latency ("peak EWMA") balancing.
- IPv6 support in `Summarize`/`Subnet`.
- Add a circuit breaker per backend (Go problem 11).
