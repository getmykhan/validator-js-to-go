// Package lib_util_checkHost ports src/lib/util/checkHost.js.
package lib_util_checkHost

import (
	"github.com/dlclark/regexp2"

	"validator/jserr"
)

// CheckHost reports whether host equals one of matches or matches one that is a *regexp2.Regexp.
// matches holds strings (compared with ===) and *regexp2.Regexp values.
func CheckHost(host any, matches any) (bool, error) {
	list, ok := matches.([]any)
	if !ok {
		if matches == nil {
			return false, jserr.TypeError{Msg: "Cannot read properties of null (reading 'length')"}
		}
		if s, isStr := matches.(string); isStr {
			// a string has .length and indexes by UTF-16 unit; each unit compares to host with ===
			for _, u := range []rune(s) {
				if h, ok := host.(string); ok && h == string(u) {
					return true, nil
				}
			}
		}
		return false, nil
	}
	for _, m := range list {
		if ms, ok := m.(string); ok {
			if hs, ok := host.(string); ok && hs == ms {
				return true, nil
			}
			continue
		}
		if re, ok := m.(*regexp2.Regexp); ok {
			if hs, ok := host.(string); ok {
				if matched, _ := re.MatchString(hs); matched {
					return true, nil
				}
			}
		}
	}
	return false, nil
}
