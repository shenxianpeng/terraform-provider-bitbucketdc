// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
)

// Some plugins keep credentials in hook settings, for example the Mirror
// Hook's password0. Keys whose names look like this are treated as secrets
// unless the configuration lists them in settings.
var secretKey = regexp.MustCompile(`(?i)(password|passwd|secret|token|credential|private.?key|api.?key)`)

// decodeJSON decodes with UseNumber so numbers keep their literal text.
// Re-marshalling the result gives jsonencode() form: sorted object keys and
// <, >, & escaped.
func decodeJSON(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return v, nil
}

// settingsObject decodes a settings attribute. A null value is an empty object.
func settingsObject(v jsontypes.Normalized) (map[string]any, error) {
	if v.IsNull() || v.IsUnknown() {
		return map[string]any{}, nil
	}
	return decodeObject([]byte(v.ValueString()))
}

func decodeObject(raw []byte) (map[string]any, error) {
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	v, err := decodeJSON(raw)
	if err != nil {
		return nil, err
	}
	obj, ok := v.(map[string]any)
	if !ok {
		return nil, errors.New("hook settings must be a JSON object")
	}
	return obj, nil
}

// publicSettings drops secrets from settings stored in Bitbucket: keys the
// configuration has in sensitive_settings, and keys that look secret unless
// the configuration has them in settings.
func publicSettings(stored map[string]any, inSettings, inSensitive map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range stored {
		if _, ok := inSensitive[k]; ok {
			continue
		}
		if _, ok := inSettings[k]; !ok && secretKey.MatchString(k) {
			continue
		}
		out[k] = v
	}
	return out
}

// mergeSettings builds the object to send to Bitbucket. Saving settings
// replaces the whole object, so stored keys that look secret and that the
// configuration does not mention are sent back unchanged.
func mergeSettings(settings, sensitive, stored map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range stored {
		_, inSettings := settings[k]
		_, inSensitive := sensitive[k]
		if !inSettings && !inSensitive && secretKey.MatchString(k) {
			out[k] = v
		}
	}
	for k, v := range settings {
		out[k] = v
	}
	for k, v := range sensitive {
		out[k] = v
	}
	return out
}

// sharedKeys lists keys present in both objects, sorted.
func sharedKeys(a, b map[string]any) []string {
	var keys []string
	for k := range a {
		if _, ok := b[k]; ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}

// secretLookingKeys lists the keys of obj that look secret, sorted.
func secretLookingKeys(obj map[string]any) []string {
	var keys []string
	for k := range obj {
		if secretKey.MatchString(k) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}
