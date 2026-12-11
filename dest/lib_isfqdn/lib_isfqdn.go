// Package lib_isfqdn ports src/lib/isFQDN.js.
package lib_isfqdn

import (
	"strings"

	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

var defaults = map[string]any{
	"require_tld":        true,
	"allow_underscores":  false,
	"allow_trailing_dot": false,
	"allow_numeric_tld":  false,
	"allow_wildcard":     false,
	"ignore_max_length":  false,
}

var tldRe = jsre.New(`^([a-z¡-¨ª-퟿豈-﷏ﷰ-￯]{2,}|xn[a-z0-9-]{2,})$`, "i")
var spaceRe = jsre.New(`\s`, "")
var digitsRe = jsre.New(`^\d+$`, "")
var partRe = jsre.New(`^[a-z_¡-￿0-9-]+$`, "i")
var fullWidthRe = jsre.New(`[！-～]`, "")
var hyphenEdge = jsre.New(`^-|-$`, "")

// IsFQDN ports isFQDN(str, options) with merge(options, defaults).
func IsFQDN(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	o, err := jsopt.Merge(opts, 0, defaults)
	if err != nil {
		return false, err
	}
	if jsopt.Truthy(o["allow_trailing_dot"]) && strings.HasSuffix(s, ".") {
		s = s[:len(s)-1]
	}
	if o["allow_wildcard"] == true && strings.HasPrefix(s, "*.") {
		s = s[2:]
	}
	parts := strings.Split(s, ".")
	tld := parts[len(parts)-1]
	if jsopt.Truthy(o["require_tld"]) {
		if len(parts) < 2 {
			return false, nil
		}
		if !jsopt.Truthy(o["allow_numeric_tld"]) && !tldRe.Test(tld) {
			return false, nil
		}
		if spaceRe.Test(tld) {
			return false, nil
		}
	}
	if !jsopt.Truthy(o["allow_numeric_tld"]) && digitsRe.Test(tld) {
		return false, nil
	}
	for _, part := range parts {
		if jsval.Len(part) > 63 && !jsopt.Truthy(o["ignore_max_length"]) {
			return false, nil
		}
		if !partRe.Test(part) || fullWidthRe.Test(part) || hyphenEdge.Test(part) {
			return false, nil
		}
		if !jsopt.Truthy(o["allow_underscores"]) && strings.Contains(part, "_") {
			return false, nil
		}
	}
	return true, nil
}
