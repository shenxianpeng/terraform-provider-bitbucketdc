# Nobody deletes main in any PLAT repository.
resource "bitbucketdc_project_branch_permission" "main_no_deletes" {
  project_key  = "PLAT"
  type         = "no-deletes"
  matcher_type = "BRANCH"
  matcher_id   = "refs/heads/main"
}

# Only pull requests change main, except for the CI deploy key.
resource "bitbucketdc_project_branch_permission" "main_via_pr" {
  project_key           = "PLAT"
  type                  = "pull-request-only"
  matcher_type          = "BRANCH"
  matcher_id            = "refs/heads/main"
  exempt_groups         = ["platform-admins"]
  exempt_access_key_ids = [17]
}
