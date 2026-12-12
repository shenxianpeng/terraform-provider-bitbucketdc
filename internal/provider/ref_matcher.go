// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/shenxianpeng/terraform-provider-bitbucketdc/internal/client"
)

const matcherTypeDoc = "`ANY_REF` (every branch), `BRANCH` (one branch, by full ref such as `refs/heads/main`), " +
	"`PATTERN` (a branch pattern such as `release/*`), `MODEL_BRANCH` (`development` or `production` from the branching model) " +
	"or `MODEL_CATEGORY` (`FEATURE`, `BUGFIX`, `HOTFIX` or `RELEASE` from the branching model)."

// matcherAttributes returns <prefix>matcher_type and <prefix>matcher_id.
func matcherAttributes(prefix, what string, extra ...planmodifier.String) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		prefix + "matcher_type": schema.StringAttribute{
			MarkdownDescription: "How " + what + " is matched: " + matcherTypeDoc,
			Required:            true,
			Validators:          []validator.String{stringvalidator.OneOf(client.RefMatcherTypes...)},
			PlanModifiers:       extra,
		},
		prefix + "matcher_id": schema.StringAttribute{
			MarkdownDescription: "The branch, pattern or branching model value to match. Leave it out with `ANY_REF`.",
			Optional:            true,
			Computed:            true,
			PlanModifiers:       append([]planmodifier.String{anyRefMatcherID{typeAttr: prefix + "matcher_type"}}, extra...),
		},
	}
}

// validateMatcher checks that matcher_id is set unless the type is ANY_REF.
func validateMatcher(matcherType, matcherID types.String, idPath path.Path) diag.Diagnostics {
	var diags diag.Diagnostics
	if matcherType.IsUnknown() || matcherType.IsNull() || matcherID.IsUnknown() {
		return diags
	}
	t := matcherType.ValueString()
	switch {
	case t == client.MatchAnyRef && !matcherID.IsNull() && matcherID.ValueString() != client.AnyRefMatcherID:
		diags.AddAttributeError(idPath, "Unexpected matcher ID", "Leave the matcher ID out when the matcher type is ANY_REF.")
	case t != client.MatchAnyRef && (matcherID.IsNull() || strings.TrimSpace(matcherID.ValueString()) == ""):
		diags.AddAttributeError(idPath, "Missing matcher ID", "Set the matcher ID when the matcher type is "+t+".")
	}
	return diags
}

// anyRefMatcherID fills in Bitbucket's fixed ID for ANY_REF matchers, so the
// attribute can be left out of the configuration.
type anyRefMatcherID struct{ typeAttr string }

func (m anyRefMatcherID) Description(context.Context) string {
	return "Defaults to " + client.AnyRefMatcherID + " for ANY_REF matchers."
}

func (m anyRefMatcherID) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (m anyRefMatcherID) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if !req.ConfigValue.IsNull() {
		return
	}
	var t types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root(m.typeAttr), &t)...)
	if t.ValueString() == client.MatchAnyRef {
		resp.PlanValue = types.StringValue(client.AnyRefMatcherID)
	}
}
