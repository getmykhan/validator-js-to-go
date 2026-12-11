// Package lib_isalpha ports src/lib/isAlpha.js.
package lib_isalpha

import (
	"strings"

	"validator/jserr"
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_alpha"
	"validator/lib_util_assertString"
)

// escapeIgnore is ignore.replace(/[-[\]{}()*+?.,\\^$|#\\s]/g, '\\$&'); the class lists a lone `s` too,
// so an `s` becomes `\s` (whitespace) in the pattern built from it.
func escapeIgnore(ignore string) string {
	var b strings.Builder
	for _, r := range ignore {
		if strings.ContainsRune(`-[]{}()*+?.,\^$|#s`, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Check is the shared body of isAlpha and isAlphanumeric: rest holds locale and options as passed.
func Check(str any, rest []any, table map[string]*jsre.Re) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	var locale any = "en-US"
	if len(rest) > 0 && rest[0] != jsval.Undef {
		locale = rest[0]
	}
	var options any = map[string]any{}
	if len(rest) > 1 {
		options = rest[1]
	}
	if options == nil {
		return false, jserr.TypeError{Msg: "Cannot destructure property 'ignore' of 'options' as it is null."}
	}
	if ignore := jsopt.Prop(options, "ignore"); jsopt.Truthy(ignore) {
		ig, ok := ignore.(string)
		if !ok {
			return false, jserr.Error{Msg: "ignore should be instance of a String or RegExp"}
		}
		re, err := jsre.Compile("["+escapeIgnore(ig)+"]", "g")
		if err != nil {
			return false, err
		}
		s = re.ReplaceAll(s, "")
	}
	key := jsval.ToString(locale)
	re, ok := table[key]
	if !ok {
		return false, jserr.Error{Msg: "Invalid locale '" + key + "'"}
	}
	return re.Test(s), nil
}

// IsAlpha reports whether str is made of letters of the locale (default en-US), after removing the ignore characters.
func IsAlpha(str any, rest ...any) (bool, error) {
	return Check(str, rest, lib_alpha.Alpha)
}
