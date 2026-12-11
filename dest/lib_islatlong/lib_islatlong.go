// Package lib_islatlong ports src/lib/isLatLong.js.
package lib_islatlong

import (
	"strings"

	"validator/jsopt"
	"validator/jsre"
	"validator/lib_util_assertString"
)

var lat = jsre.New(`^\(?[+-]?(90(\.0+)?|[1-8]?\d(\.\d+)?)$`, "")
var long = jsre.New(`^\s?[+-]?(180(\.0+)?|1[0-7]\d(\.\d+)?|\d{1,2}(\.\d+)?)\)?$`, "")
var latDMS = jsre.New(`^(([1-8]?\d)\D+([1-5]?\d|60)\D+([1-5]?\d|60)(\.\d+)?|90\D+0\D+0)\D+[NSns]?$`, "i")
var longDMS = jsre.New(`^\s*([1-7]?\d{1,2}\D+([1-5]?\d|60)\D+([1-5]?\d|60)(\.\d+)?|180\D+0\D+0)\D+[EWew]?$`, "i")

// IsLatLong ports isLatLong(str, options) with merge(options, { checkDMS: false }).
func IsLatLong(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	o, err := jsopt.Merge(opts, 0, map[string]any{"checkDMS": false})
	if err != nil {
		return false, err
	}
	if !strings.Contains(s, ",") {
		return false, nil
	}
	pair := strings.Split(s, ",")
	if (strings.HasPrefix(pair[0], "(") && !strings.HasSuffix(pair[1], ")")) ||
		(strings.HasSuffix(pair[1], ")") && !strings.HasPrefix(pair[0], "(")) {
		return false, nil
	}
	if jsopt.Truthy(o["checkDMS"]) {
		return latDMS.Test(pair[0]) && longDMS.Test(pair[1]), nil
	}
	return lat.Test(pair[0]) && long.Test(pair[1]), nil
}
