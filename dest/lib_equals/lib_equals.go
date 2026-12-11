// Package lib_equals ports src/lib/equals.js.
package lib_equals

import "validator/lib_util_assertString"

// Equals reports whether str === comparison; str must be a string.
func Equals(str any, comparison any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	c, ok := comparison.(string)
	return ok && c == str.(string), nil
}
