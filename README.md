# terraform-provider-bitbucketdc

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
| `bitbucketdc_project_permission_user` | planned |
| `bitbucketdc_repository_permission_group` / `_user` | planned |
| `bitbucketdc_project_branch_permission` | planned |
| `bitbucketdc_repository_branch_permission` | planned |
| `bitbucketdc_default_reviewers` (project and repository) | planned |
| `bitbucketdc_merge_check` (project and repository) | planned |

Out of scope: instance administration such as licenses, mail servers and plugins.

## Development

Requires Go (see `go.mod`).

```shell
make build   # compile
make test    # unit tests
make lint    # golangci-lint
```

Acceptance tests run against a real, throwaway Bitbucket Data Center instance:

```shell
export BITBUCKET_DC_URL=http://localhost:7990
export BITBUCKET_DC_TOKEN=...
export BITBUCKET_DC_TEST_PROJECT=TEST
export BITBUCKET_DC_TEST_GROUP=test-group
make testacc
```

Never point them at a production instance.

## Prior art

[gavinbunney/terraform-provider-bitbucketserver](https://github.com/gavinbunney/terraform-provider-bitbucketserver)
(MPL-2.0, last released 2022) showed how much of the Bitbucket Server API can be driven from Terraform.
This provider is a new implementation on the Terraform Plugin Framework.

## License

[MPL-2.0](LICENSE)
