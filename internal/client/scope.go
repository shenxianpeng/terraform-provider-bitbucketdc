// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package client

import "net/url"

// Scope is the project, or a repository in it, that a setting applies to.
type Scope struct {
	ProjectKey     string
	RepositorySlug string // empty for project settings
}

// IsRepository reports whether the scope is a repository.
func (s Scope) IsRepository() bool { return s.RepositorySlug != "" }

// ScopeType is the scope type Bitbucket reports for a setting.
func (s Scope) ScopeType() string {
	if s.IsRepository() {
		return "REPOSITORY"
	}
	return "PROJECT"
}

// suffix is the part of a REST path after the API prefix.
func (s Scope) suffix() string {
	p := "/projects/" + url.PathEscape(s.ProjectKey)
	if s.IsRepository() {
		p += "/repos/" + url.PathEscape(s.RepositorySlug)
	}
	return p
}

// apiPath is the scope under the core REST API.
func (s Scope) apiPath() string { return "/rest/api/latest" + s.suffix() }

// SettingScope is the scope Bitbucket returns with a setting. A repository
// endpoint also returns settings inherited from the project.
type SettingScope struct {
	Type string `json:"type"`
}

// RefMatcher selects branches. Type is one of the RefMatcher* constants.
type RefMatcher struct {
	ID   string `json:"id"`
	Type struct {
		ID string `json:"id"`
	} `json:"type"`
}

// Ref matcher types.
const (
	MatchAnyRef        = "ANY_REF"
	MatchBranch        = "BRANCH"
	MatchPattern       = "PATTERN"
	MatchModelCategory = "MODEL_CATEGORY"
	MatchModelBranch   = "MODEL_BRANCH"

	// AnyRefMatcherID is the matcher ID Bitbucket uses with ANY_REF.
	AnyRefMatcherID = "ANY_REF_MATCHER_ID"
)

// RefMatcherTypes lists the valid ref matcher types.
var RefMatcherTypes = []string{MatchAnyRef, MatchBranch, MatchPattern, MatchModelCategory, MatchModelBranch}

// NewRefMatcher builds a matcher of the given type.
func NewRefMatcher(matcherType, id string) RefMatcher {
	m := RefMatcher{ID: id}
	m.Type.ID = matcherType
	return m
}
