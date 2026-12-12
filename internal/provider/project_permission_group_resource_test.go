// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestParseProjectGroupID(t *testing.T) {
	cases := []struct {
		id, key, group string
		ok             bool
	}{
		{"PLAT/developers", "PLAT", "developers", true},
		{"PLAT/team/backend", "PLAT", "team/backend", true},
		{"PLAT", "", "", false},
		{"/developers", "", "", false},
		{"PLAT/", "", "", false},
	}
	for _, tc := range cases {
		key, group, err := parseProjectGroupID(tc.id)
		if (err == nil) != tc.ok || key != tc.key || group != tc.group {
			t.Errorf("parseProjectGroupID(%q) = %q, %q, %v", tc.id, key, group, err)
		}
	}
}

func TestAccProjectPermissionGroup(t *testing.T) {
	project := os.Getenv("BITBUCKET_DC_TEST_PROJECT")
	group := os.Getenv("BITBUCKET_DC_TEST_GROUP")
	config := func(perm string) string {
		return fmt.Sprintf(`
resource "bitbucketdc_project_permission_group" "test" {
  project_key = %q
  group       = %q
  permission  = %q
}
`, project, group, perm)
	}
	addr := "bitbucketdc_project_permission_group.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("PROJECT_READ"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("permission"), knownvalue.StringExact("PROJECT_READ")),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("id"), knownvalue.StringExact(project+"/"+group)),
				},
			},
			{
				ResourceName:      addr,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: config("PROJECT_WRITE"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("permission"), knownvalue.StringExact("PROJECT_WRITE")),
				},
			},
		},
	})
}
