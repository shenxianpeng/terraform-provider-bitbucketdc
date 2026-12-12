// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestSaveBranchRestrictionSendsEmptyLists(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/rest/branch-permissions/2.0/projects/PROJ/repos/api/restrictions" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var got map[string]any
		_ = json.Unmarshal(body, &got)
		for _, k := range []string{"users", "groups", "accessKeys"} {
			if l, ok := got[k].([]any); !ok || len(l) != 0 {
				t.Errorf("%s = %v, want []", k, got[k])
			}
		}
		_, _ = w.Write([]byte(`{"id":5,"scope":{"type":"REPOSITORY"},"type":"no-deletes",
			"matcher":{"id":"refs/heads/main","type":{"id":"BRANCH"}},
			"users":[{"name":"alice"}],"groups":["devs"],"accessKeys":[{"key":{"id":9}}]}`))
	})
	b, err := c.SaveBranchRestriction(t.Context(), Scope{ProjectKey: "PROJ", RepositorySlug: "api"},
		BranchRestriction{Type: RestrictNoDeletes, Matcher: NewRefMatcher(MatchBranch, "refs/heads/main")})
	if err != nil {
		t.Fatal(err)
	}
	if b.ID != 5 || b.Scope != "REPOSITORY" || b.Users[0] != "alice" || b.Groups[0] != "devs" || b.AccessKeyIDs[0] != 9 {
		t.Errorf("got %+v", b)
	}
}

func TestGetDefaultReviewersSkipsInherited(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/default-reviewers/1.0/projects/PROJ/repos/api/conditions" {
			t.Errorf("path = %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`[
			{"id":1,"scope":{"type":"PROJECT"},"reviewers":[{"id":4,"name":"bob"}]},
			{"id":2,"scope":{"type":"REPOSITORY"},"reviewers":[{"id":3,"name":"alice"}],"requiredApprovals":1}]`))
	})
	scope := Scope{ProjectKey: "PROJ", RepositorySlug: "api"}
	if _, found, err := c.GetDefaultReviewers(t.Context(), scope, 1); err != nil || found {
		t.Errorf("inherited condition: found=%v err=%v, want not found", found, err)
	}
	d, found, err := c.GetDefaultReviewers(t.Context(), scope, 2)
	if err != nil || !found || d.Reviewers[0] != "alice" || d.RequiredApprovals != 1 {
		t.Errorf("got %+v found=%v err=%v", d, found, err)
	}
}

func TestUserIDExactMatch(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"values":[{"id":7,"name":"alice"},{"id":8,"name":"al"}],"isLastPage":true}`))
	})
	id, err := c.UserID(t.Context(), "al")
	if err != nil || id != 8 {
		t.Errorf("UserID = %d, %v; want 8", id, err)
	}
	if _, err := c.UserID(t.Context(), "nobody"); err == nil {
		t.Error("UserID(nobody) succeeded, want error")
	}
}

func TestHookCalls(t *testing.T) {
	type call struct{ method, path, body string }
	var calls []call
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		calls = append(calls, call{r.Method, r.URL.EscapedPath(), string(body)})
		if r.Method == http.MethodGet {
			w.WriteHeader(http.StatusNoContent)
		}
	})
	scope := Scope{ProjectKey: "PROJ"}
	key := "com.example:hook"
	if err := c.EnableHook(t.Context(), scope, key, nil); err != nil {
		t.Fatal(err)
	}
	if err := c.EnableHook(t.Context(), scope, key, json.RawMessage(`{"n":"2"}`)); err != nil {
		t.Fatal(err)
	}
	if err := c.DisableHook(t.Context(), scope, key); err != nil {
		t.Fatal(err)
	}
	if err := c.InheritHook(t.Context(), Scope{ProjectKey: "PROJ", RepositorySlug: "api"}, key); err != nil {
		t.Fatal(err)
	}
	raw, err := c.GetHookSettings(t.Context(), scope, key)
	if err != nil || raw != nil {
		t.Errorf("settings = %q, %v; want nil for 204", raw, err)
	}
	base := "/rest/api/latest/projects/PROJ/settings/hooks/com.example:hook"
	want := []call{
		{http.MethodPut, base + "/enabled", ""},
		{http.MethodPut, base + "/enabled", `{"n":"2"}`},
		{http.MethodDelete, base + "/enabled", ""},
		{http.MethodDelete, "/rest/api/latest/projects/PROJ/repos/api/settings/hooks/com.example:hook", ""},
		{http.MethodGet, base + "/settings", ""},
	}
	if len(calls) != len(want) {
		t.Fatalf("calls = %+v", calls)
	}
	for i := range want {
		if calls[i] != want[i] {
			t.Errorf("call %d = %+v, want %+v", i, calls[i], want[i])
		}
	}
}
