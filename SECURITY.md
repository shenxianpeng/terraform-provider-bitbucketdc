# Security policy

## Reporting a vulnerability

Please do not open a public issue for security problems.

Report them privately through GitHub instead: open the repository's **Security** tab and choose
**Report a vulnerability**. Include the provider version, the Bitbucket Data Center version, and the
steps or configuration that show the problem.

This is a one-maintainer project, so replies are not instant, but every report is read. Fixes go into
the next release, and the advisory is published once a fixed version is available.

## Supported versions

Only the latest release gets security fixes.

## Scope

In scope: anything in this provider that could leak the access token, apply settings other than the
ones in the configuration, or send credentials anywhere other than the configured `server_url`.

Out of scope: vulnerabilities in Bitbucket Data Center itself (report those to
[Atlassian](https://www.atlassian.com/trust/security/report-a-vulnerability)), and in OpenTofu or Terraform.
