// Package lib_isurl ports src/lib/isURL.js.
package lib_isurl

import (
	"strconv"
	"strings"

	"validator/jserr"
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_isfqdn"
	"validator/lib_isip"
	"validator/lib_util_assertString"
	"validator/lib_util_checkHost"
)

var defaults = map[string]any{
	"protocols":                    []any{"http", "https", "ftp"},
	"require_tld":                  true,
	"require_protocol":             false,
	"require_host":                 true,
	"require_port":                 false,
	"require_valid_protocol":       true,
	"allow_underscores":            false,
	"allow_trailing_dot":           false,
	"allow_protocol_relative_urls": false,
	"allow_fragments":              true,
	"allow_query_components":       true,
	"validate_length":              true,
	"max_allowed_length":           float64(2084),
}

var wrappedIPv6 = jsre.New(`^\[([^\]]+)\](?::([0-9]+))?$`, "")
var badChars = jsre.New(`[\s<>]`, "")
var protocolRe = jsre.New(`^([a-z][a-z0-9+\-.]*):`, "i")
var validAuth = jsre.New(`^[a-zA-Z0-9\-_.%:]*$`, "")
var encodedContent = jsre.New(`%[0-9a-fA-F]{2}`, "")
var digits = jsre.New(`^[0-9]+$`, "")

// indexOfIn is `list.indexOf(item) === -1` negated, for whatever type options.protocols is.
func indexOfIn(list any, item string) (bool, error) {
	switch l := list.(type) {
	case []any:
		for _, x := range l {
			if s, ok := x.(string); ok && s == item {
				return true, nil
			}
		}
		return false, nil
	case string:
		return strings.Contains(l, item), nil
	}
	return false, jserr.TypeError{Msg: "options.protocols.indexOf is not a function"}
}

// IsURL ports isURL(url, options) with merge(options, defaults).
func IsURL(urlArg any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(urlArg); err != nil {
		return false, err
	}
	url := urlArg.(string)
	if url == "" || badChars.Test(url) {
		return false, nil
	}
	if strings.HasPrefix(url, "mailto:") {
		return false, nil
	}
	o, err := jsopt.Merge(opts, 0, defaults)
	if err != nil {
		return false, err
	}
	if jsopt.Truthy(o["validate_length"]) && float64(jsval.Len(url)) > jsval.ToNumber(o["max_allowed_length"]) {
		return false, nil
	}
	if !jsopt.Truthy(o["allow_fragments"]) && strings.Contains(url, "#") {
		return false, nil
	}
	if !jsopt.Truthy(o["allow_query_components"]) && (strings.Contains(url, "?") || strings.Contains(url, "&")) {
		return false, nil
	}

	url = strings.Split(url, "#")[0]
	url = strings.Split(url, "?")[0]

	hadExplicitProtocol := false
	// cleanUp returns the url after the protocol, or ok=false when the protocol is not allowed.
	cleanUp := func(match *jsre.Match) (string, bool, error) {
		hadExplicitProtocol = true
		protocol := jsval.ToLower(match.Groups[1])
		if jsopt.Truthy(o["require_valid_protocol"]) {
			found, err := indexOfIn(o["protocols"], protocol)
			if err != nil {
				return "", false, err
			}
			if !found {
				return "", false, nil
			}
		}
		return jsre.FromUnits(jsre.Units(url)[len(jsre.Units(match.Groups[0])):]), true, nil
	}

	if m := protocolRe.Exec(url); m != nil {
		afterColon := jsre.FromUnits(jsre.Units(url)[len(jsre.Units(m.Groups[0])):])
		au := jsre.Units(afterColon)
		startsWithSlashes := len(au) >= 2 && jsre.FromUnits(au[:2]) == "//"
		switch {
		case startsWithSlashes:
			u, ok, err := cleanUp(m)
			if err != nil || !ok {
				return false, err
			}
			url = u
		default:
			beforeSlash := afterColon
			if i := strings.Index(afterColon, "/"); i != -1 {
				beforeSlash = afterColon[:i]
			}
			if at := strings.Index(beforeSlash, "@"); at != -1 {
				if validAuth.Test(beforeSlash[:at]) && !encodedContent.Test(beforeSlash[:at]) {
					if jsopt.Truthy(o["require_protocol"]) {
						return false, nil
					}
				} else {
					u, ok, err := cleanUp(m)
					if err != nil || !ok {
						return false, err
					}
					url = u
				}
			} else if afterColon != "" && afterColon[0] >= '0' && afterColon[0] <= '9' {
				// hostname:port, not a protocol
				if jsopt.Truthy(o["require_protocol"]) {
					return false, nil
				}
			} else {
				u, ok, err := cleanUp(m)
				if err != nil || !ok {
					return false, err
				}
				url = u
			}
		}
	} else if jsopt.Truthy(o["require_protocol"]) {
		return false, nil
	}

	if strings.HasPrefix(url, "//") {
		if !hadExplicitProtocol && !jsopt.Truthy(o["allow_protocol_relative_urls"]) {
			return false, nil
		}
		url = url[2:]
	}
	if url == "" {
		return false, nil
	}

	url = strings.Split(url, "/")[0]
	if url == "" && !jsopt.Truthy(o["require_host"]) {
		return true, nil
	}

	split := strings.Split(url, "@")
	if len(split) > 1 {
		if jsopt.Truthy(o["disallow_auth"]) || split[0] == "" {
			return false, nil
		}
		auth := split[0]
		split = split[1:]
		if strings.Contains(auth, ":") && len(strings.Split(auth, ":")) > 2 {
			return false, nil
		}
		ap := strings.Split(auth, ":")
		if ap[0] == "" && len(ap) > 1 && ap[1] == "" {
			return false, nil
		}
	}
	hostname := strings.Join(split, "@")

	var host, ipv6 string
	portStr, hasPort := "", false
	if m := wrappedIPv6.Exec(hostname); m != nil {
		ipv6 = m.Groups[1]
		if m.Ok[2] && m.Groups[2] != "" {
			portStr, hasPort = m.Groups[2], true
		}
	} else {
		sp := strings.Split(hostname, ":")
		host = sp[0]
		if len(sp) > 1 {
			portStr, hasPort = strings.Join(sp[1:], ":"), true
		}
	}

	if hasPort && len(portStr) > 0 {
		port := jsval.ParseInt(portStr, 10)
		if !digits.Test(portStr) || port <= 0 || port > 65535 {
			return false, nil
		}
		_ = strconv.Itoa
	} else if jsopt.Truthy(o["require_port"]) {
		return false, nil
	}

	if jsopt.Truthy(o["host_whitelist"]) {
		return lib_util_checkHost.CheckHost(host, o["host_whitelist"])
	}
	if host == "" && !jsopt.Truthy(o["require_host"]) {
		return true, nil
	}

	ip, _ := lib_isip.IsIP(host)
	if !ip {
		fq, err := lib_isfqdn.IsFQDN(host, o)
		if err != nil {
			return false, err
		}
		if !fq {
			v6 := false
			if ipv6 != "" {
				v6, _ = lib_isip.IsIP(ipv6, float64(6))
			}
			if !v6 {
				return false, nil
			}
		}
	}

	if host == "" {
		host = ipv6
	}
	if jsopt.Truthy(o["host_blacklist"]) {
		hit, err := lib_util_checkHost.CheckHost(host, o["host_blacklist"])
		return !hit, err
	}
	return true, nil
}
