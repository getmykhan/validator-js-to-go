// Package lib_islowercase ports src/lib/isLowercase.js.
package lib_islowercase

import (
	"validator/jsval"
	"validator/lib_util_assertString"
)

// IsLowercase reports whether str equals its lower-cased form.
func IsLowercase(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	return s == jsval.ToLower(s), nil
}
