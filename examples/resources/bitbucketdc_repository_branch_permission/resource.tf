# Only pull requests can change release branches; the release bot may push directly.
resource "bitbucketdc_repository_branch_permission" "release_via_pr" {
  project_key     = "PLAT"
  repository_slug = "payments-api"
  type            = "pull-request-only"
  matcher_type    = "PATTERN"
  matcher_id      = "release/*"
  exempt_users    = ["release-bot"]
}
