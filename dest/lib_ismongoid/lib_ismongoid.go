// Package lib_ismongoid ports src/lib/isMongoId.js.
package lib_ismongoid

import (
	"validator/lib_ishexadecimal"
	"validator/lib_util_assertString"
)

// IsMongoId reports whether str is 24 hexadecimal characters.
func IsMongoId(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	hex, err := lib_ishexadecimal.IsHexadecimal(str)
	return hex && len(str.(string)) == 24, err
}
