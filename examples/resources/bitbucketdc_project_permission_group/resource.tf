resource "bitbucketdc_project_permission_group" "developers" {
  project_key = "PLAT"
  group       = "platform-developers"
  permission  = "PROJECT_WRITE"
}
