# Contributing

Bug reports, fixes and new resources are welcome.

## Before you start

For anything bigger than a small fix, open an issue first and describe what you want to manage and
which Bitbucket REST endpoints it needs. That saves you from building something that does not fit.

## Development setup

You need Go (version in `go.mod`), Docker, Node.js, and Terraform or OpenTofu.

```shell
make build   # compile
make test    # unit tests
make lint    # golangci-lint
```

## Acceptance tests

Every resource has acceptance tests that run against a real, throwaway Bitbucket Data Center in Docker.
The steps are in the README under *Development*. You need Atlassian's free
[timebomb license](https://developer.atlassian.com/platform/marketplace/timebomb-licenses-for-testing-server-apps/)
for Bitbucket Data Center.

Never point acceptance tests at a Bitbucket instance that real people use. The tests create and delete
permissions, branch restrictions and hook settings.

A new resource needs acceptance tests that cover create, import, an in-place update and destroy,
and should pass with both Terraform and OpenTofu.

## Pull requests

- One topic per pull request.
- Add docs under `docs/resources/` and an example under `examples/resources/` for any new resource.
- Add a line to `CHANGELOG.md` under *Unreleased*.
- Describe what you verified against a real Bitbucket, and on which version.

By contributing you agree that your work is released under the Apache-2.0 license.
