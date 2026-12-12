// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/shenxianpeng/terraform-provider-bitbucketdc/internal/client"
)

func testAccDefaultReviewersGone(t *testing.T, resourceType string) resource.TestCheckFunc {
	return testAccCheckGone(t, resourceType, func(c *client.Client, a map[string]string) error {
		id, _ := strconv.ParseInt(a["condition_id"], 10, 64)
		_, found, err := c.GetDefaultReviewers(t.Context(), scopeFromAttrs(a), id)
		if err != nil {
			return err
		}
		if found {
			return errors.New("still exists")
		}
		return nil
	})
}

// testAccDefaultReviewers creates, imports and updates a default reviewer
// condition. Bitbucket only accepts reviewers who can read the repository,
// so the config also grants the test user accessType with permission.
func testAccDefaultReviewers(t *testing.T, resourceType, accessType, permission, scopeAttrs string) {
	e := testAccEnv()
	addr := resourceType + ".test"
	sameID := statecheck.CompareValue(compare.ValuesSame())
	config := func(source string, approvals int) string {
		return fmt.Sprintf(`
resource %[1]q "access" {
%[2]s
  user       = %[3]q
  permission = %[4]q
}

resource %[5]q "test" {
%[2]s
  %[6]s
  target_matcher_type = "BRANCH"
  target_matcher_id   = "refs/heads/main"
  reviewers           = [%[3]q]
  required_approvals  = %[7]d

  depends_on = [%[1]s.access]
}
`, accessType, scopeAttrs, e.user, permission, resourceType, source, approvals)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccDefaultReviewersGone(t, resourceType),
		Steps: []resource.TestStep{
			{
				Config: config(`source_matcher_type = "ANY_REF"`, 1),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID.AddStateValue(addr, tfjsonpath.New("condition_id")),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("source_matcher_id"), knownvalue.StringExact(client.AnyRefMatcherID)),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("reviewers"), knownvalue.SetExact([]knownvalue.Check{knownvalue.StringExact(e.user)})),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("required_approvals"), knownvalue.Int64Exact(1)),
				},
			},
			{ResourceName: addr, ImportState: true, ImportStateVerify: true},
			{
				Config: config("source_matcher_type = \"PATTERN\"\n  source_matcher_id = \"feature/*\"", 0),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					sameID.AddStateValue(addr, tfjsonpath.New("condition_id")),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("source_matcher_id"), knownvalue.StringExact("feature/*")),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("required_approvals"), knownvalue.Int64Exact(0)),
				},
			},
		},
	})
}

func TestAccProjectDefaultReviewers(t *testing.T) {
	e := testAccEnv()
	testAccDefaultReviewers(t, "bitbucketdc_project_default_reviewers", "bitbucketdc_project_permission_user", "PROJECT_READ",
		fmt.Sprintf("  project_key = %q", e.project))
}

func TestAccRepositoryDefaultReviewers(t *testing.T) {
	e := testAccEnv()
	testAccDefaultReviewers(t, "bitbucketdc_repository_default_reviewers", "bitbucketdc_repository_permission_user", "REPO_READ",
		fmt.Sprintf("  project_key     = %q\n  repository_slug = %q", e.project, e.repo))
}
