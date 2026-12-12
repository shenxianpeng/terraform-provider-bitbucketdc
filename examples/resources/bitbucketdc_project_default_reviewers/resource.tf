# Every pull request into main gets two reviewers; one approval is required.
resource "bitbucketdc_project_default_reviewers" "main" {
  project_key         = "PLAT"
  source_matcher_type = "ANY_REF"
  target_matcher_type = "BRANCH"
  target_matcher_id   = "refs/heads/main"
  reviewers           = ["alice", "bob"]
  required_approvals  = 1
}
