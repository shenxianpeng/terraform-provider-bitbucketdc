// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"os"
	"testing"

	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// testAccProtoV6ProviderFactories starts the provider in-process for acceptance tests.
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"bitbucketdc": providerserver.NewProtocol6WithError(New("test")()),
}

// testAccPreCheck skips acceptance tests unless a Bitbucket DC test instance is configured.
func testAccPreCheck(t *testing.T) {
	t.Helper()
	for _, v := range []string{envServerURL, envToken, "BITBUCKET_DC_TEST_PROJECT", "BITBUCKET_DC_TEST_REPO", "BITBUCKET_DC_TEST_GROUP", "BITBUCKET_DC_TEST_USER"} {
		if os.Getenv(v) == "" {
			t.Skipf("%s is not set; acceptance tests need a Bitbucket Data Center test instance", v)
		}
	}
}

func TestProviderSchemaIsValid(t *testing.T) {
	ctx := context.Background()
	p := New("test")()

	var sresp fwprovider.SchemaResponse
	p.Schema(ctx, fwprovider.SchemaRequest{}, &sresp)
	if sresp.Diagnostics.HasError() {
		t.Fatalf("provider schema: %v", sresp.Diagnostics)
	}
	if diags := sresp.Schema.ValidateImplementation(ctx); diags.HasError() {
		t.Fatalf("provider schema implementation: %v", diags)
	}

	for _, f := range p.Resources(ctx) {
		r := f()
		var rresp resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &rresp)
		if rresp.Diagnostics.HasError() {
			t.Fatalf("resource schema: %v", rresp.Diagnostics)
		}
		if diags := rresp.Schema.ValidateImplementation(ctx); diags.HasError() {
			t.Fatalf("resource schema implementation: %v", diags)
		}
	}
}
