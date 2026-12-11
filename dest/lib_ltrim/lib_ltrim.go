// Package lib_ltrim ports src/lib/ltrim.js.
package lib_ltrim

import (
	"strings"

	"validator/jserr"
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

// EscapeChars is chars.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'): chars must be a string when truthy.
func EscapeChars(chars any) (string, error) {
	c, ok := chars.(string)
	if !ok {
		return "", jserr.TypeError{Msg: "chars.replace is not a function"}
	}
	var b strings.Builder
	for _, r := range c {
		if strings.ContainsRune(".*+?^${}()|[]\\", r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String(), nil
}

// Ltrim removes leading whitespace, or leading characters listed in chars.
func Ltrim(str any, chars ...any) (string, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return "", err
	}
	s := str.(string)
	if len(chars) == 0 || !jsopt.Truthy(chars[0]) {
		return jsval.TrimLeft(s), nil
	}
	esc, err := EscapeChars(chars[0])
	if err != nil {
		return "", err
	}
	re, err := jsre.Compile("^["+esc+"]+", "g")
	if err != nil {
		return "", err
	}
	return re.ReplaceAll(s, ""), nil
}
