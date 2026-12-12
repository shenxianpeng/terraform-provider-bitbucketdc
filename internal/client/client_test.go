// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c, err := New(srv.URL, "secret", "test")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestNewValidates(t *testing.T) {
	cases := []struct{ url, token string }{
		{"", "t"},
		{"https://bitbucket.example.com", ""},
		{"ftp://bitbucket.example.com", "t"},
	}
	for _, tc := range cases {
		if _, err := New(tc.url, tc.token, ""); err == nil {
			t.Errorf("New(%q, %q) succeeded, want error", tc.url, tc.token)
		}
	}
}

func TestGetPermissionExactMatchAcrossPages(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("Authorization = %q", got)
		}
		if r.URL.Path != "/rest/api/latest/projects/PROJ/permissions/groups" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if r.URL.Query().Get("filter") != "dev" {
			t.Errorf("filter = %q", r.URL.Query().Get("filter"))
		}
		switch r.URL.Query().Get("start") {
		case "0":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"isLastPage": false, "nextPageStart": 1,
				"values": []any{map[string]any{"group": map[string]any{"name": "dev-ops"}, "permission": "PROJECT_ADMIN"}},
			})
		case "1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"isLastPage": true,
				"values":     []any{map[string]any{"group": map[string]any{"name": "dev"}, "permission": "PROJECT_WRITE"}},
			})
		default:
			t.Errorf("unexpected start %q", r.URL.Query().Get("start"))
		}
	})

	perm, found, err := c.GetPermission(t.Context(), PermissionScope{ProjectKey: "PROJ"}, Group, "dev")
	if err != nil || !found || perm != ProjectWrite {
		t.Fatalf("got %q %v %v, want PROJECT_WRITE true nil", perm, found, err)
	}
}

func TestGetPermissionNotFound(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"isLastPage": true, "values": []any{}})
	})
	_, found, err := c.GetPermission(t.Context(), PermissionScope{ProjectKey: "PROJ"}, Group, "nobody")
	if err != nil || found {
		t.Fatalf("got found=%v err=%v, want false nil", found, err)
	}
}

func TestSetAndRevokePermission(t *testing.T) {
	var calls []string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Query().Encode())
		w.WriteHeader(http.StatusNoContent)
	})
	if err := c.SetPermission(t.Context(), PermissionScope{ProjectKey: "PROJ"}, Group, "dev team", ProjectRead); err != nil {
		t.Fatal(err)
	}
	if err := c.RevokePermission(t.Context(), PermissionScope{ProjectKey: "PROJ"}, Group, "dev team"); err != nil {
		t.Fatal(err)
	}
	want := []string{"PUT name=dev+team&permission=PROJECT_READ", "DELETE name=dev+team"}
	if len(calls) != 2 || calls[0] != want[0] || calls[1] != want[1] {
		t.Fatalf("calls = %v, want %v", calls, want)
	}
}

func TestAPIErrorCarriesBitbucketMessage(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errors":[{"message":"Project NOPE does not exist."}]}`))
	})
	_, _, err := c.GetPermission(t.Context(), PermissionScope{ProjectKey: "NOPE"}, Group, "dev")
	if !IsNotFound(err) {
		t.Fatalf("IsNotFound(%v) = false", err)
	}
	if got := err.Error(); got != "GET /rest/api/latest/projects/NOPE/permissions/groups: 404 Project NOPE does not exist." {
		t.Fatalf("error = %q", got)
	}
}

func TestRepositoryUserPermissionPath(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/latest/projects/PROJ/repos/my-repo/permissions/users" {
			t.Errorf("path = %q", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"isLastPage": true,
			"values":     []any{map[string]any{"user": map[string]any{"name": "alice"}, "permission": "REPO_ADMIN"}},
		})
	})
	perm, found, err := c.GetPermission(t.Context(), PermissionScope{ProjectKey: "PROJ", RepositorySlug: "my-repo"}, User, "alice")
	if err != nil || !found || perm != RepoAdmin {
		t.Fatalf("got %q %v %v, want REPO_ADMIN true nil", perm, found, err)
	}
}
