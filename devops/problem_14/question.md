# Problem 14 — Cloud IAM Deep Dive: Write an AWS Policy Evaluator + a Least-Privilege Policy

**DevOps Day 7 · Hard · ~2h**

## Why this one is for you
IAM is where cloud incidents and security reviews live, and it's the core of the AWS certs beyond Cloud Practitioner
(which you have). Implementing the evaluation logic yourself is the fastest way to *really* understand explicit deny,
`NotAction`, wildcards and condition semantics. Then you write a production least-privilege policy and test it.

## Part A — `src/iam.go`
`StringOrSlice.UnmarshalJSON`, `Parse` (validation), `Evaluate` (rules in the doc comment).
Real AWS adds SCPs, permission boundaries, resource policies and session policies. Explicit deny wins in all of them;
the stretch goals cover that.

## Part B — `src/policies/orders-app.json`
The `orders` service (on EKS via IRSA, problem 9) needs exactly:
- read and write objects under `s3://acme-orders/uploads/` (no delete), and list the bucket **only** for prefixes under `uploads/`
- read (only) secrets named `orders/*` in `ap-south-1`, account `123456789012`
- `kms:Decrypt` on keys in `ap-south-1` of that account
- **explicit deny** of any request where `aws:SecureTransport` is `false`
- never `*` or `s3:*` as an allowed action

The test judges your policy **with your evaluator** against 14 allow/deny cases.

## Concepts
Evaluation logic (explicit deny → allow → implicit deny) · identity vs resource policies · SCPs & permission boundaries ·
`Action`/`NotAction`, `Resource`/`NotResource` · condition operators and key semantics (AND across, OR within) ·
ARNs · `aws:SecureTransport`, `aws:SourceIp`, `aws:RequestedRegion`, `s3:prefix` · glob matching ·
GCP comparison: roles bound to members on the resource hierarchy (org → folder → project), allow + deny policies

<details><summary>Hint — glob matching</summary>

A small recursive or DP matcher for `*` and `?` is ~15 lines. Lowercase both sides for actions only. Don't use
`path.Match` (`*` stops at `/`) or regexps built from unescaped input.
</details>

<details><summary>Hint — ListBucket with a prefix</summary>

`s3:ListBucket` targets the **bucket** ARN (`arn:aws:s3:::acme-orders`), not objects. Restrict it with
`"Condition": {"StringLike": {"s3:prefix": ["uploads/*"]}}`.
</details>

## Interview drill
1. An admin user gets AccessDenied in a member account. List 4 places a deny can come from.
2. Why is `NotAction` + `Allow` dangerous?
3. Cross-account access: what has to be true on both sides? (trust policy + identity policy)
4. How would you find unused permissions? (IAM Access Analyzer, last-accessed data, CloudTrail)
5. GCP: primitive vs predefined vs custom roles; what's a service account key and why avoid it? (Workload Identity)

## Stretch
- Add permission boundaries: the effective permission is the intersection of the identity policy and the boundary.
- Support `...IfExists` operators and `ForAllValues:`/`ForAnyValue:` set operators.
