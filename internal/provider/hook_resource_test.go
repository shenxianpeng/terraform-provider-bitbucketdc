// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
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

func testAccRepositoryHookInherited(t *testing.T) resource.TestCheckFunc {
	return testAccCheckGone(t, "bitbucketdc_repository_hook", func(c *client.Client, a map[string]string) error {
		h, err := c.GetHook(t.Context(), scopeFromAttrs(a), a["hook_key"])
		if err != nil {
			return err
		}
		if h.Scope != "PROJECT" {
			return fmt.Errorf("repository still has its own setting (scope %s)", h.Scope)
		}
		return nil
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
		CheckDestroy: testAccRepositoryHookInherited(t),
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

// Bitbucket returns hook settings compact and in its own key order, with
// <, > and & unescaped. An import must still match jsonencode() exactly.
func TestAccRepositoryHookImportMatchesJSONEncode(t *testing.T) {
	e := testAccEnv()
	addr := "bitbucketdc_repository_hook.test"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			scope := client.Scope{ProjectKey: e.project, RepositorySlug: e.repo}
			stored := json.RawMessage(`{"zeta":"x<y>&z","requiredCount":"2","alpha":"a"}`)
			if err := testAccClient(t).EnableHook(t.Context(), scope, minApprovalsHook, stored); err != nil {
				t.Fatal(err)
			}
		},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccRepositoryHookInherited(t),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
import {
  to = bitbucketdc_repository_hook.test
  id = "%[1]s/%[2]s/%[3]s"
}

resource "bitbucketdc_repository_hook" "test" {
  project_key     = %[1]q
  repository_slug = %[2]q
  hook_key        = %[3]q
  enabled         = true
  settings        = jsonencode({ zeta = "x<y>&z", requiredCount = "2", alpha = "a" })
}
`, e.project, e.repo, minApprovalsHook),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionNoop)},
				},
			},
		},
	})
}

// testAccStoredHookSettings checks the settings Bitbucket stores for a repository hook.
func testAccStoredHookSettings(t *testing.T, key string, want map[string]any) resource.TestCheckFunc {
	return func(*terraform.State) error {
		e := testAccEnv()
		raw, err := testAccClient(t).GetHookSettings(t.Context(), client.Scope{ProjectKey: e.project, RepositorySlug: e.repo}, key)
		if err != nil {
			return err
		}
		var got map[string]any
		if err := json.Unmarshal(raw, &got); err != nil {
			return err
		}
		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("stored settings %v, want %v", got, want)
		}
		return nil
	}
}

// Secrets stored in hook settings stay out of state and survive edits to
// the other settings.
func TestAccRepositoryHookSecrets(t *testing.T) {
	e := testAccEnv()
	addr := "bitbucketdc_repository_hook.test"
	config := func(extra string) string {
		return fmt.Sprintf(`
resource "bitbucketdc_repository_hook" "test" {
  project_key     = %q
  repository_slug = %q
  hook_key        = %q
  enabled         = true
%s
}
`, e.project, e.repo, minApprovalsHook, extra)
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			scope := client.Scope{ProjectKey: e.project, RepositorySlug: e.repo}
			stored := json.RawMessage(`{"requiredCount":"2","apiToken":"stored-secret"}`)
			if err := testAccClient(t).EnableHook(t.Context(), scope, minApprovalsHook, stored); err != nil {
				t.Fatal(err)
			}
		},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccRepositoryHookInherited(t),
		Steps: []resource.TestStep{
			{
				// Import leaves the token out of settings.
				Config: fmt.Sprintf(`
import {
  to = bitbucketdc_repository_hook.test
  id = "%s/%s/%s"
}
`, e.project, e.repo, minApprovalsHook) + config(`  settings = jsonencode({ requiredCount = "2" })`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionNoop)},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("settings"), knownvalue.StringExact(`{"requiredCount":"2"}`)),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("sensitive_settings"), knownvalue.Null()),
				},
			},
			{
				// Changing other settings keeps the stored token.
				Config: config(`  settings = jsonencode({ requiredCount = "3" })`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)},
				},
				Check: testAccStoredHookSettings(t, minApprovalsHook, map[string]any{"requiredCount": "3", "apiToken": "stored-secret"}),
			},
			{
				// sensitive_settings sets it.
				Config: config(`  settings           = jsonencode({ requiredCount = "3" })
  sensitive_settings = jsonencode({ apiToken = "new-secret" })`),
				Check: testAccStoredHookSettings(t, minApprovalsHook, map[string]any{"requiredCount": "3", "apiToken": "new-secret"}),
			},
			{ResourceName: addr, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"sensitive_settings"}},
		},
	})
}
