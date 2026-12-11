// Package lib_isempty ports src/lib/isEmpty.js.
package lib_isempty

import (
	"validator/jsopt"
	"validator/jsval"
	"validator/lib_util_assertString"
)

// IsEmpty ports isEmpty(str, options) with merge(options, { ignore_whitespace: false }).
func IsEmpty(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	o, err := jsopt.Merge(opts, 0, map[string]any{"ignore_whitespace": false})
	if err != nil {
		return false, err
	}
	if jsopt.Truthy(o["ignore_whitespace"]) {
		return jsval.Trim(s) == "", nil
	}
	return s == "", nil
}
