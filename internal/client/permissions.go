// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"context"
	"net/http"
	"net/url"
)

// Permission levels accepted by Bitbucket Data Center.
const (
	ProjectRead  = "PROJECT_READ"
	ProjectWrite = "PROJECT_WRITE"
	ProjectAdmin = "PROJECT_ADMIN"

	RepoRead  = "REPO_READ"
	RepoWrite = "REPO_WRITE"
	RepoAdmin = "REPO_ADMIN"
)

// ProjectPermissions lists the valid project permission levels.
var ProjectPermissions = []string{ProjectRead, ProjectWrite, ProjectAdmin}

// RepoPermissions lists the valid repository permission levels.
var RepoPermissions = []string{RepoRead, RepoWrite, RepoAdmin}

// Principal is who a permission is granted to.
type Principal string

// Principals Bitbucket can grant permissions to.
const (
	Group Principal = "groups"
	User  Principal = "users"
)

// PermissionScope is the project or repository a permission applies to.
type PermissionScope struct {
	ProjectKey     string
	RepositorySlug string // empty for project permissions
}

func (s PermissionScope) path(p Principal) string {
	base := "/rest/api/latest/projects/" + url.PathEscape(s.ProjectKey)
	if s.RepositorySlug != "" {
		base += "/repos/" + url.PathEscape(s.RepositorySlug)
	}
	return base + "/permissions/" + string(p)
}

type permissionEntry struct {
	Group struct {
		Name string `json:"name"`
	} `json:"group"`
	User struct {
		Name string `json:"name"`
	} `json:"user"`
	Permission string `json:"permission"`
}

func (e permissionEntry) name(p Principal) string {
	if p == User {
		return e.User.Name
	}
	return e.Group.Name
}

// GetPermission returns the explicit permission a group or user holds on a project or repository.
// found is false when there is none.
func (c *Client) GetPermission(ctx context.Context, scope PermissionScope, p Principal, name string) (permission string, found bool, err error) {
	// The filter is a substring match, so compare names exactly.
	entries, err := getAll[permissionEntry](ctx, c, scope.path(p), url.Values{"filter": {name}})
	if err != nil {
		return "", false, err
	}
	for _, e := range entries {
		if e.name(p) == name {
			return e.Permission, true, nil
		}
	}
	return "", false, nil
}

// SetPermission grants or changes a permission.
func (c *Client) SetPermission(ctx context.Context, scope PermissionScope, p Principal, name, permission string) error {
	q := url.Values{"name": {name}, "permission": {permission}}
	return c.do(ctx, http.MethodPut, scope.path(p), q, nil, nil)
}

// RevokePermission removes an explicit permission.
func (c *Client) RevokePermission(ctx context.Context, scope PermissionScope, p Principal, name string) error {
	return c.do(ctx, http.MethodDelete, scope.path(p), url.Values{"name": {name}}, nil, nil)
}
