// Package lib_istime ports src/lib/isTime.js.
package lib_istime

import (
	"validator/jserr"
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
)

var formats = map[string]map[string]*jsre.Re{
	"hour24": {
		"default":             jsre.New(`^([01]?[0-9]|2[0-3]):([0-5][0-9])$`, ""),
		"withSeconds":         jsre.New(`^([01]?[0-9]|2[0-3]):([0-5][0-9]):([0-5][0-9])$`, ""),
		"withOptionalSeconds": jsre.New(`^([01]?[0-9]|2[0-3]):([0-5][0-9])(?::([0-5][0-9]))?$`, ""),
	},
	"hour12": {
		"default":             jsre.New(`^(0?[1-9]|1[0-2]):([0-5][0-9]) (A|P)M$`, ""),
		"withSeconds":         jsre.New(`^(0?[1-9]|1[0-2]):([0-5][0-9]):([0-5][0-9]) (A|P)M$`, ""),
		"withOptionalSeconds": jsre.New(`^(0?[1-9]|1[0-2]):([0-5][0-9])(?::([0-5][0-9]))? (A|P)M$`, ""),
	},
}

// IsTime ports isTime(input, options) with merge(options, { hourFormat: 'hour24', mode: 'default' }).
// An unknown hourFormat or mode raises TypeError (reading a property of undefined).
func IsTime(input any, opts ...any) (bool, error) {
	o, err := jsopt.Merge(opts, 0, map[string]any{"hourFormat": "hour24", "mode": "default"})
	if err != nil {
		return false, err
	}
	s, ok := input.(string)
	if !ok {
		return false, nil
	}
	byMode, ok := formats[jsval.ToString(o["hourFormat"])]
	if !ok {
		return false, jserr.TypeError{Msg: "Cannot read properties of undefined"}
	}
	re, ok := byMode[jsval.ToString(o["mode"])]
	if !ok {
		return false, jserr.TypeError{Msg: "Cannot read properties of undefined (reading 'test')"}
	}
	return re.Test(s), nil
}
