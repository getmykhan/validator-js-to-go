// Package lib_whitelist ports src/lib/whitelist.js.
package lib_whitelist

import (
	"validator/jsre"
	"validator/lib_blacklist"
	"validator/lib_util_assertString"
)

// Whitelist removes every run of characters not listed in chars: str.replace(new RegExp(`[^${chars}]+`, 'g'), ”).
func Whitelist(str any, chars ...any) (string, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return "", err
	}
	re, err := jsre.Compile("[^"+lib_blacklist.CharClass(chars)+"]+", "g")
	if err != nil {
		return "", err
	}
	return re.ReplaceAll(str.(string), ""), nil
}
