// Package lib_rtrim ports src/lib/rtrim.js.
package lib_rtrim

import (
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_ltrim"
	"validator/lib_util_assertString"
)

// Rtrim removes trailing whitespace, or trailing characters listed in chars.
func Rtrim(str any, chars ...any) (string, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return "", err
	}
	s := str.(string)
	if len(chars) == 0 || !jsopt.Truthy(chars[0]) {
		return jsval.TrimRight(s), nil
	}
	esc, err := lib_ltrim.EscapeChars(chars[0])
	if err != nil {
		return "", err
	}
	re, err := jsre.Compile("["+esc+"]+$", "g")
	if err != nil {
		return "", err
	}
	return re.ReplaceAll(s, ""), nil
}
