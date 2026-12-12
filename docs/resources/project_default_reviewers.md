---
page_title: "bitbucketdc_project_default_reviewers Resource - bitbucketdc"
description: |-
  Adds default reviewers to pull requests in a project whose source and target branches match.
---

# bitbucketdc_project_default_reviewers (Resource)

Adds default reviewers to pull requests in every repository in a project whose source and target branches match.
Repositories inherit these conditions and can add their own with `bitbucketdc_repository_default_reviewers`.

Bitbucket only accepts reviewers who can read the repository. If the same configuration grants that access,
add `depends_on` so the permission exists first.
Reviewer groups (Bitbucket 9 and later) are not supported yet; applying this resource removes reviewer groups added to the condition by hand.

## Example Usage

```terraform
# Every pull request into main gets two reviewers; one approval is required.
resource "bitbucketdc_project_default_reviewers" "main" {
  project_key         = "PLAT"
  source_matcher_type = "ANY_REF"
  target_matcher_type = "BRANCH"
  target_matcher_id   = "refs/heads/main"
  reviewers           = ["alice", "bob"]
  required_approvals  = 1
}
```

## Schema

### Required

- `project_key` (String) Project key, for example `PLAT`. Changing it replaces the resource.
- `source_matcher_type` (String) How the source branch is matched: `ANY_REF`, `BRANCH` (full ref such as `refs/heads/main`), `PATTERN` (such as `feature/*`), `MODEL_BRANCH` (`development` or `production`) or `MODEL_CATEGORY` (`FEATURE`, `BUGFIX`, `HOTFIX` or `RELEASE`).
- `target_matcher_type` (String) How the target branch is matched: `ANY_REF`, `BRANCH` (full ref such as `refs/heads/main`), `PATTERN` (such as `feature/*`), `MODEL_BRANCH` (`development` or `production`) or `MODEL_CATEGORY` (`FEATURE`, `BUGFIX`, `HOTFIX` or `RELEASE`).
- `reviewers` (Set of String) Usernames added as reviewers. Each needs at least read access to the repository.

### Optional

- `source_matcher_id` (String) The branch, pattern or branching model value to match. Leave it out with `ANY_REF`.
- `target_matcher_id` (String) The branch, pattern or branching model value to match. Leave it out with `ANY_REF`.
- `required_approvals` (Number) How many of these reviewers must approve before the pull request can be merged. Defaults to `0`. Cannot be more than the number of reviewers.

### Read-Only

- `id` (String) `<project_key>/<condition_id>`.
- `condition_id` (Number) Bitbucket's ID for the condition.

## Import

List condition IDs with a `GET` on `/rest/default-reviewers/1.0/projects/<project_key>/conditions`.

```shell
tofu import bitbucketdc_project_default_reviewers.example PLAT/3
```
