// Package lib_isbytelength ports src/lib/isByteLength.js.
package lib_isbytelength

import (
	"validator/jserr"
	"validator/jsopt"
	"validator/jsval"
	"validator/lib_util_assertString"
)

// IsByteLength ports isByteLength(str, options) and the legacy isByteLength(str, min, max).
func IsByteLength(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	var min, max any
	o := jsopt.Get(opts, 0)
	if jsopt.IsObject(o) {
		if o == nil {
			return false, jserr.TypeError{Msg: "Cannot read properties of null"}
		}
		min = float64(0)
		if m := jsopt.Prop(o, "min"); jsopt.Truthy(m) {
			min = m
		}
		max = jsopt.Prop(o, "max")
	} else {
		min, max = o, jsopt.Get(opts, 1)
	}
	n := float64(len(s))
	return n >= jsval.ToNumber(min) && (max == jsval.Undef || n <= jsval.ToNumber(max)), nil
}
