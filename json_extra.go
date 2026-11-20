// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"encoding/json"
	"reflect"
	"strings"
	"sync"
)

// Some API objects are documents the dashboard owns (an on-call schedule's
// config): the API stores them as sent and a write replaces them whole. A
// client that decoded only the keys it knows would drop the others on its next
// write. The types below keep those keys: unmarshalKeepingExtra stores them in
// an Extra map, and marshalWithExtra writes them back next to the known keys.

var jsonKeysCache sync.Map // reflect.Type -> map[string]bool

// jsonKeys returns the JSON keys of the exported fields of struct type t.
func jsonKeys(t reflect.Type) map[string]bool {
	if cached, ok := jsonKeysCache.Load(t); ok {
		return cached.(map[string]bool)
	}
	keys := make(map[string]bool, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}
		name := field.Name
		if tag, ok := field.Tag.Lookup("json"); ok {
			if tag == "-" {
				continue
			}
			if tagName := strings.Split(tag, ",")[0]; tagName != "" {
				name = tagName
			}
		}
		keys[name] = true
	}
	jsonKeysCache.Store(t, keys)
	return keys
}

// unmarshalKeepingExtra decodes data into target (a pointer to a struct type
// without custom JSON methods) and returns the keys target has no field for.
func unmarshalKeepingExtra(data []byte, target any) (map[string]json.RawMessage, error) {
	if err := json.Unmarshal(data, target); err != nil {
		return nil, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return nil, err
	}
	known := jsonKeys(reflect.TypeOf(target).Elem())
	var extra map[string]json.RawMessage
	for key, value := range all {
		if known[key] {
			continue
		}
		if extra == nil {
			extra = make(map[string]json.RawMessage)
		}
		extra[key] = value
	}
	return extra, nil
}

// marshalWithExtra encodes value (a struct without custom JSON methods) and
// adds the extra keys it has no field for. A known key always wins.
func marshalWithExtra(value any, extra map[string]json.RawMessage) ([]byte, error) {
	data, err := json.Marshal(value)
	if err != nil || len(extra) == 0 {
		return data, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return nil, err
	}
	known := jsonKeys(reflect.TypeOf(value))
	for key, raw := range extra {
		if known[key] {
			continue
		}
		all[key] = raw
	}
	return json.Marshal(all)
}
