// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/shenxianpeng/terraform-provider-bitbucketdc/internal/client"
)

// NewProjectBranchPermissionResource returns bitbucketdc_project_branch_permission.
func NewProjectBranchPermissionResource() resource.Resource {
	return &branchPermissionResource{repository: false}
}

// NewRepositoryBranchPermissionResource returns bitbucketdc_repository_branch_permission.
func NewRepositoryBranchPermissionResource() resource.Resource {
	return &branchPermissionResource{repository: true}
}

var (
	_ resource.Resource                   = &branchPermissionResource{}
	_ resource.ResourceWithConfigure      = &branchPermissionResource{}
	_ resource.ResourceWithImportState    = &branchPermissionResource{}
	_ resource.ResourceWithValidateConfig = &branchPermissionResource{}
)

type branchPermissionResource struct {
	repository bool
	client     *client.Client
}

type branchPermissionModel struct {
	scopeFields
	ID                 types.String
	RestrictionID      types.Int64
	Type               types.String
	MatcherType        types.String
	MatcherID          types.String
	ExemptUsers        types.Set
	ExemptGroups       types.Set
	ExemptAccessKeyIDs types.Set
}

func (m *branchPermissionModel) fields(repository bool) fields {
	f := fields{
		"id":                    &m.ID,
		"restriction_id":        &m.RestrictionID,
		"type":                  &m.Type,
		"matcher_type":          &m.MatcherType,
		"matcher_id":            &m.MatcherID,
		"exempt_users":          &m.ExemptUsers,
		"exempt_groups":         &m.ExemptGroups,
		"exempt_access_key_ids": &m.ExemptAccessKeyIDs,
	}
	m.add(f, repository)
	return f
}

func (r *branchPermissionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + scopeWord(r.repository) + "_branch_permission"
}

func (r *branchPermissionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := stringplanmodifier.RequiresReplace()
	emptyStrings := setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{}))

	idFormat := "`<project_key>/<restriction_id>`"
	if r.repository {
		idFormat = "`<project_key>/<repository_slug>/<restriction_id>`"
	}

	attrs := scopeAttributes(r.repository)
	attrs["id"] = schema.StringAttribute{
		MarkdownDescription: idFormat + ".",
		Computed:            true,
		PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
	attrs["restriction_id"] = schema.Int64Attribute{
		MarkdownDescription: "Bitbucket's ID for the restriction.",
		Computed:            true,
		PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
	}
	attrs["type"] = schema.StringAttribute{
		MarkdownDescription: "What is restricted: `read-only` (no pushes), `no-deletes` (branch cannot be deleted), " +
			"`fast-forward-only` (no history rewrites), `pull-request-only` (changes only through pull requests) " +
			"or `no-creates` (matching branches cannot be created).",
		Required:      true,
		Validators:    []validator.String{stringvalidator.OneOf(client.RestrictionTypes...)},
		PlanModifiers: []planmodifier.String{replace},
	}
	for k, v := range matcherAttributes("", "the branch", replace) {
		attrs[k] = v
	}
	attrs["exempt_users"] = schema.SetAttribute{
		MarkdownDescription: "Usernames that are not restricted. They must be licensed Bitbucket users.",
		ElementType:         types.StringType,
		Optional:            true,
		Computed:            true,
		Default:             emptyStrings,
	}
	attrs["exempt_groups"] = schema.SetAttribute{
		MarkdownDescription: "Groups whose members are not restricted.",
		ElementType:         types.StringType,
		Optional:            true,
		Computed:            true,
		Default:             emptyStrings,
	}
	attrs["exempt_access_key_ids"] = schema.SetAttribute{
		MarkdownDescription: "IDs of SSH access keys that are not restricted, for example a deploy key used by CI.",
		ElementType:         types.Int64Type,
		Optional:            true,
		Computed:            true,
		Default:             setdefault.StaticValue(types.SetValueMust(types.Int64Type, []attr.Value{})),
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: fmt.Sprintf("Restricts what can be done to matching branches in a %s. "+
			"Bitbucket keeps one restriction per type and branch matcher, so each pair can only be declared once per %s.",
			scopeWord(r.repository), scopeWord(r.repository)),
		Attributes: attrs,
	}
}

func (r *branchPermissionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if c := configureClient(req, resp); c != nil {
		r.client = c
	}
}

func (r *branchPermissionResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var t, id types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("matcher_type"), &t)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("matcher_id"), &id)...)
	resp.Diagnostics.Append(validateMatcher(t, id, path.Root("matcher_id"))...)
}

func (r *branchPermissionResource) toAPI(ctx context.Context, m branchPermissionModel) (client.BranchRestriction, diag.Diagnostics) {
	var diags diag.Diagnostics
	b := client.BranchRestriction{
		Type:    m.Type.ValueString(),
		Matcher: client.NewRefMatcher(m.MatcherType.ValueString(), m.MatcherID.ValueString()),
	}
	diags.Append(m.ExemptUsers.ElementsAs(ctx, &b.Users, false)...)
	diags.Append(m.ExemptGroups.ElementsAs(ctx, &b.Groups, false)...)
	diags.Append(m.ExemptAccessKeyIDs.ElementsAs(ctx, &b.AccessKeyIDs, false)...)
	return b, diags
}

func (r *branchPermissionResource) fromAPI(m *branchPermissionModel, b *client.BranchRestriction) diag.Diagnostics {
	var diags diag.Diagnostics
	m.RestrictionID = types.Int64Value(b.ID)
	m.ID = types.StringValue(m.id(r.repository, strconv.FormatInt(b.ID, 10)))
	m.Type = types.StringValue(b.Type)
	m.MatcherType = types.StringValue(b.Matcher.Type.ID)
	m.MatcherID = types.StringValue(b.Matcher.ID)
	var d diag.Diagnostics
	m.ExemptUsers, d = types.SetValueFrom(context.Background(), types.StringType, nonNilStrings(b.Users))
	diags.Append(d...)
	m.ExemptGroups, d = types.SetValueFrom(context.Background(), types.StringType, nonNilStrings(b.Groups))
	diags.Append(d...)
	ids := b.AccessKeyIDs
	if ids == nil {
		ids = []int64{}
	}
	m.ExemptAccessKeyIDs, d = types.SetValueFrom(context.Background(), types.Int64Type, ids)
	diags.Append(d...)
	return diags
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// save creates or updates: Bitbucket matches on type and matcher.
func (r *branchPermissionResource) save(ctx context.Context, plan getter, state setter, diags *diag.Diagnostics, verb string) {
	var m branchPermissionModel
	diags.Append(m.fields(r.repository).load(ctx, plan)...)
	if diags.HasError() {
		return
	}
	b, d := r.toAPI(ctx, m)
	diags.Append(d...)
	if diags.HasError() {
		return
	}
	got, err := r.client.SaveBranchRestriction(ctx, m.scope(), b)
	if err != nil {
		diags.AddError("Could not "+verb+" branch permission", err.Error())
		return
	}
	diags.Append(r.fromAPI(&m, got)...)
	diags.Append(m.fields(r.repository).save(ctx, state)...)
}

func (r *branchPermissionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.save(ctx, req.Plan.GetAttribute, resp.State.SetAttribute, &resp.Diagnostics, "create")
}

func (r *branchPermissionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.save(ctx, req.Plan.GetAttribute, resp.State.SetAttribute, &resp.Diagnostics, "update")
}

func (r *branchPermissionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m branchPermissionModel
	f := fields{"restriction_id": &m.RestrictionID}
	m.add(f, r.repository)
	resp.Diagnostics.Append(f.load(ctx, req.State.GetAttribute)...)
	if resp.Diagnostics.HasError() {
		return
	}
	got, err := r.client.GetBranchRestriction(ctx, m.scope(), m.RestrictionID.ValueInt64())
	// A repository endpoint also serves the project's restrictions; those are not this resource.
	if client.IsNotFound(err) || (err == nil && got.Scope != m.scope().ScopeType()) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not read branch permission", err.Error())
		return
	}
	resp.Diagnostics.Append(r.fromAPI(&m, got)...)
	resp.Diagnostics.Append(m.fields(r.repository).save(ctx, resp.State.SetAttribute)...)
}

func (r *branchPermissionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m branchPermissionModel
	f := fields{"restriction_id": &m.RestrictionID}
	m.add(f, r.repository)
	resp.Diagnostics.Append(f.load(ctx, req.State.GetAttribute)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteBranchRestriction(ctx, m.scope(), m.RestrictionID.ValueInt64())
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Could not delete branch permission", err.Error())
	}
}

func (r *branchPermissionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	s, id, err := parseNumericScopedID(req.ID, r.repository, "restriction_id")
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", err.Error())
		return
	}
	m := branchPermissionModel{scopeFields: s, RestrictionID: types.Int64Value(id)}
	f := fields{"restriction_id": &m.RestrictionID}
	m.add(f, r.repository)
	resp.Diagnostics.Append(f.save(ctx, resp.State.SetAttribute)...)
}
