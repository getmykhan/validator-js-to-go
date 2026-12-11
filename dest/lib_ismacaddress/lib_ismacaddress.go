// Package lib_ismacaddress ports src/lib/isMACAddress.js.
package lib_ismacaddress

import (
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

var macAddress48 = jsre.New(`^(?:[0-9a-fA-F]{2}([-:\s]))([0-9a-fA-F]{2}\1){4}([0-9a-fA-F]{2})$`, "")
var macAddress48NoSeparators = jsre.New(`^([0-9a-fA-F]){12}$`, "")
var macAddress48WithDots = jsre.New(`^([0-9a-fA-F]{4}\.){2}([0-9a-fA-F]{4})$`, "")
var macAddress64 = jsre.New(`^(?:[0-9a-fA-F]{2}([-:\s]))([0-9a-fA-F]{2}\1){6}([0-9a-fA-F]{2})$`, "")
var macAddress64NoSeparators = jsre.New(`^([0-9a-fA-F]){16}$`, "")
var macAddress64WithDots = jsre.New(`^([0-9a-fA-F]{4}\.){3}([0-9a-fA-F]{4})$`, "")

// IsMACAddress ports isMACAddress(str, options) with eui, no_colons and no_separators.
func IsMACAddress(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	o := jsopt.Get(opts, 0)
	eui := ""
	if e := jsopt.Prop(o, "eui"); jsopt.Truthy(e) {
		eui = jsval.ToString(e)
	}
	if jsopt.Truthy(jsopt.Prop(o, "no_colons")) || jsopt.Truthy(jsopt.Prop(o, "no_separators")) {
		switch eui {
		case "48":
			return macAddress48NoSeparators.Test(s), nil
		case "64":
			return macAddress64NoSeparators.Test(s), nil
		}
		return macAddress48NoSeparators.Test(s) || macAddress64NoSeparators.Test(s), nil
	}
	switch eui {
	case "48":
		return macAddress48.Test(s) || macAddress48WithDots.Test(s), nil
	case "64":
		return macAddress64.Test(s) || macAddress64WithDots.Test(s), nil
	}
	return macAddress48.Test(s) || macAddress48WithDots.Test(s) || macAddress64.Test(s) || macAddress64WithDots.Test(s), nil
}
