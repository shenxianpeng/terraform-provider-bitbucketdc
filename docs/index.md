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

## Retries

Requests that hit Bitbucket's rate limiting (HTTP 429) or a temporary gateway error (502, 503, 504, or a
dropped connection) are retried up to 5 times in total, with exponential backoff and jitter. A 429 waits as
long as its `Retry-After` header asks, up to one minute. `POST` requests, which create objects, are retried
only on 429, so a condition is never created twice. Interrupting the run stops the retries.

## Schema

### Optional

- `server_url` (String) Base URL of the Bitbucket Data Center instance. Falls back to `BITBUCKET_DC_URL`.
- `token` (String, Sensitive) HTTP access token. Falls back to `BITBUCKET_DC_TOKEN`.
