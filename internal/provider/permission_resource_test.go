// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/shenxianpeng/terraform-provider-bitbucketdc/internal/client"
)

func TestPermissionParseID(t *testing.T) {
	project := &permissionResource{kind: permissionKind{"_project_permission_group", false, client.Group, client.ProjectPermissions}}
	repo := &permissionResource{kind: permissionKind{"_repository_permission_user", true, client.User, client.RepoPermissions}}
	cases := []struct {
		r                   *permissionResource
		id, key, slug, name string
		ok                  bool
	}{
		{project, "PLAT/developers", "PLAT", "", "developers", true},
		{project, "PLAT/team/backend", "PLAT", "", "team/backend", true},
		{project, "PLAT", "", "", "", false},
		{project, "/developers", "", "", "", false},
		{project, "PLAT/", "", "", "", false},
		{repo, "PLAT/api/alice", "PLAT", "api", "alice", true},
		{repo, "PLAT/api", "", "", "", false},
		{repo, "PLAT//alice", "", "", "", false},
	}
	for _, tc := range cases {
		m, err := tc.r.parseID(tc.id)
		if (err == nil) != tc.ok {
			t.Errorf("%s parseID(%q) error = %v, want ok=%v", tc.r.kind.typeSuffix, tc.id, err, tc.ok)
			continue
		}
		if !tc.ok {
			continue
		}
		if m.ProjectKey.ValueString() != tc.key || m.RepositorySlug.ValueString() != tc.slug || m.Name.ValueString() != tc.name {
			t.Errorf("%s parseID(%q) = %q %q %q", tc.r.kind.typeSuffix, tc.id, m.ProjectKey.ValueString(), m.RepositorySlug.ValueString(), m.Name.ValueString())
		}
	}
}

// testAccPermission runs create, import and update for one permission resource.
func testAccPermission(t *testing.T, resourceType, scopeAttrs, principalAttr, principal, wantID, first, second string) {
	t.Helper()
	config := func(perm string) string {
		return fmt.Sprintf(`
resource %q "test" {
%s
  %s = %q
  permission = %q
}
`, resourceType, scopeAttrs, principalAttr, principal, perm)
	}
	addr := resourceType + ".test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(first),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("permission"), knownvalue.StringExact(first)),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("id"), knownvalue.StringExact(wantID)),
				},
			},
			{ResourceName: addr, ImportState: true, ImportStateVerify: true},
			{
				Config: config(second),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("permission"), knownvalue.StringExact(second)),
				},
			},
		},
	})
}

func TestAccProjectPermissionGroup(t *testing.T) {
	p, g := os.Getenv("BITBUCKET_DC_TEST_PROJECT"), os.Getenv("BITBUCKET_DC_TEST_GROUP")
	testAccPermission(t, "bitbucketdc_project_permission_group", fmt.Sprintf("  project_key = %q", p),
		"group", g, p+"/"+g, "PROJECT_READ", "PROJECT_WRITE")
}

func TestAccProjectPermissionUser(t *testing.T) {
	p, u := os.Getenv("BITBUCKET_DC_TEST_PROJECT"), os.Getenv("BITBUCKET_DC_TEST_USER")
	testAccPermission(t, "bitbucketdc_project_permission_user", fmt.Sprintf("  project_key = %q", p),
		"user", u, p+"/"+u, "PROJECT_WRITE", "PROJECT_ADMIN")
}

func TestAccRepositoryPermissionGroup(t *testing.T) {
	p, r, g := os.Getenv("BITBUCKET_DC_TEST_PROJECT"), os.Getenv("BITBUCKET_DC_TEST_REPO"), os.Getenv("BITBUCKET_DC_TEST_GROUP")
	testAccPermission(t, "bitbucketdc_repository_permission_group", fmt.Sprintf("  project_key = %q\n  repository_slug = %q", p, r),
		"group", g, p+"/"+r+"/"+g, "REPO_READ", "REPO_WRITE")
}

func TestAccRepositoryPermissionUser(t *testing.T) {
	p, r, u := os.Getenv("BITBUCKET_DC_TEST_PROJECT"), os.Getenv("BITBUCKET_DC_TEST_REPO"), os.Getenv("BITBUCKET_DC_TEST_USER")
	testAccPermission(t, "bitbucketdc_repository_permission_user", fmt.Sprintf("  project_key = %q\n  repository_slug = %q", p, r),
		"user", u, p+"/"+r+"/"+u, "REPO_WRITE", "REPO_ADMIN")
}
