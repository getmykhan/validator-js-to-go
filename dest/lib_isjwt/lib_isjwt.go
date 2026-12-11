// Package lib_isjwt ports src/lib/isJWT.js.
package lib_isjwt

import (
	"strings"

	"validator/lib_isbase64"
	"validator/lib_util_assertString"
)

// IsJWT reports whether str is three dot-separated URL-safe base64 parts.
func IsJWT(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	parts := strings.Split(str.(string), ".")
	if len(parts) != 3 {
		return false, nil
	}
	for _, p := range parts {
		ok, err := lib_isbase64.IsBase64(p, map[string]any{"urlSafe": true})
		if err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}
