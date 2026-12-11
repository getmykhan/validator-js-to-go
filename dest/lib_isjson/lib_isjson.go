// Package lib_isjson ports src/lib/isJSON.js.
package lib_isjson

import (
	"bytes"
	"encoding/json"

	"validator/jsopt"
	"validator/lib_util_assertString"
)

// IsJSON ports isJSON(str, options) with merge(options, { allow_primitives: false }).
// Everything inside the JS try block, including a failing merge, answers false.
func IsJSON(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	o, err := jsopt.Merge(opts, 0, map[string]any{"allow_primitives": false, "allow_any_value": false})
	if err != nil {
		return false, nil
	}
	if !json.Valid([]byte(s)) {
		return false, nil
	}
	dec := json.NewDecoder(bytes.NewReader([]byte(s)))
	dec.UseNumber()
	var obj any
	if dec.Decode(&obj) != nil {
		return false, nil
	}
	if jsopt.Truthy(o["allow_any_value"]) {
		return true, nil
	}
	switch v := obj.(type) {
	case nil:
		return jsopt.Truthy(o["allow_primitives"]), nil
	case bool:
		return jsopt.Truthy(o["allow_primitives"]), nil
	case map[string]any, []any:
		_ = v
		return true, nil
	}
	return false, nil
}
