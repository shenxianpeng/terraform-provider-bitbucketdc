resource "bitbucketdc_project_permission_user" "example" {
  project_key = "PLAT"
  user        = "alice"
  permission  = "PROJECT_ADMIN"
}
