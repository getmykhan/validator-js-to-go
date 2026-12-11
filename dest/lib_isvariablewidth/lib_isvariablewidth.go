// Package lib_isvariablewidth ports src/lib/isVariableWidth.js.
package lib_isvariablewidth

import (
	"validator/lib_isfullwidth"
	"validator/lib_ishalfwidth"
	"validator/lib_util_assertString"
)

// IsVariableWidth reports whether str holds both full-width and half-width characters.
func IsVariableWidth(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	return lib_isfullwidth.FullWidth.Test(s) && lib_ishalfwidth.HalfWidth.Test(s), nil
}
