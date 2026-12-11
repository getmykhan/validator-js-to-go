// Package lib_isuppercase ports src/lib/isUppercase.js.
package lib_isuppercase

import (
	"validator/jsval"
	"validator/lib_util_assertString"
)

// IsUppercase reports whether str equals its upper-cased form.
func IsUppercase(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	return s == jsval.ToUpper(s), nil
}
