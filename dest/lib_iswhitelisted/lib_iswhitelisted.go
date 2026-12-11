// Package lib_iswhitelisted ports src/lib/isWhitelisted.js.
package lib_iswhitelisted

import (
	"validator/jserr"
	"validator/jsre"
	"validator/lib_util_assertString"
)

// IsWhitelisted reports whether every UTF-16 unit of str occurs in chars (a string or an array of one-unit strings).
func IsWhitelisted(str any, chars any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	units := jsre.Units(str.(string))
	if len(units) == 0 {
		return true, nil
	}
	switch c := chars.(type) {
	case string:
		set := map[rune]bool{}
		for _, u := range jsre.Units(c) {
			set[u] = true
		}
		for _, u := range units {
			if !set[u] {
				return false, nil
			}
		}
		return true, nil
	case []any:
		for _, u := range units {
			found := false
			for _, x := range c {
				if xs, ok := x.(string); ok && xs == jsre.FromUnits([]rune{u}) {
					found = true
					break
				}
			}
			if !found {
				return false, nil
			}
		}
		return true, nil
	}
	return false, jserr.TypeError{Msg: "chars.indexOf is not a function"}
}
