// Package lib_blacklist ports src/lib/blacklist.js.
package lib_blacklist

import (
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

// CharClass is the template-literal text of a chars argument: `${chars}` (undefined when not passed).
func CharClass(chars []any) string {
	if len(chars) == 0 {
		return "undefined"
	}
	return jsval.ToString(chars[0])
}

// Blacklist removes every run of characters listed in chars: str.replace(new RegExp(`[${chars}]+`, 'g'), ”).
func Blacklist(str any, chars ...any) (string, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return "", err
	}
	return replaceClass(str.(string), "["+CharClass(chars)+"]+")
}

func replaceClass(s, pattern string) (string, error) {
	re, err := jsre.Compile(pattern, "g")
	if err != nil {
		return "", err
	}
	return re.ReplaceAll(s, ""), nil
}

// BlacklistString is the internal form used by stripLow.
func BlacklistString(s, chars string) (string, error) {
	return replaceClass(s, "["+chars+"]+")
}
