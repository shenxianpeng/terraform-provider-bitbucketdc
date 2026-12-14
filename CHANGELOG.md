## Unreleased

- Provider configuration: `server_url` and `token`, with `BITBUCKET_DC_URL` and `BITBUCKET_DC_TOKEN` fallbacks.
- New resources: `bitbucketdc_project_permission_group`, `bitbucketdc_project_permission_user`, `bitbucketdc_repository_permission_group`, `bitbucketdc_repository_permission_user`.
- New resources: `bitbucketdc_project_branch_permission`, `bitbucketdc_repository_branch_permission`, `bitbucketdc_project_default_reviewers`, `bitbucketdc_repository_default_reviewers`, `bitbucketdc_project_hook`, `bitbucketdc_repository_hook`.
- Branch permissions accept the `no-creates` restriction type, so existing `no-creates` restrictions can be imported and managed.
- Hook `settings` read from Bitbucket are normalized to `jsonencode()` form, so an imported hook with several settings keys no longer shows an update on every plan.
- Hooks: new `sensitive_settings` attribute for secrets such as mirror passwords. Secret-looking keys are no longer read into `settings`, so import, plan output and generated configuration do not show them, and saving `settings` keeps secrets already stored in Bitbucket.
- Requests are retried on rate limiting (429, honouring `Retry-After`) and on 502, 503, 504 and connection errors, with exponential backoff. `POST` is retried only on 429.
