// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"context"
	"fmt"
	"net/http"
)

// Branch restriction types.
const (
	RestrictReadOnly        = "read-only"
	RestrictNoDeletes       = "no-deletes"
	RestrictFastForwardOnly = "fast-forward-only"
	RestrictPullRequestOnly = "pull-request-only"
	RestrictNoCreates       = "no-creates"
)

// RestrictionTypes lists the valid branch restriction types.
var RestrictionTypes = []string{RestrictReadOnly, RestrictNoDeletes, RestrictFastForwardOnly, RestrictPullRequestOnly, RestrictNoCreates}

// BranchRestriction is a branch permission. Users, Groups and AccessKeyIDs
// are exempt from it.
type BranchRestriction struct {
	ID           int64
	Scope        string // PROJECT or REPOSITORY
	Type         string
	Matcher      RefMatcher
	Users        []string
	Groups       []string
	AccessKeyIDs []int64
}

type restrictionRequest struct {
	Type       string     `json:"type"`
	Matcher    RefMatcher `json:"matcher"`
	Users      []string   `json:"users"`
	Groups     []string   `json:"groups"`
	AccessKeys []int64    `json:"accessKeys"`
}

type restrictionResponse struct {
	ID      int64        `json:"id"`
	Scope   SettingScope `json:"scope"`
	Type    string       `json:"type"`
	Matcher RefMatcher   `json:"matcher"`
	Users   []struct {
		Name string `json:"name"`
	} `json:"users"`
	Groups     []string `json:"groups"`
	AccessKeys []struct {
		Key struct {
			ID int64 `json:"id"`
		} `json:"key"`
	} `json:"accessKeys"`
}

func (r restrictionResponse) restriction() *BranchRestriction {
	b := &BranchRestriction{ID: r.ID, Scope: r.Scope.Type, Type: r.Type, Matcher: r.Matcher, Groups: r.Groups}
	for _, u := range r.Users {
		b.Users = append(b.Users, u.Name)
	}
	for _, k := range r.AccessKeys {
		b.AccessKeyIDs = append(b.AccessKeyIDs, k.Key.ID)
	}
	return b
}

func (s Scope) restrictionsPath() string {
	return "/rest/branch-permissions/2.0" + s.suffix() + "/restrictions"
}

// SaveBranchRestriction creates a branch restriction. Bitbucket keeps one
// restriction per type and matcher in a scope, so saving one that exists
// replaces its exemptions and keeps its ID.
func (c *Client) SaveBranchRestriction(ctx context.Context, scope Scope, b BranchRestriction) (*BranchRestriction, error) {
	req := restrictionRequest{
		Type: b.Type, Matcher: b.Matcher,
		Users: nonNil(b.Users), Groups: nonNil(b.Groups), AccessKeys: nonNil(b.AccessKeyIDs),
	}
	var resp restrictionResponse
	if err := c.do(ctx, http.MethodPost, scope.restrictionsPath(), nil, req, &resp); err != nil {
		return nil, err
	}
	return resp.restriction(), nil
}

// GetBranchRestriction returns a restriction by ID. On a repository scope
// Bitbucket also returns project restrictions; check Scope.
func (c *Client) GetBranchRestriction(ctx context.Context, scope Scope, id int64) (*BranchRestriction, error) {
	var resp restrictionResponse
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("%s/%d", scope.restrictionsPath(), id), nil, nil, &resp); err != nil {
		return nil, err
	}
	return resp.restriction(), nil
}

// DeleteBranchRestriction removes a restriction.
func (c *Client) DeleteBranchRestriction(ctx context.Context, scope Scope, id int64) error {
	return c.do(ctx, http.MethodDelete, fmt.Sprintf("%s/%d", scope.restrictionsPath(), id), nil, nil, nil)
}

// nonNil turns a nil slice into an empty one so it encodes as [] and clears
// the field on the server.
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
