// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// DefaultReviewers is a default reviewer condition: pull requests from a
// source branch to a target branch get Reviewers added, and need
// RequiredApprovals of them to approve.
type DefaultReviewers struct {
	ID                int64
	Scope             string // PROJECT or REPOSITORY
	Source            RefMatcher
	Target            RefMatcher
	Reviewers         []string // usernames
	RequiredApprovals int64
}

type userRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name,omitempty"`
}

type conditionRequest struct {
	Source            RefMatcher `json:"sourceMatcher"`
	Target            RefMatcher `json:"targetMatcher"`
	Reviewers         []userRef  `json:"reviewers"`
	RequiredApprovals int64      `json:"requiredApprovals"`
}

type conditionResponse struct {
	ID                int64        `json:"id"`
	Scope             SettingScope `json:"scope"`
	Source            RefMatcher   `json:"sourceRefMatcher"`
	Target            RefMatcher   `json:"targetRefMatcher"`
	Reviewers         []userRef    `json:"reviewers"`
	RequiredApprovals int64        `json:"requiredApprovals"`
}

func (r conditionResponse) condition() *DefaultReviewers {
	d := &DefaultReviewers{ID: r.ID, Scope: r.Scope.Type, Source: r.Source, Target: r.Target, RequiredApprovals: r.RequiredApprovals}
	for _, u := range r.Reviewers {
		d.Reviewers = append(d.Reviewers, u.Name)
	}
	return d
}

func (s Scope) defaultReviewersPath() string {
	return "/rest/default-reviewers/1.0" + s.suffix()
}

// UserID looks up a user's numeric ID by username.
func (c *Client) UserID(ctx context.Context, name string) (int64, error) {
	// The filter matches names, display names and emails as substrings.
	users, err := getAll[userRef](ctx, c, "/rest/api/latest/users", url.Values{"filter": {name}})
	if err != nil {
		return 0, err
	}
	for _, u := range users {
		if u.Name == name {
			return u.ID, nil
		}
	}
	return 0, fmt.Errorf("no user named %q", name)
}

func (c *Client) conditionRequest(ctx context.Context, d DefaultReviewers) (conditionRequest, error) {
	req := conditionRequest{Source: d.Source, Target: d.Target, Reviewers: []userRef{}, RequiredApprovals: d.RequiredApprovals}
	for _, name := range d.Reviewers {
		id, err := c.UserID(ctx, name)
		if err != nil {
			return req, err
		}
		req.Reviewers = append(req.Reviewers, userRef{ID: id})
	}
	return req, nil
}

// CreateDefaultReviewers adds a default reviewer condition.
func (c *Client) CreateDefaultReviewers(ctx context.Context, scope Scope, d DefaultReviewers) (*DefaultReviewers, error) {
	req, err := c.conditionRequest(ctx, d)
	if err != nil {
		return nil, err
	}
	var resp conditionResponse
	if err := c.do(ctx, http.MethodPost, scope.defaultReviewersPath()+"/condition", nil, req, &resp); err != nil {
		return nil, err
	}
	return resp.condition(), nil
}

// UpdateDefaultReviewers changes a default reviewer condition.
func (c *Client) UpdateDefaultReviewers(ctx context.Context, scope Scope, d DefaultReviewers) (*DefaultReviewers, error) {
	req, err := c.conditionRequest(ctx, d)
	if err != nil {
		return nil, err
	}
	var resp conditionResponse
	if err := c.do(ctx, http.MethodPut, fmt.Sprintf("%s/condition/%d", scope.defaultReviewersPath(), d.ID), nil, req, &resp); err != nil {
		return nil, err
	}
	return resp.condition(), nil
}

// GetDefaultReviewers returns the condition with the given ID that belongs to
// scope itself (not one a repository inherits). found is false when there is none.
func (c *Client) GetDefaultReviewers(ctx context.Context, scope Scope, id int64) (d *DefaultReviewers, found bool, err error) {
	// There is no single-condition GET; the list is not paged.
	var all []conditionResponse
	if err := c.do(ctx, http.MethodGet, scope.defaultReviewersPath()+"/conditions", nil, nil, &all); err != nil {
		return nil, false, err
	}
	for _, r := range all {
		if r.ID == id && r.Scope.Type == scope.ScopeType() {
			return r.condition(), true, nil
		}
	}
	return nil, false, nil
}

// DeleteDefaultReviewers removes a default reviewer condition.
func (c *Client) DeleteDefaultReviewers(ctx context.Context, scope Scope, id int64) error {
	return c.do(ctx, http.MethodDelete, fmt.Sprintf("%s/condition/%d", scope.defaultReviewersPath(), id), nil, nil, nil)
}
