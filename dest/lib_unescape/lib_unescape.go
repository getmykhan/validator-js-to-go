// Package lib_unescape ports src/lib/unescape.js.
package lib_unescape

import (
	"strings"

	"validator/lib_util_assertString"
)

// Unescape reverses Escape; &amp; goes last so intermediate text is not decoded twice.
func Unescape(str any) (string, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return "", err
	}
	s := str.(string)
	for _, r := range [][2]string{
		{"&quot;", `"`}, {"&#x27;", "'"}, {"&lt;", "<"}, {"&gt;", ">"},
		{"&#x2F;", "/"}, {"&#x5C;", `\`}, {"&#96;", "`"}, {"&amp;", "&"},
	} {
		s = strings.ReplaceAll(s, r[0], r[1])
	}
	return s, nil
}
