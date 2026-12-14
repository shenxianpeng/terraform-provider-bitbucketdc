// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import "testing"

func TestCanonicalJSON(t *testing.T) {
	// want is what OpenTofu 1.13.10 returns for jsonencode(jsondecode(in)).
	in := `{"zeta":"x<y>&z","alpha":[1,2.5,true,null],"mid":{"b":"\u2028","a":"plain"}}`
	want := `{"alpha":[1,2.5,true,null],"mid":{"a":"plain","b":"\u2028"},"zeta":"x\u003cy\u003e\u0026z"}`
	got, err := canonicalJSON([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("canonicalJSON = %s\nwant           %s", got, want)
	}
	if _, err := canonicalJSON([]byte(`{"a":`)); err == nil {
		t.Error("canonicalJSON accepted invalid JSON")
	}
}
