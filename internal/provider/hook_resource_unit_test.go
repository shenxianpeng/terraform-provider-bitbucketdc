// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
)

func TestCanonicalJSON(t *testing.T) {
	// want is what OpenTofu 1.13.10 returns for jsonencode(jsondecode(in)).
	in := `{"zeta":"x<y>&z","alpha":[1,2.5,true,null],"mid":{"b":"\u2028","a":"plain"}}`
	want := `{"alpha":[1,2.5,true,null],"mid":{"a":"plain","b":"\u2028"},"zeta":"x\u003cy\u003e\u0026z"}`
	m := hookModel{Settings: jsontypes.NewNormalizedNull(), SensitiveSettings: jsontypes.NewNormalizedNull()}
	got, err := (&hookResource{}).readSettings([]byte(in), m)
	if err != nil {
		t.Fatal(err)
	}
	if got.ValueString() != want {
		t.Errorf("readSettings = %s\nwant           %s", got.ValueString(), want)
	}
	if _, err := (&hookResource{}).readSettings([]byte(`{"a":`), m); err == nil {
		t.Error("readSettings accepted invalid JSON")
	}
}
