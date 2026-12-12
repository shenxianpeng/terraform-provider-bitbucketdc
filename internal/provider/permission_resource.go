// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/shenxianpeng/terraform-provider-bitbucketdc/internal/client"
)

// permissionKind describes one of the four permission resources:
// project or repository scope, granted to a group or a user.
type permissionKind struct {
	typeSuffix  string // e.g. "_project_permission_group"
	repository  bool   // repository scope when true, project scope otherwise
	principal   client.Principal
	permissions []string
}

func (k permissionKind) principalAttr() string {
	if k.principal == client.User {
		return "user"
	}
	return "group"
}

func (k permissionKind) scopeWord() string {
	if k.repository {
		return "repository"
	}
	return "project"
}

// NewProjectPermissionGroupResource returns bitbucketdc_project_permission_group.
func NewProjectPermissionGroupResource() resource.Resource {
	return &permissionResource{kind: permissionKind{"_project_permission_group", false, client.Group, client.ProjectPermissions}}
}

// NewProjectPermissionUserResource returns bitbucketdc_project_permission_user.
func NewProjectPermissionUserResource() resource.Resource {
	return &permissionResource{kind: permissionKind{"_project_permission_user", false, client.User, client.ProjectPermissions}}
}

// NewRepositoryPermissionGroupResource returns bitbucketdc_repository_permission_group.
func NewRepositoryPermissionGroupResource() resource.Resource {
	return &permissionResource{kind: permissionKind{"_repository_permission_group", true, client.Group, client.RepoPermissions}}
}

// NewRepositoryPermissionUserResource returns bitbucketdc_repository_permission_user.
func NewRepositoryPermissionUserResource() resource.Resource {
	return &permissionResource{kind: permissionKind{"_repository_permission_user", true, client.User, client.RepoPermissions}}
}

var (
	_ resource.Resource                = &permissionResource{}
	_ resource.ResourceWithConfigure   = &permissionResource{}
	_ resource.ResourceWithImportState = &permissionResource{}
)

type permissionResource struct {
	kind   permissionKind
	client *client.Client
}

// permissionModel holds every attribute any of the four resources can have.
// Attributes a resource does not declare stay null.
type permissionModel struct {
	ID             types.String
	ProjectKey     types.String
	RepositorySlug types.String
	Name           types.String // group or user
	Permission     types.String
}

func (r *permissionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + r.kind.typeSuffix
}

func (r *permissionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	k := r.kind
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	quoted := make([]string, len(k.permissions))
	for i, p := range k.permissions {
		quoted[i] = "`" + p + "`"
	}

	idFormat := "`<project_key>/<" + k.principalAttr() + ">`"
	if k.repository {
		idFormat = "`<project_key>/<repository_slug>/<" + k.principalAttr() + ">`"
	}

	attrs := map[string]schema.Attribute{
		"id": schema.StringAttribute{
			MarkdownDescription: idFormat + ".",
			Computed:            true,
			PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"project_key": schema.StringAttribute{
			MarkdownDescription: "Project key, for example `PLAT`.",
			Required:            true,
			PlanModifiers:       replace,
		},
		"permission": schema.StringAttribute{
			MarkdownDescription: "One of " + strings.Join(quoted, ", ") + ".",
			Required:            true,
			Validators:          []validator.String{stringvalidator.OneOf(k.permissions...)},
		},
	}
	if k.repository {
		attrs["repository_slug"] = schema.StringAttribute{
			MarkdownDescription: "Repository slug, as it appears in the clone URL.",
			Required:            true,
			PlanModifiers:       replace,
		}
	}
	if k.principal == client.User {
		attrs["user"] = schema.StringAttribute{
			MarkdownDescription: "Username (not display name).",
			Required:            true,
			PlanModifiers:       replace,
		}
	} else {
		attrs["group"] = schema.StringAttribute{
			MarkdownDescription: "Group name as Bitbucket shows it.",
			Required:            true,
			PlanModifiers:       replace,
		}
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: fmt.Sprintf("Grants a %s an explicit permission on a %s. One resource per %s and %s.",
			k.principalAttr(), k.scopeWord(), k.scopeWord(), k.principalAttr()),
		Attributes: attrs,
	}
}

func (r *permissionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// The four resources have different attribute sets, so the model is read and
// written attribute by attribute rather than through struct tags.

func (r *permissionResource) load(ctx context.Context, get func(context.Context, path.Path, any) diag.Diagnostics) (permissionModel, diag.Diagnostics) {
	var m permissionModel
	var diags diag.Diagnostics
	diags.Append(get(ctx, path.Root("project_key"), &m.ProjectKey)...)
	diags.Append(get(ctx, path.Root("permission"), &m.Permission)...)
	diags.Append(get(ctx, path.Root(r.kind.principalAttr()), &m.Name)...)
	if r.kind.repository {
		diags.Append(get(ctx, path.Root("repository_slug"), &m.RepositorySlug)...)
	}
	return m, diags
}

func (r *permissionResource) save(ctx context.Context, set func(context.Context, path.Path, any) diag.Diagnostics, m permissionModel) diag.Diagnostics {
	var diags diag.Diagnostics
	values := map[string]attr.Value{
		"id":                   types.StringValue(r.id(m)),
		"project_key":          m.ProjectKey,
		"permission":           m.Permission,
		r.kind.principalAttr(): m.Name,
	}
	if r.kind.repository {
		values["repository_slug"] = m.RepositorySlug
	}
	for name, v := range values {
		diags.Append(set(ctx, path.Root(name), v)...)
	}
	return diags
}

func (r *permissionResource) scope(m permissionModel) client.PermissionScope {
	return client.PermissionScope{ProjectKey: m.ProjectKey.ValueString(), RepositorySlug: m.RepositorySlug.ValueString()}
}

func (r *permissionResource) id(m permissionModel) string {
	parts := []string{m.ProjectKey.ValueString()}
	if r.kind.repository {
		parts = append(parts, m.RepositorySlug.ValueString())
	}
	return strings.Join(append(parts, m.Name.ValueString()), "/")
}

func (r *permissionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	m, diags := r.load(ctx, req.Plan.GetAttribute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.SetPermission(ctx, r.scope(m), r.kind.principal, m.Name.ValueString(), m.Permission.ValueString()); err != nil {
		resp.Diagnostics.AddError("Could not grant permission", err.Error())
		return
	}
	resp.Diagnostics.Append(r.save(ctx, resp.State.SetAttribute, m)...)
}

func (r *permissionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	m, diags := r.load(ctx, req.State.GetAttribute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	perm, found, err := r.client.GetPermission(ctx, r.scope(m), r.kind.principal, m.Name.ValueString())
	if client.IsNotFound(err) || (err == nil && !found) {
		// Gone or changed outside OpenTofu/Terraform: the next plan recreates it.
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not read permission", err.Error())
		return
	}
	m.Permission = types.StringValue(perm)
	resp.Diagnostics.Append(r.save(ctx, resp.State.SetAttribute, m)...)
}

func (r *permissionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	m, diags := r.load(ctx, req.Plan.GetAttribute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.SetPermission(ctx, r.scope(m), r.kind.principal, m.Name.ValueString(), m.Permission.ValueString()); err != nil {
		resp.Diagnostics.AddError("Could not change permission", err.Error())
		return
	}
	resp.Diagnostics.Append(r.save(ctx, resp.State.SetAttribute, m)...)
}

func (r *permissionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	m, diags := r.load(ctx, req.State.GetAttribute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.RevokePermission(ctx, r.scope(m), r.kind.principal, m.Name.ValueString())
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Could not revoke permission", err.Error())
	}
}

func (r *permissionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	m, err := r.parseID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project_key"), m.ProjectKey)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(r.kind.principalAttr()), m.Name)...)
	if r.kind.repository {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repository_slug"), m.RepositorySlug)...)
	}
}

// parseID splits an import ID. The last part (group or user name) may contain "/".
func (r *permissionResource) parseID(id string) (permissionModel, error) {
	n := 2
	format := "<project_key>/<" + r.kind.principalAttr() + ">"
	if r.kind.repository {
		n = 3
		format = "<project_key>/<repository_slug>/<" + r.kind.principalAttr() + ">"
	}
	parts := strings.SplitN(id, "/", n)
	if len(parts) != n {
		return permissionModel{}, fmt.Errorf("expected %s, got %q", format, id)
	}
	for _, p := range parts {
		if p == "" {
			return permissionModel{}, fmt.Errorf("expected %s, got %q", format, id)
		}
	}
	m := permissionModel{ProjectKey: types.StringValue(parts[0]), Name: types.StringValue(parts[n-1])}
	if r.kind.repository {
		m.RepositorySlug = types.StringValue(parts[1])
	}
	return m, nil
}
