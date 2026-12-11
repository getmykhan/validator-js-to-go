package lib_ishexcolor

import (
	"validator/jsopt"
	"validator/jsre"
	"validator/lib_util_assertString"
)

var re = jsre.New(`^#?([0-9A-F]{3}|[0-9A-F]{4}|[0-9A-F]{6}|[0-9A-F]{8})$`, "i")
var rePrefix = jsre.New(`^#([0-9A-F]{3}|[0-9A-F]{4}|[0-9A-F]{6}|[0-9A-F]{8})$`, "i")

var defaultOptions = map[string]any{"require_hashtag": false}

// IsHexColor ports isHexColor(str, options = { require_hashtag: false }).
func IsHexColor(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	options, err := jsopt.Merge(opts, 0, defaultOptions)
	if err != nil {
		return false, err
	}
	if jsopt.Truthy(options["require_hashtag"]) {
		return rePrefix.Test(str.(string)), nil
	}
	return re.Test(str.(string)), nil
}
