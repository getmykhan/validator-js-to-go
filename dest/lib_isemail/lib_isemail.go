// Package lib_isemail ports src/lib/isEmail.js.
package lib_isemail

import (
	"strings"

	"validator/jserr"
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_isbytelength"
	"validator/lib_isfqdn"
	"validator/lib_isip"
	"validator/lib_util_assertString"
	"validator/lib_util_checkHost"
)

var defaults = map[string]any{
	"allow_display_name":    false,
	"allow_underscores":     false,
	"require_display_name":  false,
	"allow_utf8_local_part": true,
	"require_tld":           true,
	"blacklisted_chars":     "",
	"ignore_max_length":     false,
	"host_blacklist":        []any{},
	"host_whitelist":        []any{},
}

const tick = "`"

var splitNameAddress = jsre.New(`^([^\x00-\x1F\x7F-\x9F\cX]+)<`, "i")
var emailUserPart = jsre.New(`^[a-z\d!#\$%&'\*\+\-\/=\?\^_`+tick+`{\|}~]+$`, "i")
var gmailUserPart = jsre.New(`^[a-z\d]+$`, "")
var quotedEmailUser = jsre.New(`^([\s\x01-\x08\x0b\x0c\x0e-\x1f\x7f\x21\x23-\x5b\x5d-\x7e]|(\\[\x01-\x09\x0b\x0c\x0d-\x7f]))*$`, "i")
var emailUserUtf8Part = jsre.New(`^[a-z\d!#\$%&'\*\+\-\/=\?\^_`+tick+`{\|}~¡-퟿豈-﷏ﷰ-￯]+$`, "i")
var quotedEmailUserUtf8 = jsre.New(`^([\s\x01-\x08\x0b\x0c\x0e-\x1f\x7f\x21\x23-\x5b\x5d-\x7e -퟿豈-﷏ﷰ-￯]|(\\[\x01-\x09\x0b\x0c\x0d-\x7f -퟿豈-﷏ﷰ-￯]))*$`, "i")

const defaultMaxEmailLength = 254

var quotedName = jsre.New(`^"(.+)"$`, "")
var illegalName = jsre.New(`[\.";<>]`, "")
var angleEdges = jsre.New(`(^<|>$)`, "")

func validateDisplayName(name string) bool {
	without := quotedName.ReplaceFunc(name, func(g []string) string { return g[1] })
	if jsval.Trim(without) == "" {
		return false
	}
	if illegalName.Test(without) {
		if without == name {
			return false
		}
		if len(strings.Split(without, `"`)) != len(strings.Split(without, `\"`)) {
			return false
		}
	}
	return true
}

// listLen is `value.length` as a number: NaN when the value has no length.
func listLen(v any) float64 {
	switch t := v.(type) {
	case []any:
		return float64(len(t))
	case string:
		return float64(jsval.Len(t))
	}
	return -1
}

// IsEmail ports isEmail(str, options) with merge(options, defaults).
func IsEmail(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	o, err := jsopt.Merge(opts, 0, defaults)
	if err != nil {
		return false, err
	}
	if jsopt.Truthy(o["require_display_name"]) || jsopt.Truthy(o["allow_display_name"]) {
		if m := splitNameAddress.Exec(s); m != nil {
			name := m.Groups[1]
			s = angleEdges.ReplaceAll(strings.Replace(s, name, "", 1), "")
			if strings.HasSuffix(name, " ") {
				name = name[:len(name)-1]
			}
			if !validateDisplayName(name) {
				return false, nil
			}
		} else if jsopt.Truthy(o["require_display_name"]) {
			return false, nil
		}
	}
	if !jsopt.Truthy(o["ignore_max_length"]) && jsval.Len(s) > defaultMaxEmailLength {
		return false, nil
	}

	parts := strings.Split(s, "@")
	domain := parts[len(parts)-1]
	parts = parts[:len(parts)-1]
	lowerDomain := jsval.ToLower(domain)

	if o["host_blacklist"] == nil {
		return false, jserr.TypeError{Msg: "Cannot read properties of null (reading 'length')"}
	}
	if listLen(o["host_blacklist"]) > 0 {
		if hit, err := lib_util_checkHost.CheckHost(lowerDomain, o["host_blacklist"]); err != nil || hit {
			return false, err
		}
	}
	if o["host_whitelist"] == nil {
		return false, jserr.TypeError{Msg: "Cannot read properties of null (reading 'length')"}
	}
	if listLen(o["host_whitelist"]) > 0 {
		if hit, err := lib_util_checkHost.CheckHost(lowerDomain, o["host_whitelist"]); err != nil || !hit {
			return false, err
		}
	}

	user := strings.Join(parts, "@")

	if jsopt.Truthy(o["domain_specific_validation"]) && (lowerDomain == "gmail.com" || lowerDomain == "googlemail.com") {
		user = jsval.ToLower(user)
		username := strings.Split(user, "+")[0]
		ok, err := lib_isbytelength.IsByteLength(strings.ReplaceAll(username, ".", ""), map[string]any{"min": float64(6), "max": float64(30)})
		if err != nil || !ok {
			return false, err
		}
		for _, p := range strings.Split(username, ".") {
			if !gmailUserPart.Test(p) {
				return false, nil
			}
		}
	}

	if o["ignore_max_length"] == false {
		a, _ := lib_isbytelength.IsByteLength(user, map[string]any{"max": float64(64)})
		b, _ := lib_isbytelength.IsByteLength(domain, map[string]any{"max": float64(254)})
		if !a || !b {
			return false, nil
		}
	}

	okDomain, err := lib_isfqdn.IsFQDN(domain, map[string]any{
		"require_tld":       o["require_tld"],
		"ignore_max_length": o["ignore_max_length"],
		"allow_underscores": o["allow_underscores"],
	})
	if err != nil {
		return false, err
	}
	if !okDomain {
		if !jsopt.Truthy(o["allow_ip_domain"]) {
			return false, nil
		}
		if ip, _ := lib_isip.IsIP(domain); !ip {
			if !strings.HasPrefix(domain, "[") || !strings.HasSuffix(domain, "]") {
				return false, nil
			}
			inner := jsre.Units(domain)
			inner = inner[1 : len(inner)-1]
			if len(inner) == 0 {
				return false, nil
			}
			if ip, _ := lib_isip.IsIP(jsre.FromUnits(inner)); !ip {
				return false, nil
			}
		}
	}

	if bc := o["blacklisted_chars"]; jsopt.Truthy(bc) {
		re, err := jsre.Compile("["+jsval.ToString(bc)+"]+", "g")
		if err != nil {
			return false, err
		}
		if re.Exec(user) != nil {
			return false, nil
		}
	}

	units := jsre.Units(user)
	if len(units) > 0 && units[0] == '"' && units[len(units)-1] == '"' {
		inner := ""
		if len(units) > 1 {
			inner = jsre.FromUnits(units[1 : len(units)-1])
		}
		if jsopt.Truthy(o["allow_utf8_local_part"]) {
			return quotedEmailUserUtf8.Test(inner), nil
		}
		return quotedEmailUser.Test(inner), nil
	}

	pattern := emailUserPart
	if jsopt.Truthy(o["allow_utf8_local_part"]) {
		pattern = emailUserUtf8Part
	}
	for _, p := range strings.Split(user, ".") {
		if !pattern.Test(p) {
			return false, nil
		}
	}
	return true, nil
}
