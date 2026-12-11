// Package lib_isip ports src/lib/isIP.js.
package lib_isip

import (
	"validator/jserr"
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

const ipv4Segment = `(?:[0-9]|[1-9][0-9]|1[0-9][0-9]|2[0-4][0-9]|25[0-5])`
const ipv4Address = `(` + ipv4Segment + `[.]){3}` + ipv4Segment
const ipv6Segment = `(?:[0-9a-fA-F]{1,4})`

var ipv4AddressRegExp = jsre.New(`^`+ipv4Address+`$`, "")

var ipv6AddressRegExp = jsre.New(`^(`+
	`(?:`+ipv6Segment+`:){7}(?:`+ipv6Segment+`|:)|`+
	`(?:`+ipv6Segment+`:){6}(?:`+ipv4Address+`|:`+ipv6Segment+`|:)|`+
	`(?:`+ipv6Segment+`:){5}(?::`+ipv4Address+`|(:`+ipv6Segment+`){1,2}|:)|`+
	`(?:`+ipv6Segment+`:){4}(?:(:`+ipv6Segment+`){0,1}:`+ipv4Address+`|(:`+ipv6Segment+`){1,3}|:)|`+
	`(?:`+ipv6Segment+`:){3}(?:(:`+ipv6Segment+`){0,2}:`+ipv4Address+`|(:`+ipv6Segment+`){1,4}|:)|`+
	`(?:`+ipv6Segment+`:){2}(?:(:`+ipv6Segment+`){0,3}:`+ipv4Address+`|(:`+ipv6Segment+`){1,5}|:)|`+
	`(?:`+ipv6Segment+`:){1}(?:(:`+ipv6Segment+`){0,4}:`+ipv4Address+`|(:`+ipv6Segment+`){1,6}|:)|`+
	`(?::((?::`+ipv6Segment+`){0,5}:`+ipv4Address+`|(?::`+ipv6Segment+`){1,7}|:))`+
	`)(%[0-9a-zA-Z.]{1,})?$`, "")

// IsIP ports isIP(ipAddress, options = {}): options is an object with version, or the version itself (4 or 6).
func IsIP(ipAddress any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(ipAddress); err != nil {
		return false, err
	}
	s := ipAddress.(string)
	var options any = map[string]any{}
	if len(opts) > 0 {
		options = opts[0]
	}
	var version any
	if jsopt.IsObject(options) {
		if options == nil {
			return false, jserr.TypeError{Msg: "Cannot read properties of null (reading 'version')"}
		}
		version = jsopt.Prop(options, "version")
	} else {
		version = options
	}
	if !jsopt.Truthy(version) {
		if ok, err := IsIP(s, map[string]any{"version": float64(4)}); ok || err != nil {
			return ok, err
		}
		return IsIP(s, map[string]any{"version": float64(6)})
	}
	switch jsval.ToString(version) {
	case "4":
		return ipv4AddressRegExp.Test(s), nil
	case "6":
		return ipv6AddressRegExp.Test(s), nil
	}
	return false, nil
}
