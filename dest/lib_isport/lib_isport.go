// Package lib_isport ports src/lib/isPort.js.
package lib_isport

import "validator/lib_isint"

// IsPort reports whether str is an integer from 0 to 65535 without leading zeroes.
func IsPort(str any) (bool, error) {
	return lib_isint.IsInt(str, map[string]any{"allow_leading_zeroes": false, "min": float64(0), "max": float64(65535)})
}
