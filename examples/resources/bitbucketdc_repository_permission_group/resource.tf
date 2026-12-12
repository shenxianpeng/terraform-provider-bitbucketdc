resource "bitbucketdc_repository_permission_group" "example" {
  project_key     = "PLAT"
  repository_slug = "payments-api"
  group           = "release-managers"
  permission      = "REPO_ADMIN"
}
