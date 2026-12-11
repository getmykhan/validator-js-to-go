// Package lib_isnumeric ports src/lib/isNumeric.js.
package lib_isnumeric

import (
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_alpha"
	"validator/lib_util_assertString"
)

var numericNoSymbols = jsre.New(`^[0-9]+$`, "")

// IsNumeric ports isNumeric(str, options) with no_symbols and locale.
func IsNumeric(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	var o map[string]any
	if v := jsopt.Get(opts, 0); jsopt.Truthy(v) {
		o, _ = v.(map[string]any)
	}
	if jsopt.Truthy(o["no_symbols"]) {
		return numericNoSymbols.Test(s), nil
	}
	sep := "."
	if l := o["locale"]; jsopt.Truthy(l) {
		if d, ok := lib_alpha.Decimal[jsval.ToString(l)]; ok {
			sep = d
		} else {
			sep = "undefined" // a character class holding the letters of "undefined"
		}
	}
	return jsre.New(`^[+-]?([0-9]*[`+sep+`])?[0-9]+$`, "").Test(s), nil
}
