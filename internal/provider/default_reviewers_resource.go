// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/shenxianpeng/terraform-provider-bitbucketdc/internal/client"
)

// NewProjectDefaultReviewersResource returns bitbucketdc_project_default_reviewers.
func NewProjectDefaultReviewersResource() resource.Resource {
	return &defaultReviewersResource{repository: false}
}

// NewRepositoryDefaultReviewersResource returns bitbucketdc_repository_default_reviewers.
func NewRepositoryDefaultReviewersResource() resource.Resource {
	return &defaultReviewersResource{repository: true}
}

var (
	_ resource.Resource                   = &defaultReviewersResource{}
	_ resource.ResourceWithConfigure      = &defaultReviewersResource{}
	_ resource.ResourceWithImportState    = &defaultReviewersResource{}
	_ resource.ResourceWithValidateConfig = &defaultReviewersResource{}
)

type defaultReviewersResource struct {
	repository bool
	client     *client.Client
}

type defaultReviewersModel struct {
	scopeFields
	ID                types.String
	ConditionID       types.Int64
	SourceMatcherType types.String
	SourceMatcherID   types.String
	TargetMatcherType types.String
	TargetMatcherID   types.String
	Reviewers         types.Set
	RequiredApprovals types.Int64
}

func (m *defaultReviewersModel) fields(repository bool) fields {
	f := fields{
		"id":                  &m.ID,
		"condition_id":        &m.ConditionID,
		"source_matcher_type": &m.SourceMatcherType,
		"source_matcher_id":   &m.SourceMatcherID,
		"target_matcher_type": &m.TargetMatcherType,
		"target_matcher_id":   &m.TargetMatcherID,
		"reviewers":           &m.Reviewers,
		"required_approvals":  &m.RequiredApprovals,
	}
	m.add(f, repository)
	return f
}

func (r *defaultReviewersResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + scopeWord(r.repository) + "_default_reviewers"
}

func (r *defaultReviewersResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	idFormat := "`<project_key>/<condition_id>`"
	if r.repository {
		idFormat = "`<project_key>/<repository_slug>/<condition_id>`"
	}
	attrs := scopeAttributes(r.repository)
	attrs["id"] = schema.StringAttribute{
		MarkdownDescription: idFormat + ".",
		Computed:            true,
		PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
	attrs["condition_id"] = schema.Int64Attribute{
		MarkdownDescription: "Bitbucket's ID for the condition.",
		Computed:            true,
		PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
	}
	for k, v := range matcherAttributes("source_", "the pull request's source branch") {
		attrs[k] = v
	}
	for k, v := range matcherAttributes("target_", "the pull request's target branch") {
		attrs[k] = v
	}
	attrs["reviewers"] = schema.SetAttribute{
		MarkdownDescription: "Usernames added as reviewers. Each needs at least read access to the repository.",
		ElementType:         types.StringType,
		Required:            true,
		Validators:          []validator.Set{setvalidator.SizeAtLeast(1)},
	}
	attrs["required_approvals"] = schema.Int64Attribute{
		MarkdownDescription: "How many of these reviewers must approve before the pull request can be merged. Defaults to `0`.",
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(0),
		Validators:          []validator.Int64{int64validator.AtLeast(0)},
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: fmt.Sprintf("Adds default reviewers to pull requests in a %s whose source and target branches match.",
			scopeWord(r.repository)),
		Attributes: attrs,
	}
}

func (r *defaultReviewersResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if c := configureClient(req, resp); c != nil {
		r.client = c
	}
}

func (r *defaultReviewersResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	for _, prefix := range []string{"source_", "target_"} {
		var t, id types.String
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(prefix+"matcher_type"), &t)...)
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(prefix+"matcher_id"), &id)...)
		resp.Diagnostics.Append(validateMatcher(t, id, path.Root(prefix+"matcher_id"))...)
	}
	var reviewers types.Set
	var approvals types.Int64
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("reviewers"), &reviewers)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("required_approvals"), &approvals)...)
	if !reviewers.IsUnknown() && !reviewers.IsNull() && !approvals.IsUnknown() && !approvals.IsNull() &&
		approvals.ValueInt64() > int64(len(reviewers.Elements())) {
		resp.Diagnostics.AddAttributeError(path.Root("required_approvals"), "Too many required approvals",
			fmt.Sprintf("required_approvals is %d but only %d reviewers are listed.", approvals.ValueInt64(), len(reviewers.Elements())))
	}
}

func (r *defaultReviewersResource) toAPI(ctx context.Context, m defaultReviewersModel) (client.DefaultReviewers, diag.Diagnostics) {
	d := client.DefaultReviewers{
		ID:                m.ConditionID.ValueInt64(),
		Source:            client.NewRefMatcher(m.SourceMatcherType.ValueString(), m.SourceMatcherID.ValueString()),
		Target:            client.NewRefMatcher(m.TargetMatcherType.ValueString(), m.TargetMatcherID.ValueString()),
		RequiredApprovals: m.RequiredApprovals.ValueInt64(),
	}
	diags := m.Reviewers.ElementsAs(ctx, &d.Reviewers, false)
	return d, diags
}

func (r *defaultReviewersResource) fromAPI(ctx context.Context, m *defaultReviewersModel, d *client.DefaultReviewers) diag.Diagnostics {
	m.ConditionID = types.Int64Value(d.ID)
	m.ID = types.StringValue(m.id(r.repository, strconv.FormatInt(d.ID, 10)))
	m.SourceMatcherType = types.StringValue(d.Source.Type.ID)
	m.SourceMatcherID = types.StringValue(d.Source.ID)
	m.TargetMatcherType = types.StringValue(d.Target.Type.ID)
	m.TargetMatcherID = types.StringValue(d.Target.ID)
	m.RequiredApprovals = types.Int64Value(d.RequiredApprovals)
	var diags diag.Diagnostics
	m.Reviewers, diags = types.SetValueFrom(ctx, types.StringType, nonNilStrings(d.Reviewers))
	return diags
}

func (r *defaultReviewersResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m defaultReviewersModel
	resp.Diagnostics.Append(m.fields(r.repository).load(ctx, req.Plan.GetAttribute)...)
	if resp.Diagnostics.HasError() {
		return
	}
	d, diags := r.toAPI(ctx, m)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	got, err := r.client.CreateDefaultReviewers(ctx, m.scope(), d)
	if err != nil {
		resp.Diagnostics.AddError("Could not create default reviewers", err.Error())
		return
	}
	resp.Diagnostics.Append(r.fromAPI(ctx, &m, got)...)
	resp.Diagnostics.Append(m.fields(r.repository).save(ctx, resp.State.SetAttribute)...)
}

func (r *defaultReviewersResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m defaultReviewersModel
	// condition_id comes through the plan from state (UseStateForUnknown).
	resp.Diagnostics.Append(m.fields(r.repository).load(ctx, req.Plan.GetAttribute)...)
	if resp.Diagnostics.HasError() {
		return
	}
	d, diags := r.toAPI(ctx, m)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	got, err := r.client.UpdateDefaultReviewers(ctx, m.scope(), d)
	if err != nil {
		resp.Diagnostics.AddError("Could not update default reviewers", err.Error())
		return
	}
	resp.Diagnostics.Append(r.fromAPI(ctx, &m, got)...)
	resp.Diagnostics.Append(m.fields(r.repository).save(ctx, resp.State.SetAttribute)...)
}

func (r *defaultReviewersResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m defaultReviewersModel
	f := fields{"condition_id": &m.ConditionID}
	m.add(f, r.repository)
	resp.Diagnostics.Append(f.load(ctx, req.State.GetAttribute)...)
	if resp.Diagnostics.HasError() {
		return
	}
	got, found, err := r.client.GetDefaultReviewers(ctx, m.scope(), m.ConditionID.ValueInt64())
	if client.IsNotFound(err) || (err == nil && !found) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not read default reviewers", err.Error())
		return
	}
	resp.Diagnostics.Append(r.fromAPI(ctx, &m, got)...)
	resp.Diagnostics.Append(m.fields(r.repository).save(ctx, resp.State.SetAttribute)...)
}

func (r *defaultReviewersResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m defaultReviewersModel
	f := fields{"condition_id": &m.ConditionID}
	m.add(f, r.repository)
	resp.Diagnostics.Append(f.load(ctx, req.State.GetAttribute)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteDefaultReviewers(ctx, m.scope(), m.ConditionID.ValueInt64())
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Could not delete default reviewers", err.Error())
	}
}

func (r *defaultReviewersResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	s, id, err := parseNumericScopedID(req.ID, r.repository, "condition_id")
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", err.Error())
		return
	}
	m := defaultReviewersModel{scopeFields: s, ConditionID: types.Int64Value(id)}
	f := fields{"condition_id": &m.ConditionID}
	m.add(f, r.repository)
	resp.Diagnostics.Append(f.save(ctx, resp.State.SetAttribute)...)
}
