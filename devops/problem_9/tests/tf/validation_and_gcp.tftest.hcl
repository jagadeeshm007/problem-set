variables {
  service           = "orders"
  environment       = "dev"
  cloud             = "gcp"
  namespace         = "orders"
  service_account   = "orders-api"
  gcp_project_id    = "acme-prod-123"
}

run "gcp_workload_identity" {
  command = plan
  assert {
    condition     = output.gcp_workload_identity_member == "serviceAccount:acme-prod-123.svc.id.goog[orders/orders-api]"
    error_message = "GKE Workload Identity member must be serviceAccount:<project>.svc.id.goog[<ns>/<ksa>]"
  }
  assert {
    condition     = output.assume_role_policy == null && output.permissions_policy == null
    error_message = "AWS documents must be null when cloud = gcp"
  }
  assert {
    condition     = output.role_name == "orders-dev-workload"
    error_message = "role_name is cloud-agnostic"
  }
}

run "bad_environment" {
  command = plan
  variables { environment = "production" }
  expect_failures = [var.environment]
}

run "bad_service_name" {
  command = plan
  variables { service = "Orders_Service" }
  expect_failures = [var.service]
}

run "bad_cloud" {
  command = plan
  variables { cloud = "azure" }
  expect_failures = [var.cloud]
}

run "bad_secret_arn" {
  command = plan
  variables {
    cloud             = "aws"
    oidc_provider_arn = "arn:aws:iam::123456789012:oidc-provider/x"
    oidc_provider_url = "https://x"
    secret_arns       = ["orders/db"]
  }
  expect_failures = [var.secret_arns]
}

run "bad_bucket_access" {
  command = plan
  variables {
    cloud             = "aws"
    oidc_provider_arn = "arn:aws:iam::123456789012:oidc-provider/x"
    oidc_provider_url = "https://x"
    s3_buckets        = [{ name = "b", access = "admin" }]
  }
  expect_failures = [var.s3_buckets]
}
