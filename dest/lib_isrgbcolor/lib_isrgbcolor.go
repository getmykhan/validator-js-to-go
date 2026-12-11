// Package lib_isrgbcolor ports src/lib/isRgbColor.js.
package lib_isrgbcolor

import (
	"strings"

	"validator/jserr"
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

var rgbColor = jsre.New(`^rgb\((([0-9]|[1-9][0-9]|1[0-9][0-9]|2[0-4][0-9]|25[0-5]),){2}([0-9]|[1-9][0-9]|1[0-9][0-9]|2[0-4][0-9]|25[0-5])\)$`, "")
var rgbaColor = jsre.New(`^rgba\((([0-9]|[1-9][0-9]|1[0-9][0-9]|2[0-4][0-9]|25[0-5]),){3}(0?\.\d\d?|1(\.0)?|0(\.0)?)\)$`, "")
var rgbColorPercent = jsre.New(`^rgb\((([0-9]%|[1-9][0-9]%|100%),){2}([0-9]%|[1-9][0-9]%|100%)\)$`, "")
var rgbaColorPercent = jsre.New(`^rgba\((([0-9]%|[1-9][0-9]%|100%),){3}(0?\.\d\d?|1(\.0)?|0(\.0)?)\)$`, "")
var startsWithRgb = jsre.New(`^rgba?`, "")

// IsRgbColor ports isRgbColor(str, options) and the legacy isRgbColor(str, includePercentValues).
func IsRgbColor(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	allowSpaces := false
	includePercent := true
	o := jsopt.Get(opts, 0)
	if !jsopt.IsObject(o) {
		if len(opts) >= 1 {
			includePercent = jsopt.Truthy(o)
		}
	} else {
		if o == nil {
			return false, jserr.TypeError{Msg: "Cannot read properties of null (reading 'allowSpaces')"}
		}
		if v := jsopt.Prop(o, "allowSpaces"); v != jsval.Undef {
			allowSpaces = jsopt.Truthy(v)
		}
		if v := jsopt.Prop(o, "includePercentValues"); v != jsval.Undef {
			includePercent = jsopt.Truthy(v)
		}
	}
	if allowSpaces {
		if !startsWithRgb.Test(s) {
			return false, nil
		}
		s = strings.Map(func(r rune) rune {
			if jsval.IsSpace(r) {
				return -1
			}
			return r
		}, s)
	}
	if !includePercent {
		return rgbColor.Test(s) || rgbaColor.Test(s), nil
	}
	return rgbColor.Test(s) || rgbaColor.Test(s) || rgbColorPercent.Test(s) || rgbaColorPercent.Test(s), nil
}
