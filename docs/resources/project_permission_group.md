---
page_title: "bitbucketdc_project_permission_group Resource - bitbucketdc"
description: |-
  Grants a group an explicit permission on a project.
---

# bitbucketdc_project_permission_group (Resource)

Grants a group an explicit permission on a project. One resource per project and group.

## Example Usage

```terraform
resource "bitbucketdc_project_permission_group" "developers" {
  project_key = "PLAT"
  group       = "platform-developers"
  permission  = "PROJECT_WRITE"
}
```

## Schema

### Required

- `project_key` (String) Project key, for example `PLAT`. Changing it replaces the resource.
- `group` (String) Group name as Bitbucket shows it. Changing it replaces the resource.
- `permission` (String) One of `PROJECT_READ`, `PROJECT_WRITE`, `PROJECT_ADMIN`.

### Read-Only

- `id` (String) `<project_key>/<group>`.

## Import

```shell
tofu import bitbucketdc_project_permission_group.developers PLAT/platform-developers
```
