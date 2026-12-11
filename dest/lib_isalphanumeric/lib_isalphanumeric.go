// Package lib_isalphanumeric ports src/lib/isAlphanumeric.js.
package lib_isalphanumeric

import (
	"validator/lib_alpha"
	"validator/lib_isalpha"
)

// IsAlphanumeric reports whether str is made of letters and digits of the locale (default en-US).
func IsAlphanumeric(str any, rest ...any) (bool, error) {
	return lib_isalpha.Check(str, rest, lib_alpha.Alphanumeric)
}
