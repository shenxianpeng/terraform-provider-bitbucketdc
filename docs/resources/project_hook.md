---
page_title: "bitbucketdc_project_hook Resource - bitbucketdc"
description: |-
  Turns a hook or merge check on or off for a project and sets its configuration.
---

# bitbucketdc_project_hook (Resource)

Turns a hook on or off for a project and sets its configuration.
In Bitbucket Data Center, merge checks (minimum approvals, no incomplete tasks, no "changes requested") and
pre-receive hooks (reject force push, verify committer) are all hooks, so this one resource covers them.
Removing the resource turns the hook off for the project. Its stored settings stay in Bitbucket.

To find a hook's key and settings, `GET /rest/api/latest/projects/<project_key>/settings/hooks`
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

## Secrets in settings

Some plugins keep credentials in hook settings, for example the Mirror Hook's `password0` or a deploy plugin's API token.
Put those keys in `sensitive_settings` instead of `settings`:

```terraform
resource "bitbucketdc_project_hook" "deploy" {
  project_key = "PLAT"
  hook_key    = "com.example.deploy-plugin:deploy-hook" # a third-party hook
  enabled     = true
  settings = jsonencode({
    endpoint = "https://deploy.example.com/hooks/bitbucket"
  })
  sensitive_settings = jsonencode({
    apiToken = var.deploy_token
  })
}
```

How secrets are handled:

- When reading, including import and `-generate-config-out`, keys in `sensitive_settings` and keys whose names
  contain password, passwd, secret, token, credential, private key or API key are never copied into `settings`.
  Listing such a key in `settings` opts it out, with a warning.
- When saving, secret-looking keys already stored in Bitbucket that the configuration does not mention are sent
  back unchanged, so editing `settings` does not wipe a password set elsewhere. To change or clear one, set it
  explicitly in `sensitive_settings`, for example to `""`.
- `sensitive_settings` is never compared with Bitbucket, so a plugin that encrypts values on save does not
  cause a permanent diff, and changes made in the UI are not detected.
- Sensitive values are still written to state. Use encrypted remote state or OpenTofu state encryption.

## Example Usage

```terraform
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
```

## Schema

### Required

- `project_key` (String) Project key, for example `PLAT`. Changing it replaces the resource.
- `hook_key` (String) The hook's full key. Changing it replaces the resource.
- `enabled` (Boolean) Whether the hook is on.

### Optional

- `settings` (String) The hook's configuration as JSON, usually written with `jsonencode()`. Leave it out for hooks without settings, or to leave stored settings alone. Settings read from Bitbucket are normalized to `jsonencode()` form (sorted keys, `<`, `>` and `&` escaped), so an imported hook matches a `jsonencode()` configuration. Keys that look like secrets (names containing password, secret, token, credential, private key or API key) are left out when reading unless they are listed here; see `sensitive_settings`. Values are compared as Bitbucket stores them, so `"2"` and `2` differ.
- `sensitive_settings` (String, Sensitive) Secret settings as a JSON object, merged with `settings` when saving, for example a mirror password. Hidden in plan output, but stored in state like any sensitive value. Never read back from Bitbucket, so changes made outside OpenTofu/Terraform are not detected. Keys must not also be in `settings`.

### Read-Only

- `id` (String) `<project_key>/<hook_key>`.

## Import

```shell
tofu import bitbucketdc_project_hook.example PLAT/com.atlassian.bitbucket.server.bitbucket-bundled-hooks:requiredApproversMergeHook
```
