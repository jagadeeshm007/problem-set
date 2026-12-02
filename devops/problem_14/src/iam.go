// Package iam evaluates AWS IAM identity policies, a simplified but faithful version of the
// real algorithm: explicit Deny > Allow > implicit deny.
package iam

import "errors"

// ErrInvalidPolicy wraps every Parse error.
var ErrInvalidPolicy = errors.New("iam: invalid policy")

// Decision is the evaluation result.
type Decision int

const (
	ImplicitDeny Decision = iota // nothing allowed it
	Allow
	ExplicitDeny // a Deny statement matched: wins over everything
)

func (d Decision) String() string { return [...]string{"ImplicitDeny", "Allow", "ExplicitDeny"}[d] }

// StringOrSlice accepts both "s3:GetObject" and ["s3:GetObject", "s3:PutObject"] in JSON.
type StringOrSlice []string

// TODO: implement UnmarshalJSON on *StringOrSlice.

// Statement is one policy statement. Condition is operator -> key -> values,
// e.g. {"StringEquals": {"aws:RequestedRegion": ["ap-south-1"]}}.
type Statement struct {
	Sid         string                              `json:"Sid"`
	Effect      string                              `json:"Effect"`
	Action      StringOrSlice                       `json:"Action"`
	NotAction   StringOrSlice                       `json:"NotAction"`
	Resource    StringOrSlice                       `json:"Resource"`
	NotResource StringOrSlice                       `json:"NotResource"`
	Condition   map[string]map[string]StringOrSlice `json:"Condition"`
}

// Policy is an IAM policy document.
type Policy struct {
	Version   string      `json:"Version"`
	Statement []Statement `json:"Statement"`
}

// Parse decodes and validates a policy. Errors (all wrapping ErrInvalidPolicy):
//   - invalid JSON, Version != "2012-10-17", Effect not Allow/Deny
//   - a statement must have exactly one of Action/NotAction and exactly one of Resource/NotResource
//   - an unsupported condition operator (supported: StringEquals, StringNotEquals, StringLike,
//     Bool, IpAddress, NotIpAddress, NumericLessThanEquals)
func Parse(data []byte) (Policy, error) {
	// TODO: implement
	return Policy{}, nil
}

// Request is one API call to authorize. Context holds condition keys such as
// "aws:SourceIp", "aws:SecureTransport" ("true"/"false"), "s3:prefix".
type Request struct {
	Action   string // "s3:GetObject"
	Resource string // "arn:aws:s3:::bucket/key"
	Context  map[string]string
}

// Evaluate decides the request against all policies (they are combined; order doesn't matter).
//
// Matching rules:
//   - Action / NotAction patterns: case-INsensitive, wildcards * (any run) and ? (one char)
//   - Resource / NotResource patterns: case-sensitive, same wildcards ("*" matches everything)
//   - NotAction/NotResource match when the request does NOT match any listed pattern
//   - Condition: ALL operators must hold, ALL keys within an operator must hold; for one key,
//     ANY of the listed values may match (OR). A missing context key makes positive operators
//     false and negated operators (StringNotEquals, NotIpAddress) true.
//   - StringLike supports * and ? (case-sensitive). Bool compares "true"/"false".
//     IpAddress values are CIDRs (or single IPs). NumericLessThanEquals compares as numbers.
func Evaluate(policies []Policy, req Request) Decision {
	// TODO: implement
	return ImplicitDeny
}
