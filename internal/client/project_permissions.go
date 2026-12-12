// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"net/http"
	"net/url"
)

// Project permission levels accepted by Bitbucket Data Center.
const (
	ProjectRead  = "PROJECT_READ"
	ProjectWrite = "PROJECT_WRITE"
	ProjectAdmin = "PROJECT_ADMIN"
)

// ProjectPermissions lists the valid project permission levels.
var ProjectPermissions = []string{ProjectRead, ProjectWrite, ProjectAdmin}

type groupPermission struct {
	Group struct {
		Name string `json:"name"`
	} `json:"group"`
	Permission string `json:"permission"`
}

func projectGroupsPath(projectKey string) string {
	return "/rest/api/latest/projects/" + url.PathEscape(projectKey) + "/permissions/groups"
}

// GetProjectGroupPermission returns the permission a group holds on a project.
// found is false when the group has no explicit permission there.
func (c *Client) GetProjectGroupPermission(ctx context.Context, projectKey, group string) (permission string, found bool, err error) {
	// The filter is a substring match, so check names exactly.
	perms, err := getAll[groupPermission](ctx, c, projectGroupsPath(projectKey), url.Values{"filter": {group}})
	if err != nil {
		return "", false, err
	}
	for _, p := range perms {
		if p.Group.Name == group {
			return p.Permission, true, nil
		}
	}
	return "", false, nil
}

// SetProjectGroupPermission grants or changes a group's permission on a project.
func (c *Client) SetProjectGroupPermission(ctx context.Context, projectKey, group, permission string) error {
	q := url.Values{"name": {group}, "permission": {permission}}
	return c.do(ctx, http.MethodPut, projectGroupsPath(projectKey), q, nil, nil)
}

// RevokeProjectGroupPermission removes a group's explicit permission on a project.
func (c *Client) RevokeProjectGroupPermission(ctx context.Context, projectKey, group string) error {
	return c.do(ctx, http.MethodDelete, projectGroupsPath(projectKey), url.Values{"name": {group}}, nil, nil)
}
