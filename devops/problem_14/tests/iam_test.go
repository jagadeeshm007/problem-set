package tests

import (
	"errors"
	"os"
	"testing"

	iam "devops/problem_14/src"
)

func mustParse(t *testing.T, js string) iam.Policy {
	t.Helper()
	p, err := iam.Parse([]byte(js))
	if err != nil {
		t.Fatalf("Parse: %v\n%s", err, js)
	}
	return p
}

func TestParse_StringOrSlice(t *testing.T) {
	p := mustParse(t, `{"Version":"2012-10-17","Statement":[
	  {"Effect":"Allow","Action":"s3:GetObject","Resource":["arn:aws:s3:::a/*","arn:aws:s3:::b/*"]}]}`)
	if len(p.Statement) != 1 {
		t.Fatalf("want 1 statement, got %d", len(p.Statement))
	}
	s := p.Statement[0]
	if len(s.Action) != 1 || s.Action[0] != "s3:GetObject" || len(s.Resource) != 2 {
		t.Errorf("statement = %+v", s)
	}
}

func TestParse_Invalid(t *testing.T) {
	bad := map[string]string{
		"not json":         `{`,
		"old version":      `{"Version":"2008-10-17","Statement":[{"Effect":"Allow","Action":"*","Resource":"*"}]}`,
		"bad effect":       `{"Version":"2012-10-17","Statement":[{"Effect":"Maybe","Action":"*","Resource":"*"}]}`,
		"no action":        `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Resource":"*"}]}`,
		"both actions":     `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"*","NotAction":"s3:*","Resource":"*"}]}`,
		"no resource":      `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"*"}]}`,
		"unknown operator": `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"*","Resource":"*","Condition":{"StringSortOf":{"k":"v"}}}]}`,
	}
	for name, js := range bad {
		if _, err := iam.Parse([]byte(js)); !errors.Is(err, iam.ErrInvalidPolicy) {
			t.Errorf("%s: err = %v, want ErrInvalidPolicy", name, err)
		}
	}
}

func req(action, resource string, ctx ...string) iam.Request {
	r := iam.Request{Action: action, Resource: resource, Context: map[string]string{}}
	for i := 0; i+1 < len(ctx); i += 2 {
		r.Context[ctx[i]] = ctx[i+1]
	}
	return r
}

func TestEvaluate_Basics(t *testing.T) {
	p := mustParse(t, `{"Version":"2012-10-17","Statement":[
	  {"Effect":"Allow","Action":["s3:Get*","s3:List?ucket"],"Resource":"arn:aws:s3:::acme-*"},
	  {"Effect":"Allow","Action":"s3:GetObject","Resource":"arn:aws:s3:::acme-data/*"},
	  {"Effect":"Deny","Action":"s3:*","Resource":"arn:aws:s3:::acme-data/secret/*"}]}`)
	ps := []iam.Policy{p}
	tests := []struct {
		r    iam.Request
		want iam.Decision
	}{
		{req("s3:GetObject", "arn:aws:s3:::acme-data/reports/q1.csv"), iam.Allow},
		{req("S3:GETOBJECT", "arn:aws:s3:::acme-data/x"), iam.Allow},        // actions are case-insensitive
		{req("s3:GetObject", "arn:aws:s3:::ACME-data/x"), iam.ImplicitDeny}, // resources are case-sensitive
		{req("s3:ListBucket", "arn:aws:s3:::acme-logs"), iam.Allow},
		{req("s3:ListBuckets", "arn:aws:s3:::acme-logs"), iam.ImplicitDeny}, // ? is exactly one char
		{req("s3:PutObject", "arn:aws:s3:::acme-data/x"), iam.ImplicitDeny},
		{req("s3:GetObject", "arn:aws:s3:::acme-data/secret/key.pem"), iam.ExplicitDeny},
		{req("ec2:RunInstances", "*"), iam.ImplicitDeny},
	}
	for _, tc := range tests {
		if got := iam.Evaluate(ps, tc.r); got != tc.want {
			t.Errorf("%s %s = %v, want %v", tc.r.Action, tc.r.Resource, got, tc.want)
		}
	}
}

func TestEvaluate_DenyAcrossPolicies(t *testing.T) {
	admin := mustParse(t, `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"*","Resource":"*"}]}`)
	guard := mustParse(t, `{"Version":"2012-10-17","Statement":[{"Effect":"Deny","NotAction":["iam:Get*","sts:*"],"Resource":"*",
	  "Condition":{"StringNotEquals":{"aws:RequestedRegion":["ap-south-1","ap-southeast-1"]}}}]}`)
	ps := []iam.Policy{admin, guard}
	tests := []struct {
		r    iam.Request
		want iam.Decision
	}{
		{req("ec2:RunInstances", "*", "aws:RequestedRegion", "ap-south-1"), iam.Allow},
		{req("ec2:RunInstances", "*", "aws:RequestedRegion", "us-east-1"), iam.ExplicitDeny},
		{req("sts:AssumeRole", "*", "aws:RequestedRegion", "us-east-1"), iam.Allow}, // NotAction exempts sts:*
		{req("ec2:RunInstances", "*"), iam.ExplicitDeny},                            // missing key: negated operator is true
	}
	for _, tc := range tests {
		if got := iam.Evaluate(ps, tc.r); got != tc.want {
			t.Errorf("%s ctx=%v = %v, want %v", tc.r.Action, tc.r.Context, got, tc.want)
		}
	}
}

func TestEvaluate_Conditions(t *testing.T) {
	p := mustParse(t, `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"s3:ListBucket","Resource":"arn:aws:s3:::b",
	  "Condition":{
	    "StringLike":{"s3:prefix":["home/${aws:username}/*","public/*"]},
	    "IpAddress":{"aws:SourceIp":["10.0.0.0/8","192.168.1.7"]},
	    "Bool":{"aws:SecureTransport":"true"},
	    "NumericLessThanEquals":{"s3:max-keys":"100"}
	  }}]}`)
	ps := []iam.Policy{p}
	ok := []string{"s3:prefix", "public/docs/", "aws:SourceIp", "10.20.30.40", "aws:SecureTransport", "true", "s3:max-keys", "50"}
	if got := iam.Evaluate(ps, req("s3:ListBucket", "arn:aws:s3:::b", ok...)); got != iam.Allow {
		t.Fatalf("all conditions hold: got %v", got)
	}
	mutate := func(k, v string) []string {
		out := append([]string(nil), ok...)
		for i := 0; i < len(out); i += 2 {
			if out[i] == k {
				out[i+1] = v
			}
		}
		return out
	}
	for _, c := range [][2]string{
		{"s3:prefix", "private/x"}, {"aws:SourceIp", "8.8.8.8"}, {"aws:SecureTransport", "false"}, {"s3:max-keys", "101"},
	} {
		if got := iam.Evaluate(ps, req("s3:ListBucket", "arn:aws:s3:::b", mutate(c[0], c[1])...)); got != iam.ImplicitDeny {
			t.Errorf("%s=%s should fail its condition, got %v", c[0], c[1], got)
		}
	}
	if got := iam.Evaluate(ps, req("s3:ListBucket", "arn:aws:s3:::b", mutate("aws:SourceIp", "192.168.1.7")...)); got != iam.Allow {
		t.Error("a single IP (no /mask) in IpAddress should match exactly")
	}
	if got := iam.Evaluate(ps, req("s3:ListBucket", "arn:aws:s3:::b", "s3:prefix", "public/x")); got != iam.ImplicitDeny {
		t.Error("missing context keys make positive operators false")
	}
}

func TestEvaluate_NotResource(t *testing.T) {
	p := mustParse(t, `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"s3:*","NotResource":["arn:aws:s3:::prod-*","arn:aws:s3:::prod-*/*"]}]}`)
	if iam.Evaluate([]iam.Policy{p}, req("s3:GetObject", "arn:aws:s3:::dev-bucket/x")) != iam.Allow {
		t.Error("dev bucket should be allowed")
	}
	if iam.Evaluate([]iam.Policy{p}, req("s3:GetObject", "arn:aws:s3:::prod-bucket/x")) != iam.ImplicitDeny {
		t.Error("prod bucket excluded by NotResource")
	}
}

// Part B: your least-privilege policy, judged by your own evaluator.
func TestOrdersAppPolicy(t *testing.T) {
	b, err := os.ReadFile("../src/policies/orders-app.json")
	if err != nil {
		t.Fatal(err)
	}
	p := mustParse(t, string(b))
	ps := []iam.Policy{p}
	tls := []string{"aws:SecureTransport", "true"}
	allow := []iam.Request{
		req("s3:GetObject", "arn:aws:s3:::acme-orders/uploads/2026/12/a.pdf", tls...),
		req("s3:PutObject", "arn:aws:s3:::acme-orders/uploads/x.csv", tls...),
		req("s3:ListBucket", "arn:aws:s3:::acme-orders", "aws:SecureTransport", "true", "s3:prefix", "uploads/2026/"),
		req("secretsmanager:GetSecretValue", "arn:aws:secretsmanager:ap-south-1:123456789012:secret:orders/db-Ab12Cd", tls...),
		req("kms:Decrypt", "arn:aws:kms:ap-south-1:123456789012:key/1234abcd-12ab-34cd-56ef-1234567890ab", tls...),
	}
	deny := []iam.Request{
		req("s3:GetObject", "arn:aws:s3:::acme-orders/uploads/a.pdf", "aws:SecureTransport", "false"),
		req("s3:DeleteObject", "arn:aws:s3:::acme-orders/uploads/a.pdf", tls...),
		req("s3:GetObject", "arn:aws:s3:::acme-orders/internal/salaries.csv", tls...),
		req("s3:ListBucket", "arn:aws:s3:::acme-orders", "aws:SecureTransport", "true", "s3:prefix", "internal/"),
		req("s3:GetObject", "arn:aws:s3:::acme-billing/uploads/a.pdf", tls...),
		req("secretsmanager:GetSecretValue", "arn:aws:secretsmanager:ap-south-1:123456789012:secret:payments/db-Zz", tls...),
		req("secretsmanager:PutSecretValue", "arn:aws:secretsmanager:ap-south-1:123456789012:secret:orders/db-Ab12Cd", tls...),
		req("kms:Decrypt", "arn:aws:kms:us-east-1:123456789012:key/other", tls...),
		req("iam:PassRole", "*", tls...),
	}
	for _, r := range allow {
		if got := iam.Evaluate(ps, r); got != iam.Allow {
			t.Errorf("should ALLOW %s %s (ctx %v), got %v", r.Action, r.Resource, r.Context, got)
		}
	}
	for _, r := range deny {
		if got := iam.Evaluate(ps, r); got == iam.Allow {
			t.Errorf("should DENY %s %s (ctx %v)", r.Action, r.Resource, r.Context)
		}
	}
	insecure := iam.Evaluate(ps, req("s3:GetObject", "arn:aws:s3:::acme-orders/uploads/a.pdf", "aws:SecureTransport", "false"))
	if insecure != iam.ExplicitDeny {
		t.Error("non-TLS access must be an EXPLICIT deny (a Deny statement on aws:SecureTransport=false)")
	}
	for _, s := range p.Statement {
		for _, a := range s.Action {
			if s.Effect == "Allow" && (a == "*" || a == "s3:*") {
				t.Errorf("statement %q allows %q: too broad", s.Sid, a)
			}
		}
	}
}
