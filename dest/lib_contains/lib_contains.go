// Package lib_contains ports src/lib/contains.js.
package lib_contains

import (
	"strings"

	"validator/jsopt"
	"validator/jsval"
	"validator/lib_util_assertString"
	"validator/lib_util_toString"
)

// splitLen is len(s.split(sep)) in JS.
func splitLen(s, sep string) int {
	if sep == "" {
		return jsval.Len(s)
	}
	return strings.Count(s, sep) + 1
}

// Contains ports contains(str, elem, options) with merge(options, { ignoreCase: false, minOccurrences: 1 }).
// rest holds elem and options as passed (undefined when missing).
func Contains(str any, rest ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	o, err := jsopt.Merge(rest, 1, map[string]any{"ignoreCase": false, "minOccurrences": float64(1)})
	if err != nil {
		return false, err
	}
	var elem any
	if len(rest) > 0 {
		elem = rest[0]
	}
	e := lib_util_toString.ToString(elem)
	if jsopt.Truthy(o["ignoreCase"]) {
		s, e = jsval.ToLower(s), jsval.ToLower(e)
	}
	return float64(splitLen(s, e)) > jsval.ToNumber(o["minOccurrences"]), nil
}
