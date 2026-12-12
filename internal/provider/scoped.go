// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/shenxianpeng/terraform-provider-bitbucketdc/internal/client"
)

// Resources that exist at project and repository scope share one
// implementation. The project variant has no repository_slug attribute, so
// their models are read and written attribute by attribute through a
// fields map (attribute name to pointer to model field) rather than struct tags.
type fields map[string]any

type getter func(context.Context, path.Path, any) diag.Diagnostics
type setter func(context.Context, path.Path, any) diag.Diagnostics

func (f fields) load(ctx context.Context, get getter) diag.Diagnostics {
	var diags diag.Diagnostics
	for name, ptr := range f {
		diags.Append(get(ctx, path.Root(name), ptr)...)
	}
	return diags
}

func (f fields) save(ctx context.Context, set setter) diag.Diagnostics {
	var diags diag.Diagnostics
	for name, ptr := range f {
		v, ok := reflect.ValueOf(ptr).Elem().Interface().(attr.Value)
		if !ok {
			diags.AddError("Internal error", fmt.Sprintf("field %s is not an attr.Value", name))
			continue
		}
		diags.Append(set(ctx, path.Root(name), v)...)
	}
	return diags
}

// scopeFields are the attributes every scoped resource has.
type scopeFields struct {
	ProjectKey     types.String
	RepositorySlug types.String
}

func (s *scopeFields) add(f fields, repository bool) {
	f["project_key"] = &s.ProjectKey
	if repository {
		f["repository_slug"] = &s.RepositorySlug
	}
}

func (s scopeFields) scope() client.Scope {
	return client.Scope{ProjectKey: s.ProjectKey.ValueString(), RepositorySlug: s.RepositorySlug.ValueString()}
}

// id joins the scope and the resource's own key into the Terraform ID.
func (s scopeFields) id(repository bool, key string) string {
	parts := []string{s.ProjectKey.ValueString()}
	if repository {
		parts = append(parts, s.RepositorySlug.ValueString())
	}
	return strings.Join(append(parts, key), "/")
}

func scopeWord(repository bool) string {
	if repository {
		return "repository"
	}
	return "project"
}

// scopeAttributes returns project_key and, for repositories, repository_slug.
func scopeAttributes(repository bool) map[string]schema.Attribute {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	attrs := map[string]schema.Attribute{
		"project_key": schema.StringAttribute{
			MarkdownDescription: "Project key, for example `PLAT`.",
			Required:            true,
			PlanModifiers:       replace,
		},
	}
	if repository {
		attrs["repository_slug"] = schema.StringAttribute{
			MarkdownDescription: "Repository slug, as it appears in the clone URL.",
			Required:            true,
			PlanModifiers:       replace,
		}
	}
	return attrs
}

// parseScopedID splits `<project_key>/[<repository_slug>/]<key>`.
func parseScopedID(id string, repository bool, keyName string) (scopeFields, string, error) {
	n := 2
	format := "<project_key>/<" + keyName + ">"
	if repository {
		n = 3
		format = "<project_key>/<repository_slug>/<" + keyName + ">"
	}
	parts := strings.SplitN(id, "/", n)
	if len(parts) != n {
		return scopeFields{}, "", fmt.Errorf("expected %s, got %q", format, id)
	}
	for _, p := range parts {
		if p == "" {
			return scopeFields{}, "", fmt.Errorf("expected %s, got %q", format, id)
		}
	}
	s := scopeFields{ProjectKey: types.StringValue(parts[0])}
	if repository {
		s.RepositorySlug = types.StringValue(parts[1])
	}
	return s, parts[n-1], nil
}

// parseNumericScopedID is parseScopedID for resources keyed by a Bitbucket ID.
func parseNumericScopedID(id string, repository bool, keyName string) (scopeFields, int64, error) {
	s, key, err := parseScopedID(id, repository, keyName)
	if err != nil {
		return s, 0, err
	}
	n, err := strconv.ParseInt(key, 10, 64)
	if err != nil || n <= 0 {
		return s, 0, fmt.Errorf("%s must be a positive number, got %q", keyName, key)
	}
	return s, n, nil
}

func configureClient(req resource.ConfigureRequest, resp *resource.ConfigureResponse) *client.Client {
	if req.ProviderData == nil {
		return nil
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("expected *client.Client, got %T", req.ProviderData))
		return nil
	}
	return c
}
