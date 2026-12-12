# terraform-provider-bitbucketdc

[![Tests](https://github.com/shenxianpeng/terraform-provider-bitbucketdc/actions/workflows/test.yml/badge.svg)](https://github.com/shenxianpeng/terraform-provider-bitbucketdc/actions/workflows/test.yml)
[![Acceptance tests](https://github.com/shenxianpeng/terraform-provider-bitbucketdc/actions/workflows/acceptance.yml/badge.svg)](https://github.com/shenxianpeng/terraform-provider-bitbucketdc/actions/workflows/acceptance.yml)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

An OpenTofu / Terraform provider for Bitbucket Data Center, focused on access control:
project and repository permissions, branch permissions, default reviewers and merge checks.

It exists because Bitbucket Data Center has no maintained provider, and no single place that shows
who can do what across hundreds of repositories. With this provider those rules live in code,
change through pull requests, and drift shows up in `plan`.

> Status: early development. Not published to a registry yet.

## Example

```terraform
terraform {
  required_providers {
    bitbucketdc = {
      source = "shenxianpeng/bitbucketdc"
    }
  }
}

provider "bitbucketdc" {
  server_url = "https://bitbucket.example.com" # or BITBUCKET_DC_URL
  # token comes from BITBUCKET_DC_TOKEN
}

resource "bitbucketdc_project_permission_group" "developers" {
  project_key = "PLAT"
  group       = "platform-developers"
  permission  = "PROJECT_WRITE"
}
```

The provider uses the standard plugin protocol, so the same binary works with both `tofu` and `terraform`.

## Resources

| Resource | Status |
| --- | --- |
| `bitbucketdc_project_permission_group` | available |
| `bitbucketdc_project_permission_user` | available |
| `bitbucketdc_repository_permission_group` | available |
| `bitbucketdc_repository_permission_user` | available |
| `bitbucketdc_project_branch_permission` | available |
| `bitbucketdc_repository_branch_permission` | available |
| `bitbucketdc_project_default_reviewers` | available |
| `bitbucketdc_repository_default_reviewers` | available |
| `bitbucketdc_project_hook` (merge checks and pre-receive hooks) | available |
| `bitbucketdc_repository_hook` (merge checks and pre-receive hooks) | available |

Out of scope: instance administration such as licenses, mail servers and plugins.

## Migrating from the bitbucketserver provider

If you manage Bitbucket with
[gavinbunney/bitbucketserver](https://github.com/gavinbunney/terraform-provider-bitbucketserver),
you can move to this provider without touching Bitbucket. The import IDs are the same; only the
resource names and two argument names change.

| bitbucketserver | bitbucketdc |
|---|---|
| `bitbucketserver_project_permissions_group` | `bitbucketdc_project_permission_group` |
| `bitbucketserver_project_permissions_user` | `bitbucketdc_project_permission_user` |
| `bitbucketserver_repository_permissions_group` | `bitbucketdc_repository_permission_group` |
| `bitbucketserver_repository_permissions_user` | `bitbucketdc_repository_permission_user` |

Arguments: `project` becomes `project_key`, `repository` becomes `repository_slug`.
`group`, `user` and `permission` are unchanged.

For each resource, replace the old block with a `removed` block, an `import` block and the new resource,
then apply once:

```hcl
removed {
  from = bitbucketserver_project_permissions_group.devs
  lifecycle {
    destroy = false
  }
}

import {
  to = bitbucketdc_project_permission_group.devs
  id = "PLAT/developers" # same ID the old provider used
}

resource "bitbucketdc_project_permission_group" "devs" {
  project_key = "PLAT"
  group       = "developers"
  permission  = "PROJECT_WRITE"
}
```

Keep the old `provider "bitbucketserver"` block for this apply: the CLI still loads that provider to
drop its resources from state. The plan should show only imports and forgotten resources, nothing to
add, change or destroy. Afterwards, delete the `removed` and `import` blocks and the old provider.

Tested against Bitbucket Data Center 11.0.0 with bitbucketserver 1.7.1, Terraform 1.14.3 and OpenTofu 1.13.10.
Mappings for the other resources will be added here as they land.

## Development

Requires Go (see `go.mod`).

```shell
make build   # compile
make test    # unit tests
make lint    # golangci-lint
```

Acceptance tests run against a real, throwaway Bitbucket Data Center in Docker. You need Atlassian's
[10-user, 3-hour timebomb license](https://developer.atlassian.com/platform/marketplace/timebomb-licenses-for-testing-server-apps/)
for Bitbucket Data Center:

```shell
export BITBUCKET_DC_LICENSE='<timebomb license>'
scripts/acc/start.sh                                   # starts atlassian/bitbucket on :7990
(cd scripts/acc && npm install && node bootstrap.js) > acc.env   # project, repo, group, user, token
source acc.env
make testacc                                           # uses terraform on PATH
TF_ACC_TERRAFORM_PATH=$(command -v tofu) TF_ACC_PROVIDER_HOST=registry.opentofu.org make testacc
```

CI runs the same steps with Terraform and OpenTofu when the `BITBUCKET_DC_LICENSE` repository secret is set.
Never point acceptance tests at a production instance.

## License

[Apache-2.0](LICENSE)
