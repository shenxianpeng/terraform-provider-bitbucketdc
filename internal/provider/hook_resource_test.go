// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"errors"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/shenxianpeng/terraform-provider-bitbucketdc/internal/client"
)

const (
	minApprovalsHook = "com.atlassian.bitbucket.server.bitbucket-bundled-hooks:requiredApproversMergeHook"
	forcePushHook    = "com.atlassian.bitbucket.server.bitbucket-bundled-hooks:force-push-hook"
)

func TestAccProjectHook(t *testing.T) {
	e := testAccEnv()
	addr := "bitbucketdc_project_hook.test"
	config := func(enabled bool, count string) string {
		return fmt.Sprintf(`
resource "bitbucketdc_project_hook" "test" {
  project_key = %q
  hook_key    = %q
  enabled     = %t
  settings    = jsonencode({ requiredCount = %q })
}
`, e.project, minApprovalsHook, enabled, count)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: testAccCheckGone(t, "bitbucketdc_project_hook", func(c *client.Client, a map[string]string) error {
			h, err := c.GetHook(t.Context(), scopeFromAttrs(a), a["hook_key"])
			if err != nil {
				return err
			}
			if h.Enabled {
				return errors.New("still enabled")
			}
			return nil
		}),
		Steps: []resource.TestStep{
			{
				Config: config(true, "2"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("id"), knownvalue.StringExact(e.project+"/"+minApprovalsHook)),
				},
			},
			// Import also reads settings.
			{ResourceName: addr, ImportState: true, ImportStateVerify: true},
			{
				Config: config(false, "3"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("enabled"), knownvalue.Bool(false)),
				},
			},
			{
				// Settings stored while the hook was off are read back.
				Config:             config(false, "3"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func TestAccRepositoryHook(t *testing.T) {
	e := testAccEnv()
	addr := "bitbucketdc_repository_hook.test"
	config := func(enabled bool) string {
		return fmt.Sprintf(`
resource "bitbucketdc_repository_hook" "test" {
  project_key     = %q
  repository_slug = %q
  hook_key        = %q
  enabled         = %t
}
`, e.project, e.repo, forcePushHook, enabled)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// Removing the resource hands the hook back to the project.
		CheckDestroy: testAccCheckGone(t, "bitbucketdc_repository_hook", func(c *client.Client, a map[string]string) error {
			h, err := c.GetHook(t.Context(), scopeFromAttrs(a), a["hook_key"])
			if err != nil {
				return err
			}
			if h.Scope != "PROJECT" {
				return fmt.Errorf("repository still has its own setting (scope %s)", h.Scope)
			}
			return nil
		}),
		Steps: []resource.TestStep{
			{
				Config: config(true),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("settings"), knownvalue.Null()),
				},
			},
			{ResourceName: addr, ImportState: true, ImportStateVerify: true},
			{
				// Off in the repository overrides the project rather than inheriting it.
				Config: config(false),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("enabled"), knownvalue.Bool(false)),
				},
			},
		},
	})
}
