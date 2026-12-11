package main

import (
	"encoding/json"

	"validator/lib_util_multilineRegex"
)

func init() {
	fns["lib-util-multilineRegex.default"] = func(a []json.RawMessage) (any, error) {
		var parts []string
		for _, p := range arg(a, 0).([]any) {
			parts = append(parts, p.(string))
		}
		_, err := lib_util_multilineRegex.MultilineRegexp(parts, argStr(a, 1))
		if err != nil {
			return nil, err
		}
		return map[string]any{}, nil // a RegExp travels as its enumerable keys: none
	}
}
