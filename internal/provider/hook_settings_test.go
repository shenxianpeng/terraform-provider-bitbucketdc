// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/shenxianpeng/terraform-provider-bitbucketdc/internal/client"
)

func obj(t *testing.T, s string) map[string]any {
	t.Helper()
	o, err := decodeObject([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestSecretKeyPattern(t *testing.T) {
	for _, k := range []string{"password0", "Passwd", "clientSecret", "apiToken", "credentials", "privateKey", "private_key", "API-Key", "apikey"} {
		if !secretKey.MatchString(k) {
			t.Errorf("%q should look secret", k)
		}
	}
	for _, k := range []string{"requiredCount", "username0", "mirrorRepoUrl0", "refspec0", "branches", "keyId"} {
		if secretKey.MatchString(k) {
			t.Errorf("%q should not look secret", k)
		}
	}
}

func TestPublicSettings(t *testing.T) {
	stored := obj(t, `{"mirrorRepoUrl0":"u","username0":"bot","password0":"p","apiToken":"t","refspec0":"r"}`)
	cases := []struct {
		name                  string
		inSettings, sensitive string
		want                  string
	}{
		{"import: secret-looking keys dropped", `{}`, `{}`, `{"mirrorRepoUrl0":"u","username0":"bot","refspec0":"r"}`},
		{"sensitive_settings keys dropped", `{}`, `{"refspec0":"x"}`, `{"mirrorRepoUrl0":"u","username0":"bot"}`},
		{"explicit settings key kept", `{"apiToken":"t"}`, `{}`, `{"mirrorRepoUrl0":"u","username0":"bot","refspec0":"r","apiToken":"t"}`},
	}
	for _, tc := range cases {
		got := publicSettings(stored, obj(t, tc.inSettings), obj(t, tc.sensitive))
		if !reflect.DeepEqual(got, obj(t, tc.want)) {
			t.Errorf("%s: got %v, want %s", tc.name, got, tc.want)
		}
	}
}

func TestMergeSettings(t *testing.T) {
	stored := obj(t, `{"url":"old","password0":"kept","apiToken":"old","refspec0":"dropped"}`)
	got := mergeSettings(obj(t, `{"url":"new"}`), obj(t, `{"apiToken":"new"}`), stored)
	want := obj(t, `{"url":"new","password0":"kept","apiToken":"new"}`)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	// A secret-looking key listed in settings is the configuration's to set.
	got = mergeSettings(obj(t, `{"password0":"plain"}`), obj(t, `{}`), stored)
	if got["password0"] != "plain" {
		t.Errorf("password0 = %v, want plain", got["password0"])
	}
}

func TestSharedAndSecretLookingKeys(t *testing.T) {
	if got := sharedKeys(obj(t, `{"a":1,"b":2}`), obj(t, `{"b":3,"c":4}`)); !reflect.DeepEqual(got, []string{"b"}) {
		t.Errorf("sharedKeys = %v", got)
	}
	if got := secretLookingKeys(obj(t, `{"url":1,"token":2,"password":3}`)); !reflect.DeepEqual(got, []string{"password", "token"}) {
		t.Errorf("secretLookingKeys = %v", got)
	}
}

// Saving settings must send back secrets Bitbucket already stores, because
// PUT replaces the whole settings object.
func TestHookApplyKeepsStoredSecrets(t *testing.T) {
	var put map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/latest/projects/PLAT/repos/api/settings/hooks/com.example:mirror/settings":
			_, _ = w.Write([]byte(`{"mirrorRepoUrl0":"old","password0":"stored-secret","refspec0":"r"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/rest/api/latest/projects/PLAT/repos/api/settings/hooks/com.example:mirror/enabled":
			body, _ := io.ReadAll(r.Body)
			if err := json.Unmarshal(body, &put); err != nil {
				t.Errorf("PUT body %q: %v", body, err)
			}
			_, _ = w.Write([]byte(`{}`))
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	c, err := client.New(srv.URL, "token", "test")
	if err != nil {
		t.Fatal(err)
	}
	r := &hookResource{repository: true, client: c}
	m := hookModel{
		scopeFields:       scopeFields{ProjectKey: types.StringValue("PLAT"), RepositorySlug: types.StringValue("api")},
		HookKey:           types.StringValue("com.example:mirror"),
		Enabled:           types.BoolValue(true),
		Settings:          jsontypes.NewNormalizedValue(`{"mirrorRepoUrl0":"new"}`),
		SensitiveSettings: jsontypes.NewNormalizedNull(),
	}
	if err := r.apply(t.Context(), m); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"mirrorRepoUrl0": "new", "password0": "stored-secret"}
	if !reflect.DeepEqual(put, want) {
		t.Errorf("PUT %v, want %v", put, want)
	}
}

func TestHookReadSettingsLeavesOutSecrets(t *testing.T) {
	r := &hookResource{}
	m := hookModel{Settings: jsontypes.NewNormalizedNull(), SensitiveSettings: jsontypes.NewNormalizedNull()}
	got, err := r.readSettings([]byte(`{"zeta":"a<b","password0":"p"}`), m)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"zeta":"a\u003cb"}`; got.ValueString() != want {
		t.Errorf("settings = %s, want %s", got.ValueString(), want)
	}
	// Only secrets stored and settings not managed: stays null.
	got, err = r.readSettings([]byte(`{"password0":"p"}`), m)
	if err != nil || !got.IsNull() {
		t.Errorf("settings = %v, %v; want null", got, err)
	}
}
