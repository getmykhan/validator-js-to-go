// Package lib_util_assertString ports src/lib/util/assertString.js.
package lib_util_assertString

import "validator/jserr"

// AssertString raises TypeError unless input is a string. A JS value is nil, bool, float64,
// string, []any or map[string]any.
func AssertString(input any) error {
	if _, ok := input.(string); ok {
		return nil
	}
	return jserr.TypeError{Msg: "Expected a string"}
}
