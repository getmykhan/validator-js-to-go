// Package lib_striplow ports src/lib/stripLow.js.
package lib_striplow

import (
	"validator/jsopt"
	"validator/lib_blacklist"
	"validator/lib_util_assertString"
)

// StripLow removes control characters; keepNewLines (truthy) spares \n and \r.
func StripLow(str any, keepNewLines ...any) (string, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return "", err
	}
	chars := `\x00-\x1F\x7F`
	if len(keepNewLines) > 0 && jsopt.Truthy(keepNewLines[0]) {
		chars = `\x00-\x09\x0B\x0C\x0E-\x1F\x7F`
	}
	return lib_blacklist.BlacklistString(str.(string), chars)
}
