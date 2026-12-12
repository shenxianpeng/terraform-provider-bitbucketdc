---
page_title: "bitbucketdc_repository_permission_group Resource - bitbucketdc"
description: |-
  Grants a group an explicit permission on a repository.
---

# bitbucketdc_repository_permission_group (Resource)

Grants a group an explicit permission on a repository. One resource per repository and group.

## Example Usage

```terraform
resource "bitbucketdc_repository_permission_group" "example" {
  project_key     = "PLAT"
  repository_slug = "payments-api"
  group           = "release-managers"
  permission      = "REPO_ADMIN"
}
```

## Schema

### Required

- `project_key` (String) Project key, for example `PLAT`. Changing it replaces the resource.
- `repository_slug` (String) Repository slug, as it appears in the clone URL. Changing it replaces the resource.
- `group` (String) Group name as Bitbucket shows it. Changing it replaces the resource.
- `permission` (String) One of `REPO_READ`, `REPO_WRITE`, `REPO_ADMIN`.

### Read-Only

- `id` (String) `<project_key>/<repository_slug>/<group>`.

## Import

```shell
tofu import bitbucketdc_repository_permission_group.example PLAT/payments-api/release-managers
```
