---
page_title: "bitbucketdc_repository_permission_user Resource - bitbucketdc"
description: |-
  Grants a user an explicit permission on a repository.
---

# bitbucketdc_repository_permission_user (Resource)

Grants a user an explicit permission on a repository. One resource per repository and user.

## Example Usage

```terraform
resource "bitbucketdc_repository_permission_user" "example" {
  project_key     = "PLAT"
  repository_slug = "payments-api"
  user            = "build-bot"
  permission      = "REPO_WRITE"
}
```

## Schema

### Required

- `project_key` (String) Project key, for example `PLAT`. Changing it replaces the resource.
- `repository_slug` (String) Repository slug, as it appears in the clone URL. Changing it replaces the resource.
- `user` (String) Username (not display name). Changing it replaces the resource.
- `permission` (String) One of `REPO_READ`, `REPO_WRITE`, `REPO_ADMIN`.

### Read-Only

- `id` (String) `<project_key>/<repository_slug>/<user>`.

## Import

```shell
tofu import bitbucketdc_repository_permission_user.example PLAT/payments-api/build-bot
```
