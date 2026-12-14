---
page_title: "bitbucketdc_repository_hook Resource - bitbucketdc"
description: |-
  Turns a hook or merge check on or off for a repository and sets its configuration.
---

# bitbucketdc_repository_hook (Resource)

Turns a hook on or off for one repository and sets its configuration.
In Bitbucket Data Center, merge checks (minimum approvals, no incomplete tasks, no "changes requested") and
pre-receive hooks (reject force push, verify committer) are all hooks, so this one resource covers them.
Removing the resource makes the repository inherit the project's setting again. `enabled = false` turns the hook off for this repository even when the project has it on.

To find a hook's key and settings, `GET /rest/api/latest/projects/<project_key>/repos/<repository_slug>/settings/hooks`
lists every hook with its key, and `GET .../settings/hooks/<hook_key>/settings` shows the stored settings.
Built-in keys in Bitbucket 11 include:

| Hook | Key |
| --- | --- |
| Minimum approvals (settings: `requiredCount`) | `com.atlassian.bitbucket.server.bitbucket-bundled-hooks:requiredApproversMergeHook` |
| All reviewers approve | `com.atlassian.bitbucket.server.bitbucket-bundled-hooks:all-approvers-merge-check` |
| No 'changes requested' status | `com.atlassian.bitbucket.server.bitbucket-bundled-hooks:needs-work-merge-check` |
| No incomplete tasks | `com.atlassian.bitbucket.server.bitbucket-bundled-hooks:incomplete-tasks-merge-check` |
| Reject force push | `com.atlassian.bitbucket.server.bitbucket-bundled-hooks:force-push-hook` |
| Verify commit signature | `com.atlassian.bitbucket.server.bitbucket-bundled-hooks:verify-commit-signature-hook` |
| Verify committer | `com.atlassian.bitbucket.server.bitbucket-bundled-hooks:verify-committer-hook` |

## Example Usage

```terraform
# This repository may not be force-pushed, whatever the project says.
resource "bitbucketdc_repository_hook" "no_force_push" {
  project_key     = "PLAT"
  repository_slug = "payments-api"
  hook_key        = "com.atlassian.bitbucket.server.bitbucket-bundled-hooks:force-push-hook"
  enabled         = true
}
```

## Schema

### Required

- `project_key` (String) Project key, for example `PLAT`. Changing it replaces the resource.
- `repository_slug` (String) Repository slug, as it appears in the clone URL. Changing it replaces the resource.
- `hook_key` (String) The hook's full key. Changing it replaces the resource.
- `enabled` (Boolean) Whether the hook is on.

### Optional

- `settings` (String) The hook's configuration as JSON, usually written with `jsonencode()`. Leave it out for hooks without settings, or to leave stored settings alone. Settings read from Bitbucket are normalized to `jsonencode()` form (sorted keys, `<`, `>` and `&` escaped), so an imported hook matches a `jsonencode()` configuration. Values are compared as Bitbucket stores them, so `"2"` and `2` differ.

### Read-Only

- `id` (String) `<project_key>/<repository_slug>/<hook_key>`.

## Import

```shell
tofu import bitbucketdc_repository_hook.example PLAT/payments-api/com.atlassian.bitbucket.server.bitbucket-bundled-hooks:force-push-hook
```
