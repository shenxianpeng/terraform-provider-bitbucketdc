// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

// Package provider implements the bitbucketdc Terraform / OpenTofu provider.
package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/shenxianpeng/terraform-provider-bitbucketdc/internal/client"
)

// Environment variables read when the provider block leaves a value out.
const (
	envServerURL = "BITBUCKET_DC_URL"
	envToken     = "BITBUCKET_DC_TOKEN"
)

var _ provider.Provider = &bitbucketDCProvider{}

type bitbucketDCProvider struct {
	version string
}

type providerModel struct {
	ServerURL types.String `tfsdk:"server_url"`
	Token     types.String `tfsdk:"token"`
}

// New returns a provider factory for the given version.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &bitbucketDCProvider{version: version}
	}
}

func (p *bitbucketDCProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "bitbucketdc"
	resp.Version = p.version
}

func (p *bitbucketDCProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage Bitbucket Data Center permissions and branch rules as code.",
		Attributes: map[string]schema.Attribute{
			"server_url": schema.StringAttribute{
				MarkdownDescription: "Base URL of the Bitbucket Data Center instance, for example `https://bitbucket.example.com`. Falls back to `" + envServerURL + "`.",
				Optional:            true,
			},
			"token": schema.StringAttribute{
				MarkdownDescription: "HTTP access token with admin rights on the projects you manage. Falls back to `" + envToken + "`.",
				Optional:            true,
				Sensitive:           true,
			},
		},
	}
}

func (p *bitbucketDCProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if cfg.ServerURL.IsUnknown() || cfg.Token.IsUnknown() {
		// Values come from resources not created yet; configure on a later call.
		return
	}

	serverURL := os.Getenv(envServerURL)
	if !cfg.ServerURL.IsNull() {
		serverURL = cfg.ServerURL.ValueString()
	}
	token := os.Getenv(envToken)
	if !cfg.Token.IsNull() {
		token = cfg.Token.ValueString()
	}

	if serverURL == "" {
		resp.Diagnostics.AddAttributeError(path.Root("server_url"), "Missing Bitbucket server URL",
			"Set server_url in the provider block or the "+envServerURL+" environment variable.")
	}
	if token == "" {
		resp.Diagnostics.AddAttributeError(path.Root("token"), "Missing Bitbucket token",
			"Set token in the provider block or the "+envToken+" environment variable.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	c, err := client.New(serverURL, token, "terraform-provider-bitbucketdc/"+p.version)
	if err != nil {
		resp.Diagnostics.AddError("Invalid provider configuration", err.Error())
		return
	}
	resp.ResourceData = c
	resp.DataSourceData = c
}

func (p *bitbucketDCProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewProjectPermissionGroupResource,
		NewProjectPermissionUserResource,
		NewRepositoryPermissionGroupResource,
		NewRepositoryPermissionUserResource,
		NewProjectBranchPermissionResource,
		NewRepositoryBranchPermissionResource,
		NewProjectDefaultReviewersResource,
		NewRepositoryDefaultReviewersResource,
		NewProjectHookResource,
		NewRepositoryHookResource,
	}
}

func (p *bitbucketDCProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}
