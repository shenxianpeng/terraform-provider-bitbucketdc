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

func testAccBranchPermissionGone(t *testing.T, resourceType string) resource.TestCheckFunc {
	return testAccCheckGone(t, resourceType, func(c *client.Client, a map[string]string) error {
		id, _ := strconv.ParseInt(a["restriction_id"], 10, 64)
		b, err := c.GetBranchRestriction(t.Context(), scopeFromAttrs(a), id)
		if client.IsNotFound(err) || (err == nil && b.Scope != scopeFromAttrs(a).ScopeType()) {
			return nil
		}
		if err != nil {
			return err
		}
		return errors.New("still exists")
	})
}

func TestAccProjectBranchPermission(t *testing.T) {
	e := testAccEnv()
	addr := "bitbucketdc_project_branch_permission.test"
	sameID := statecheck.CompareValue(compare.ValuesSame())
	testAccPreCheck(t) // before creating the access key below
	keyID := testAccProjectAccessKey(t, e.project)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccBranchPermissionGone(t, "bitbucketdc_project_branch_permission"),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "bitbucketdc_project_branch_permission" "test" {
  project_key   = %q
  type          = "no-deletes"
  matcher_type  = "BRANCH"
  matcher_id    = "refs/heads/main"
  exempt_groups = [%q]
}
`, e.project, e.group),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID.AddStateValue(addr, tfjsonpath.New("restriction_id")),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("exempt_groups"), knownvalue.SetExact([]knownvalue.Check{knownvalue.StringExact(e.group)})),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("exempt_users"), knownvalue.SetSizeExact(0)),
				},
			},
			{ResourceName: addr, ImportState: true, ImportStateVerify: true},
			{
				// Exemptions change in place: same restriction, same ID.
				Config: fmt.Sprintf(`
resource "bitbucketdc_project_branch_permission" "test" {
  project_key           = %q
  type                  = "no-deletes"
  matcher_type          = "BRANCH"
  matcher_id            = "refs/heads/main"
  exempt_users          = [%q]
  exempt_access_key_ids = [%d]
}
`, e.project, e.user, keyID),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					sameID.AddStateValue(addr, tfjsonpath.New("restriction_id")),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("exempt_users"), knownvalue.SetExact([]knownvalue.Check{knownvalue.StringExact(e.user)})),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("exempt_groups"), knownvalue.SetSizeExact(0)),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("exempt_access_key_ids"), knownvalue.SetSizeExact(1)),
				},
			},
			{
				// A different type or branch is a different restriction.
				Config: fmt.Sprintf(`
resource "bitbucketdc_project_branch_permission" "test" {
  project_key  = %q
  type         = "read-only"
  matcher_type = "ANY_REF"
}
`, e.project),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionDestroyBeforeCreate)},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("matcher_id"), knownvalue.StringExact(client.AnyRefMatcherID)),
				},
			},
			{
				// no-creates stops matching branches from being created.
				Config: fmt.Sprintf(`
resource "bitbucketdc_project_branch_permission" "test" {
  project_key   = %q
  type          = "no-creates"
  matcher_type  = "PATTERN"
  matcher_id    = "feature/*"
  exempt_groups = [%q]
}
`, e.project, e.group),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionDestroyBeforeCreate)},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("type"), knownvalue.StringExact("no-creates")),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("matcher_id"), knownvalue.StringExact("feature/*")),
				},
			},
			{ResourceName: addr, ImportState: true, ImportStateVerify: true},
		},
	})
}

func TestAccRepositoryBranchPermission(t *testing.T) {
	e := testAccEnv()
	addr := "bitbucketdc_repository_branch_permission.test"
	config := func(users string) string {
		return fmt.Sprintf(`
resource "bitbucketdc_repository_branch_permission" "test" {
  project_key     = %q
  repository_slug = %q
  type            = "pull-request-only"
  matcher_type    = "PATTERN"
  matcher_id      = "release/*"
  exempt_users    = [%s]
}
`, e.project, e.repo, users)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccBranchPermissionGone(t, "bitbucketdc_repository_branch_permission"),
		Steps: []resource.TestStep{
			{
				Config: config(""),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("matcher_id"), knownvalue.StringExact("release/*")),
				},
			},
			{ResourceName: addr, ImportState: true, ImportStateVerify: true},
			{
				Config: config(strconv.Quote(e.user)),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)},
				},
			},
		},
	})
}
