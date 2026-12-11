// Package lib_escape ports src/lib/escape.js.
package lib_escape

import (
	"strings"

	"validator/lib_util_assertString"
)

// Escape replaces HTML-significant characters with entities, one replacement after another.
func Escape(str any) (string, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return "", err
	}
	s := str.(string)
	for _, r := range [][2]string{
		{"&", "&amp;"}, {`"`, "&quot;"}, {"'", "&#x27;"}, {"<", "&lt;"}, {">", "&gt;"},
		{"/", "&#x2F;"}, {`\`, "&#x5C;"}, {"`", "&#96;"},
	} {
		s = strings.ReplaceAll(s, r[0], r[1])
	}
	return s, nil
}
