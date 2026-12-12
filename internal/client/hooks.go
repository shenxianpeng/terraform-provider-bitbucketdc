// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// Hook is the state of a repository hook or merge check in a scope.
type Hook struct {
	Key     string
	Enabled bool
	// Scope is where the state comes from. A repository that has no state
	// of its own inherits the project's and reports PROJECT.
	Scope string
}

type hookResponse struct {
	Details struct {
		Key string `json:"key"`
	} `json:"details"`
	Enabled bool         `json:"enabled"`
	Scope   SettingScope `json:"scope"`
}

func (s Scope) hookPath(key string) string {
	return s.apiPath() + "/settings/hooks/" + url.PathEscape(key)
}

// GetHook returns a hook's state.
func (c *Client) GetHook(ctx context.Context, scope Scope, key string) (*Hook, error) {
	var resp hookResponse
	if err := c.do(ctx, http.MethodGet, scope.hookPath(key), nil, nil, &resp); err != nil {
		return nil, err
	}
	return &Hook{Key: resp.Details.Key, Enabled: resp.Enabled, Scope: resp.Scope.Type}, nil
}

// EnableHook turns a hook on. settings, when not nil, is the hook's JSON
// configuration and replaces any stored one.
func (c *Client) EnableHook(ctx context.Context, scope Scope, key string, settings json.RawMessage) error {
	var body any
	if settings != nil {
		body = settings
	}
	return c.do(ctx, http.MethodPut, scope.hookPath(key)+"/enabled", nil, body, nil)
}

// DisableHook turns a hook off in scope. On a repository this overrides
// the project's state rather than inheriting it.
func (c *Client) DisableHook(ctx context.Context, scope Scope, key string) error {
	return c.do(ctx, http.MethodDelete, scope.hookPath(key)+"/enabled", nil, nil, nil)
}

// InheritHook drops a repository's own hook state so it follows the project again.
func (c *Client) InheritHook(ctx context.Context, scope Scope, key string) error {
	return c.do(ctx, http.MethodDelete, scope.hookPath(key), nil, nil, nil)
}

// GetHookSettings returns a hook's stored JSON configuration, or nil when it has none.
func (c *Client) GetHookSettings(ctx context.Context, scope Scope, key string) (json.RawMessage, error) {
	var raw json.RawMessage
	if err := c.do(ctx, http.MethodGet, scope.hookPath(key)+"/settings", nil, nil, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// SetHookSettings stores a hook's JSON configuration without changing whether it is on.
func (c *Client) SetHookSettings(ctx context.Context, scope Scope, key string, settings json.RawMessage) error {
	return c.do(ctx, http.MethodPut, scope.hookPath(key)+"/settings", nil, settings, nil)
}
