// Package lib_isbase64 ports src/lib/isBase64.js.
package lib_isbase64

import (
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

var base64WithPadding = jsre.New(`^[A-Za-z0-9+/]+={0,2}$`, "")
var base64WithoutPadding = jsre.New(`^[A-Za-z0-9+/]+$`, "")
var base64UrlWithPadding = jsre.New(`^[A-Za-z0-9_-]+={0,2}$`, "")
var base64UrlWithoutPadding = jsre.New(`^[A-Za-z0-9_-]+$`, "")

// IsBase64 ports isBase64(str, options) with urlSafe and padding (padding defaults to !options.urlSafe).
func IsBase64(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	o0 := jsopt.Get(opts, 0)
	o, err := jsopt.Merge(opts, 0, map[string]any{"urlSafe": false, "padding": !jsopt.Truthy(jsopt.Prop(o0, "urlSafe"))})
	if err != nil {
		return false, err
	}
	if s == "" {
		return true, nil
	}
	padding := jsopt.Truthy(o["padding"])
	if padding && jsval.Len(s)%4 != 0 {
		return false, nil
	}
	var re *jsre.Re
	switch {
	case jsopt.Truthy(o["urlSafe"]) && padding:
		re = base64UrlWithPadding
	case jsopt.Truthy(o["urlSafe"]):
		re = base64UrlWithoutPadding
	case padding:
		re = base64WithPadding
	default:
		re = base64WithoutPadding
	}
	return re.Test(s), nil
}
