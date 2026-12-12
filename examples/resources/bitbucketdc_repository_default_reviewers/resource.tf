resource "bitbucketdc_repository_permission_user" "alice" {
  project_key     = "PLAT"
  repository_slug = "payments-api"
  user            = "alice"
  permission      = "REPO_READ"
}

# Hotfixes into main need Alice's approval.
resource "bitbucketdc_repository_default_reviewers" "hotfix" {
  project_key         = "PLAT"
  repository_slug     = "payments-api"
  source_matcher_type = "MODEL_CATEGORY"
  source_matcher_id   = "HOTFIX"
  target_matcher_type = "BRANCH"
  target_matcher_id   = "refs/heads/main"
  reviewers           = ["alice"]
  required_approvals  = 1

  depends_on = [bitbucketdc_repository_permission_user.alice]
}
