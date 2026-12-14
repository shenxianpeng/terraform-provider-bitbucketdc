---
page_title: "bitbucketdc_repository_branch_permission Resource - bitbucketdc"
description: |-
  Restricts what can be done to matching branches in a repository.
---

# bitbucketdc_repository_branch_permission (Resource)

Restricts what can be done to matching branches in one repository.
Bitbucket keeps one restriction per type and branch matcher, so each pair can only be declared once per repository.
To block both pushes and deletes on a branch, declare two resources.
Restrictions set on the project apply to its repositories as well.

## Example Usage

```terraform
# Only pull requests can change release branches; the release bot may push directly.
resource "bitbucketdc_repository_branch_permission" "release_via_pr" {
  project_key     = "PLAT"
  repository_slug = "payments-api"
  type            = "pull-request-only"
  matcher_type    = "PATTERN"
  matcher_id      = "release/*"
  exempt_users    = ["release-bot"]
}
```

## Schema

### Required

- `project_key` (String) Project key, for example `PLAT`. Changing it replaces the resource.
- `repository_slug` (String) Repository slug, as it appears in the clone URL. Changing it replaces the resource.
- `type` (String) What is restricted: `read-only` (no pushes), `no-deletes` (branch cannot be deleted), `fast-forward-only` (no history rewrites), `pull-request-only` (changes only through pull requests) or `no-creates` (matching branches cannot be created). Changing it replaces the resource.
- `matcher_type` (String) How the branch is matched: `ANY_REF` (every branch), `BRANCH` (one branch, by full ref such as `refs/heads/main`), `PATTERN` (a branch pattern such as `release/*`), `MODEL_BRANCH` (`development` or `production` from the branching model) or `MODEL_CATEGORY` (`FEATURE`, `BUGFIX`, `HOTFIX` or `RELEASE` from the branching model). Changing it replaces the resource.

### Optional

- `matcher_id` (String) The branch, pattern or branching model value to match. Leave it out with `ANY_REF`. Changing it replaces the resource.
- `exempt_users` (Set of String) Usernames that are not restricted. They must be licensed Bitbucket users.
- `exempt_groups` (Set of String) Groups whose members are not restricted.
- `exempt_access_key_ids` (Set of Number) IDs of SSH access keys that are not restricted, for example a deploy key used by CI.

### Read-Only

- `id` (String) `<project_key>/<repository_slug>/<restriction_id>`.
- `restriction_id` (Number) Bitbucket's ID for the restriction.

## Import

The restriction ID is the number at the end of the REST URL `/rest/branch-permissions/2.0/projects/<project_key>/repos/<repository_slug>/restrictions/<restriction_id>`;
list them with a `GET` on `.../restrictions`.

```shell
tofu import bitbucketdc_repository_branch_permission.example PLAT/payments-api/42
```
