// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/shenxianpeng/terraform-provider-bitbucketdc/internal/client"
)

// NewProjectHookResource returns bitbucketdc_project_hook.
func NewProjectHookResource() resource.Resource {
	return &hookResource{repository: false}
}

// NewRepositoryHookResource returns bitbucketdc_repository_hook.
func NewRepositoryHookResource() resource.Resource {
	return &hookResource{repository: true}
}

var (
	_ resource.Resource                = &hookResource{}
	_ resource.ResourceWithConfigure   = &hookResource{}
	_ resource.ResourceWithImportState = &hookResource{}
)

// importedKey marks state that came from an import, so the first read also
// fills in settings.
const importedKey = "imported"

type hookResource struct {
	repository bool
	client     *client.Client
}

type hookModel struct {
	scopeFields
	ID       types.String
	HookKey  types.String
	Enabled  types.Bool
	Settings jsontypes.Normalized
}

func (m *hookModel) fields(repository bool) fields {
	f := fields{
		"id":       &m.ID,
		"hook_key": &m.HookKey,
		"enabled":  &m.Enabled,
		"settings": &m.Settings,
	}
	m.add(f, repository)
	return f
}

func (r *hookResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + scopeWord(r.repository) + "_hook"
}

func (r *hookResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	idFormat := "`<project_key>/<hook_key>`"
	removal := "Removing the resource turns the hook off for the project."
	if r.repository {
		idFormat = "`<project_key>/<repository_slug>/<hook_key>`"
		removal = "Removing the resource makes the repository inherit the project's setting again."
	}
	attrs := scopeAttributes(r.repository)
	attrs["id"] = schema.StringAttribute{
		MarkdownDescription: idFormat + ".",
		Computed:            true,
		PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
	attrs["hook_key"] = schema.StringAttribute{
		MarkdownDescription: "The hook's full key, for example " +
			"`com.atlassian.bitbucket.server.bitbucket-bundled-hooks:requiredApproversMergeHook`.",
		Required:      true,
		PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
	}
	attrs["enabled"] = schema.BoolAttribute{
		MarkdownDescription: "Whether the hook is on.",
		Required:            true,
	}
	attrs["settings"] = schema.StringAttribute{
		MarkdownDescription: "The hook's configuration as JSON, usually written with `jsonencode()`. " +
			"Leave it out for hooks without settings, or to leave stored settings alone. " +
			"Settings read from Bitbucket are normalized to `jsonencode()` form (sorted keys, `<`, `>` and `&` escaped), " +
			"so an imported hook matches a `jsonencode()` configuration. " +
			"Values are compared as Bitbucket stores them, so `\"2\"` and `2` differ.",
		CustomType: jsontypes.NormalizedType{},
		Optional:   true,
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: fmt.Sprintf("Turns a hook on or off for a %s and sets its configuration. "+
			"Bitbucket Data Center's merge checks (minimum approvals, no incomplete tasks and so on) and "+
			"pre-receive hooks (reject force push and so on) are all hooks. %s", scopeWord(r.repository), removal),
		Attributes: attrs,
	}
}

func (r *hookResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if c := configureClient(req, resp); c != nil {
		r.client = c
	}
}

func (r *hookResource) apply(ctx context.Context, m hookModel) error {
	scope, key := m.scope(), m.HookKey.ValueString()
	var settings json.RawMessage
	if !m.Settings.IsNull() {
		settings = json.RawMessage(m.Settings.ValueString())
	}
	if m.Enabled.ValueBool() {
		return r.client.EnableHook(ctx, scope, key, settings)
	}
	if settings != nil {
		if err := r.client.SetHookSettings(ctx, scope, key, settings); err != nil {
			return err
		}
	}
	return r.client.DisableHook(ctx, scope, key)
}

func (r *hookResource) write(ctx context.Context, plan getter, state setter, diags *diag.Diagnostics, verb string) {
	var m hookModel
	diags.Append(m.fields(r.repository).load(ctx, plan)...)
	if diags.HasError() {
		return
	}
	if err := r.apply(ctx, m); err != nil {
		diags.AddError("Could not "+verb+" hook", err.Error())
		return
	}
	m.ID = types.StringValue(m.id(r.repository, m.HookKey.ValueString()))
	diags.Append(m.fields(r.repository).save(ctx, state)...)
}

func (r *hookResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.write(ctx, req.Plan.GetAttribute, resp.State.SetAttribute, &resp.Diagnostics, "configure")
}

func (r *hookResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.write(ctx, req.Plan.GetAttribute, resp.State.SetAttribute, &resp.Diagnostics, "update")
}

func (r *hookResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m hookModel
	resp.Diagnostics.Append(m.fields(r.repository).load(ctx, req.State.GetAttribute)...)
	if resp.Diagnostics.HasError() {
		return
	}
	scope, key := m.scope(), m.HookKey.ValueString()
	h, err := r.client.GetHook(ctx, scope, key)
	// A repository that follows the project has no state of its own.
	if client.IsNotFound(err) || (err == nil && h.Scope != scope.ScopeType()) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not read hook", err.Error())
		return
	}
	m.Enabled = types.BoolValue(h.Enabled)

	imported, d := req.Private.GetKey(ctx, importedKey)
	resp.Diagnostics.Append(d...)
	if !m.Settings.IsNull() || imported != nil {
		raw, err := r.client.GetHookSettings(ctx, scope, key)
		if err != nil {
			resp.Diagnostics.AddError("Could not read hook settings", err.Error())
			return
		}
		if len(raw) == 0 {
			m.Settings = jsontypes.NewNormalizedNull()
		} else {
			canonical, err := canonicalJSON(raw)
			if err != nil {
				resp.Diagnostics.AddError("Could not read hook settings", err.Error())
				return
			}
			m.Settings = jsontypes.NewNormalizedValue(canonical)
		}
	}
	if imported != nil {
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, importedKey, nil)...)
	}
	m.ID = types.StringValue(m.id(r.repository, key))
	resp.Diagnostics.Append(m.fields(r.repository).save(ctx, resp.State.SetAttribute)...)
}

// canonicalJSON re-encodes JSON the way jsonencode() does: sorted object keys
// and <, >, & escaped. settings is not Computed, so a plan compares it with the
// configuration byte for byte; state read from Bitbucket has to match.
// UseNumber keeps numbers as written.
func canonicalJSON(raw []byte) (string, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return "", err
	}
	out, err := json.Marshal(v)
	return string(out), err
}

func (r *hookResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m hookModel
	resp.Diagnostics.Append(m.fields(r.repository).load(ctx, req.State.GetAttribute)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var err error
	if r.repository {
		err = r.client.InheritHook(ctx, m.scope(), m.HookKey.ValueString())
	} else {
		err = r.client.DisableHook(ctx, m.scope(), m.HookKey.ValueString())
	}
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Could not remove hook setting", err.Error())
	}
}

func (r *hookResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	s, key, err := parseScopedID(req.ID, r.repository, "hook_key")
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", err.Error())
		return
	}
	m := hookModel{scopeFields: s, HookKey: types.StringValue(key)}
	f := fields{"hook_key": &m.HookKey}
	m.add(f, r.repository)
	resp.Diagnostics.Append(f.save(ctx, resp.State.SetAttribute)...)
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, importedKey, []byte(`true`))...)
}
