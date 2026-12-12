---
page_title: "bitbucketdc_project_permission_user Resource - bitbucketdc"
description: |-
  Grants a user an explicit permission on a project.
---

# bitbucketdc_project_permission_user (Resource)

Grants a user an explicit permission on a project. One resource per project and user.

## Example Usage

```terraform
resource "bitbucketdc_project_permission_user" "example" {
  project_key = "PLAT"
  user        = "alice"
  permission  = "PROJECT_ADMIN"
}
```

## Schema

### Required

- `project_key` (String) Project key, for example `PLAT`. Changing it replaces the resource.
- `user` (String) Username (not display name). Changing it replaces the resource.
- `permission` (String) One of `PROJECT_READ`, `PROJECT_WRITE`, `PROJECT_ADMIN`.

### Read-Only

- `id` (String) `<project_key>/<user>`.

## Import

```shell
tofu import bitbucketdc_project_permission_user.example PLAT/alice
```
