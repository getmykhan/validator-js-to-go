// Package lib_matches ports src/lib/matches.js.
package lib_matches

import (
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

// Matches is `!!str.match(new RegExp(pattern, modifiers))` for a pattern that arrives as a plain value.
// opts holds modifiers (not passed means undefined).
func Matches(str any, pattern any, modifiers ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	src := "(?:)" // new RegExp(undefined)
	if pattern != nil && pattern != jsval.Undef {
		src = jsval.ToString(pattern)
	} else if pattern == nil {
		src = "null"
	}
	flags := ""
	if len(modifiers) > 0 {
		flags = jsval.ToString(modifiers[0])
	}
	re, err := jsre.Compile(src, flags)
	if err != nil {
		return false, err
	}
	return re.Exec(str.(string)) != nil, nil
}
