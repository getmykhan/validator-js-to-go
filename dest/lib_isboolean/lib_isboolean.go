// Package lib_isboolean ports src/lib/isBoolean.js.
package lib_isboolean

import (
	"validator/jserr"
	"validator/jsopt"
	"validator/jsval"
	"validator/lib_util_assertString"
)

var strictBooleans = []string{"true", "false", "1", "0"}
var looseBooleans = []string{"true", "false", "1", "0", "yes", "no"}

func in(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// IsBoolean ports isBoolean(str, options = { loose: false }).
func IsBoolean(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	options, passed := jsopt.Arg(opts, 0)
	if passed && options == nil {
		return false, jserr.TypeError{Msg: "Cannot read properties of null"}
	}
	if passed && jsopt.Truthy(jsopt.Prop(options, "loose")) {
		return in(looseBooleans, jsval.ToLower(s)), nil
	}
	return in(strictBooleans, s), nil
}
