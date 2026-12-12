# This repository may not be force-pushed, whatever the project says.
resource "bitbucketdc_repository_hook" "no_force_push" {
  project_key     = "PLAT"
  repository_slug = "payments-api"
  hook_key        = "com.atlassian.bitbucket.server.bitbucket-bundled-hooks:force-push-hook"
  enabled         = true
}
