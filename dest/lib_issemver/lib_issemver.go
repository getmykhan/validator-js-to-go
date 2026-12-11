// Package lib_issemver ports src/lib/isSemVer.js.
package lib_issemver

import (
	"validator/lib_util_assertString"
	"validator/lib_util_multilineRegex"
)

var semanticVersioningRegex = func() func(string) bool {
	re, err := lib_util_multilineRegex.MultilineRegexp([]string{
		`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)`,
		`(?:-((?:0|[1-9]\d*|\d*[a-z-][0-9a-z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-z-][0-9a-z-]*))*))`,
		`?(?:\+([0-9a-z-]+(?:\.[0-9a-z-]+)*))?$`,
	}, "i")
	if err != nil {
		panic(err)
	}
	return func(s string) bool {
		ok, _ := re.MatchString(s)
		return ok
	}
}()

// IsSemVer reports whether str is a semantic version.
func IsSemVer(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	return semanticVersioningRegex(str.(string)), nil
}
