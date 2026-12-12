// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestParseNumericScopedID(t *testing.T) {
	cases := []struct {
		id         string
		repository bool
		key, slug  string
		n          int64
		ok         bool
	}{
		{"PLAT/12", false, "PLAT", "", 12, true},
		{"PLAT/api/7", true, "PLAT", "api", 7, true},
		{"PLAT/api", true, "", "", 0, false},
		{"PLAT/x", false, "", "", 0, false},
		{"PLAT/0", false, "", "", 0, false},
		{"PLAT//3", true, "", "", 0, false},
	}
	for _, tc := range cases {
		s, n, err := parseNumericScopedID(tc.id, tc.repository, "restriction_id")
		if (err == nil) != tc.ok {
			t.Errorf("parseNumericScopedID(%q, %v) error = %v, want ok=%v", tc.id, tc.repository, err, tc.ok)
			continue
		}
		if tc.ok && (s.ProjectKey.ValueString() != tc.key || s.RepositorySlug.ValueString() != tc.slug || n != tc.n) {
			t.Errorf("parseNumericScopedID(%q) = %q %q %d", tc.id, s.ProjectKey.ValueString(), s.RepositorySlug.ValueString(), n)
		}
	}
}

func TestParseScopedIDKeepsColons(t *testing.T) {
	s, key, err := parseScopedID("PLAT/api/com.example:my-hook", true, "hook_key")
	if err != nil || s.RepositorySlug.ValueString() != "api" || key != "com.example:my-hook" {
		t.Fatalf("got %q %q %v", s.RepositorySlug.ValueString(), key, err)
	}
}

func TestValidateMatcher(t *testing.T) {
	p := path.Root("matcher_id")
	cases := []struct {
		typ, id string
		null    bool
		ok      bool
	}{
		{"ANY_REF", "", true, true},
		{"ANY_REF", "ANY_REF_MATCHER_ID", false, true},
		{"ANY_REF", "refs/heads/main", false, false},
		{"BRANCH", "", true, false},
		{"BRANCH", "  ", false, false},
		{"BRANCH", "refs/heads/main", false, true},
		{"MODEL_CATEGORY", "RELEASE", false, true},
	}
	for _, tc := range cases {
		id := types.StringValue(tc.id)
		if tc.null {
			id = types.StringNull()
		}
		diags := validateMatcher(types.StringValue(tc.typ), id, p)
		if diags.HasError() == tc.ok {
			t.Errorf("validateMatcher(%s, %q, null=%v) errors = %v, want ok=%v", tc.typ, tc.id, tc.null, diags, tc.ok)
		}
	}
	if validateMatcher(types.StringUnknown(), types.StringNull(), p).HasError() {
		t.Error("unknown matcher type should not fail validation")
	}
}
