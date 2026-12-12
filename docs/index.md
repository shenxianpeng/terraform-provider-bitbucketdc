---
page_title: "bitbucketdc Provider"
description: |-
  Manage Bitbucket Data Center permissions and branch rules as code.
---

# bitbucketdc Provider

Manage Bitbucket Data Center permissions and branch rules with OpenTofu or Terraform.

## Example Usage

```terraform
terraform {
  required_providers {
    bitbucketdc = {
      source = "shenxianpeng/bitbucketdc"
    }
  }
}

provider "bitbucketdc" {
  server_url = "https://bitbucket.example.com"
}
```

## Authentication

Use an [HTTP access token](https://confluence.atlassian.com/bitbucketserver/http-access-tokens-939515499.html)
from an account that is admin on the projects you manage. Pass it as `token` or set `BITBUCKET_DC_TOKEN`.

## Schema

### Optional

- `server_url` (String) Base URL of the Bitbucket Data Center instance. Falls back to `BITBUCKET_DC_URL`.
- `token` (String, Sensitive) HTTP access token. Falls back to `BITBUCKET_DC_TOKEN`.
