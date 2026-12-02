# Provided tests. Run via `make test P=9` (it calls `terraform test` against src/modules/workload-iam).

variables {
  service           = "orders"
  environment       = "prod"
  cloud             = "aws"
  namespace         = "orders"
  service_account   = "orders-api"
  oidc_provider_arn = "arn:aws:iam::123456789012:oidc-provider/oidc.eks.ap-south-1.amazonaws.com/id/ABC123"
  oidc_provider_url = "https://oidc.eks.ap-south-1.amazonaws.com/id/ABC123"
  secret_arns       = ["arn:aws:secretsmanager:ap-south-1:123456789012:secret:orders/db-AbCdEf"]
  s3_buckets = [
    { name = "acme-orders-exports", access = "rw" },
    { name = "acme-shared-config", access = "ro" },
  ]
  tags = { team = "payments", managed_by = "someone-else" }
}

run "role_name_and_tags" {
  command = plan
  assert {
    condition     = output.role_name == "orders-prod-workload"
    error_message = "role_name must be <service>-<environment>-workload"
  }
  assert {
    condition     = output.tags == { service = "orders", environment = "prod", managed_by = "terraform", team = "payments" }
    error_message = "tags = caller tags merged with service/environment/managed_by; the required tags must win over caller tags"
  }
}

run "irsa_trust_policy" {
  command = plan
  assert {
    condition     = jsondecode(output.assume_role_policy).Statement[0].Action == "sts:AssumeRoleWithWebIdentity"
    error_message = "trust policy action must be sts:AssumeRoleWithWebIdentity"
  }
  assert {
    condition     = jsondecode(output.assume_role_policy).Statement[0].Principal.Federated == var.oidc_provider_arn
    error_message = "principal must be the OIDC provider ARN"
  }
  assert {
    condition = jsondecode(output.assume_role_policy).Statement[0].Condition.StringEquals == {
      "oidc.eks.ap-south-1.amazonaws.com/id/ABC123:sub" = "system:serviceaccount:orders:orders-api"
      "oidc.eks.ap-south-1.amazonaws.com/id/ABC123:aud" = "sts.amazonaws.com"
    }
    error_message = "condition must pin :sub to this namespace/service account and :aud to sts.amazonaws.com (strip https:// from the URL)"
  }
}

run "least_privilege_permissions" {
  command = plan
  assert {
    condition     = length(jsondecode(output.permissions_policy).Statement) == 3
    error_message = "expected 3 statements: secrets + one per bucket"
  }
  assert {
    condition = one([for s in jsondecode(output.permissions_policy).Statement : s if s.Sid == "ReadSecrets"]) == {
      Sid      = "ReadSecrets"
      Effect   = "Allow"
      Action   = ["secretsmanager:GetSecretValue"]
      Resource = ["arn:aws:secretsmanager:ap-south-1:123456789012:secret:orders/db-AbCdEf"]
    }
    error_message = "ReadSecrets: only GetSecretValue, only the listed secret ARNs"
  }
  assert {
    condition = one([for s in jsondecode(output.permissions_policy).Statement : s if s.Sid == "S3acmeordersexports"]) == {
      Sid      = "S3acmeordersexports"
      Effect   = "Allow"
      Action   = ["s3:DeleteObject", "s3:GetObject", "s3:ListBucket", "s3:PutObject"]
      Resource = ["arn:aws:s3:::acme-orders-exports", "arn:aws:s3:::acme-orders-exports/*"]
    }
    error_message = "rw bucket: Get/Put/Delete/List (sorted), on the bucket and bucket/*; Sid = S3 + name without dashes"
  }
  assert {
    condition = one([for s in jsondecode(output.permissions_policy).Statement : s if s.Sid == "S3acmesharedconfig"]).Action == ["s3:GetObject", "s3:ListBucket"]
    error_message = "ro bucket: only GetObject + ListBucket"
  }
  assert {
    condition     = jsondecode(output.permissions_policy).Version == "2012-10-17"
    error_message = "policy Version must be 2012-10-17"
  }
  assert {
    condition     = output.gcp_workload_identity_member == null
    error_message = "gcp member must be null when cloud = aws"
  }
}

run "no_secrets_means_no_secret_statement" {
  command = plan
  variables {
    secret_arns = []
    s3_buckets  = [{ name = "acme-logs", access = "ro" }]
  }
  assert {
    condition     = length(jsondecode(output.permissions_policy).Statement) == 1
    error_message = "omit the ReadSecrets statement when there are no secrets (an empty Resource list is invalid IAM)"
  }
}
