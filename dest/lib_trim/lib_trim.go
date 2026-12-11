// Package lib_trim ports src/lib/trim.js.
package lib_trim

import (
	"validator/lib_ltrim"
	"validator/lib_rtrim"
)

// Trim is rtrim(ltrim(str, chars), chars).
func Trim(str any, chars ...any) (string, error) {
	l, err := lib_ltrim.Ltrim(str, chars...)
	if err != nil {
		return "", err
	}
	return lib_rtrim.Rtrim(l, chars...)
}
