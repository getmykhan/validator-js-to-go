// Package lib_isbase32 ports src/lib/isBase32.js.
package lib_isbase32

import (
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

var base32 = jsre.New(`^[A-Z2-7]+=*$`, "")
var crockfordBase32 = jsre.New(`^[A-HJKMNP-TV-Z0-9]+$`, "")

// IsBase32 ports isBase32(str, options) with merge(options, { crockford: false }).
func IsBase32(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	o, err := jsopt.Merge(opts, 0, map[string]any{"crockford": false})
	if err != nil {
		return false, err
	}
	if jsopt.Truthy(o["crockford"]) {
		return crockfordBase32.Test(s), nil
	}
	return jsval.Len(s)%8 == 0 && base32.Test(s), nil
}
