# Problem 9 — Terraform: Workload Identity IAM Module (AWS IRSA + GCP Workload Identity)

**DevOps Day 5 · Hard · ~2h**

## Why this one is for you
Your resume: *"Terraform infrastructure as code covering IAM and secrets management"* on **EKS and GKE**.
The interview follow-ups: "How do pods get cloud credentials without static keys? Show me the trust policy.
How do you test Terraform? How do you stop someone passing a bad value?" This module is what platform teams
actually write. It's built in pure HCL (variables, validation, locals, `for` expressions, `jsonencode`) and tested
with native **`terraform test`**, so it needs no cloud account and no provider download.

## Task — `src/modules/workload-iam/{variables,main,outputs}.tf`

**Variables** (with `validation` blocks):
| name | type | rule |
|---|---|---|
| `service` | string | `^[a-z][a-z0-9-]{2,30}$` |
| `environment` | string | one of `dev`, `staging`, `prod` |
| `cloud` | string | `aws` or `gcp` |
| `namespace`, `service_account` | string | |
| `oidc_provider_arn`, `oidc_provider_url` | string | default `null` (AWS only) |
| `secret_arns` | list(string) | default `[]`; each must start with `arn:aws:secretsmanager:` |
| `s3_buckets` | list(object({name=string, access=string})) | default `[]`; access is `ro` or `rw` |
| `gcp_project_id` | string | default `null` |
| `tags` | map(string) | default `{}` |

**Outputs**
- `role_name` = `<service>-<environment>-workload`
- `tags` = `var.tags` merged with `{service, environment, managed_by="terraform"}` (the required ones win)
- `assume_role_policy` (AWS, else `null`): a JSON IRSA trust policy whose `StringEquals` condition pins `<url-without-https>:sub`
  = `system:serviceaccount:<ns>:<sa>` and `:aud` = `sts.amazonaws.com`
- `permissions_policy` (AWS, else `null`): `Version 2012-10-17`; `ReadSecrets` (only if there are secrets); one
  statement per bucket with `Sid = "S3" + name without dashes`, sorted actions, Resources `[bucket ARN, bucket ARN/*]`
- `gcp_workload_identity_member` (GCP, else `null`): `serviceAccount:<project>.svc.id.goog[<ns>/<sa>]`

The exact expectations are in `tests/tf/*.tftest.hcl`. Read them. `make test P=9` runs
`terraform fmt -check`, `init`, `validate` and `test`.

## Concepts
Variable types & `validation` · `alltrue([...])` · `can(regex(...))` · `locals` · `for` expressions with `if` filters ·
`concat`, `merge`, `sort`, `replace`, `trimprefix`, `jsonencode` · conditional `null` outputs · `terraform test`
(`run`, `command = plan`, `assert`, `expect_failures`) · IRSA & GKE Workload Identity · least privilege

<details><summary>Hint — conditional statements</summary>

```hcl
locals {
  secret_statements = length(var.secret_arns) == 0 ? [] : [{ Sid = "ReadSecrets", ... }]
  bucket_statements = [for b in var.s3_buckets : { Sid = "S3${replace(b.name, "-", "")}", ... }]
  permissions = var.cloud != "aws" ? null : jsonencode({ Version = "2012-10-17", Statement = concat(local.secret_statements, local.bucket_statements) })
}
```
</details>

## Level 2 (optional, downloads the AWS provider, ~100MB)
Add `aws_iam_role` + `aws_iam_role_policy` resources using these documents, and test them with
`mock_provider "aws" {}` in a `.tftest.hcl`. Then add the GCP side: `google_service_account` + `google_service_account_iam_member`
with `roles/iam.workloadIdentityUser`.

## Interview drill
1. How does IRSA work end to end? (projected SA token → STS AssumeRoleWithWebIdentity → temp creds) What's EKS Pod Identity?
2. Remote state: why S3 + DynamoDB locking (or the newer S3 native locking)? What's in state that makes it sensitive?
3. `count` vs `for_each`: what happens when you remove an item from the middle of a `count` list?
4. How do you safely rename a resource without destroying it? (`moved` blocks / `terraform state mv`)
5. Drift: someone changed a security group in the console. How do you detect and handle it?
