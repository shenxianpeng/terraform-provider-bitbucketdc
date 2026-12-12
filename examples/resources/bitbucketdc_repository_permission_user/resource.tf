resource "bitbucketdc_repository_permission_user" "example" {
  project_key     = "PLAT"
  repository_slug = "payments-api"
  user            = "build-bot"
  permission      = "REPO_WRITE"
}
