// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/shenxianpeng/terraform-provider-bitbucketdc/internal/client"
)

var (
	_ resource.Resource                = &projectPermissionGroupResource{}
	_ resource.ResourceWithConfigure   = &projectPermissionGroupResource{}
	_ resource.ResourceWithImportState = &projectPermissionGroupResource{}
)

// NewProjectPermissionGroupResource returns the bitbucketdc_project_permission_group resource.
func NewProjectPermissionGroupResource() resource.Resource {
	return &projectPermissionGroupResource{}
}

type projectPermissionGroupResource struct {
	client *client.Client
}

type projectPermissionGroupModel struct {
	ID         types.String `tfsdk:"id"`
	ProjectKey types.String `tfsdk:"project_key"`
	Group      types.String `tfsdk:"group"`
	Permission types.String `tfsdk:"permission"`
}

func (r *projectPermissionGroupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project_permission_group"
}

func (r *projectPermissionGroupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		MarkdownDescription: "Grants a group an explicit permission on a project. One resource per project and group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "`<project_key>/<group>`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"project_key": schema.StringAttribute{
				MarkdownDescription: "Project key, for example `PLAT`.",
				Required:            true,
				PlanModifiers:       replace,
			},
			"group": schema.StringAttribute{
				MarkdownDescription: "Group name as Bitbucket shows it.",
				Required:            true,
				PlanModifiers:       replace,
			},
			"permission": schema.StringAttribute{
				MarkdownDescription: "One of `PROJECT_READ`, `PROJECT_WRITE`, `PROJECT_ADMIN`.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.OneOf(client.ProjectPermissions...)},
			},
		},
	}
}

func (r *projectPermissionGroupResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("expected *client.Client, got %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *projectPermissionGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan projectPermissionGroupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	key, group := plan.ProjectKey.ValueString(), plan.Group.ValueString()
	if err := r.client.SetProjectGroupPermission(ctx, key, group, plan.Permission.ValueString()); err != nil {
		resp.Diagnostics.AddError("Could not grant project permission", err.Error())
		return
	}
	plan.ID = types.StringValue(projectGroupID(key, group))
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *projectPermissionGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state projectPermissionGroupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	perm, found, err := r.client.GetProjectGroupPermission(ctx, state.ProjectKey.ValueString(), state.Group.ValueString())
	if client.IsNotFound(err) || (err == nil && !found) {
		// Project gone or permission removed outside Terraform: plan will recreate it.
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not read project permission", err.Error())
		return
	}
	state.Permission = types.StringValue(perm)
	state.ID = types.StringValue(projectGroupID(state.ProjectKey.ValueString(), state.Group.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *projectPermissionGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan projectPermissionGroupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.SetProjectGroupPermission(ctx, plan.ProjectKey.ValueString(), plan.Group.ValueString(), plan.Permission.ValueString()); err != nil {
		resp.Diagnostics.AddError("Could not change project permission", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *projectPermissionGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state projectPermissionGroupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.RevokeProjectGroupPermission(ctx, state.ProjectKey.ValueString(), state.Group.ValueString())
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Could not revoke project permission", err.Error())
	}
}

func (r *projectPermissionGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	key, group, err := parseProjectGroupID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project_key"), key)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("group"), group)...)
}

func projectGroupID(projectKey, group string) string {
	return projectKey + "/" + group
}

// parseProjectGroupID splits "<project_key>/<group>". Group names may contain "/".
func parseProjectGroupID(id string) (projectKey, group string, err error) {
	key, group, ok := strings.Cut(id, "/")
	if !ok || key == "" || group == "" {
		return "", "", fmt.Errorf("expected <project_key>/<group>, got %q", id)
	}
	return key, group, nil
}
