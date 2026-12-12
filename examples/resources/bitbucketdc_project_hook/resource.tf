# Merge check: at least two approvals in every PLAT repository.
resource "bitbucketdc_project_hook" "min_approvals" {
  project_key = "PLAT"
  hook_key    = "com.atlassian.bitbucket.server.bitbucket-bundled-hooks:requiredApproversMergeHook"
  enabled     = true
  settings    = jsonencode({ requiredCount = "2" })
}

# Merge check: no open tasks.
resource "bitbucketdc_project_hook" "no_incomplete_tasks" {
  project_key = "PLAT"
  hook_key    = "com.atlassian.bitbucket.server.bitbucket-bundled-hooks:incomplete-tasks-merge-check"
  enabled     = true
}
