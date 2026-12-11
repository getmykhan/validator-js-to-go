// Package lib_isiprange ports src/lib/isIPRange.js.
package lib_isiprange

import (
	"strconv"
	"strings"

	"validator/jsre"
	"validator/jsval"
	"validator/lib_isip"
	"validator/lib_util_assertString"
)

var subnetMaybe = jsre.New(`^\d{1,3}$`, "")

// IsIPRange ports isIPRange(str, version = ”): an IP address, a slash and a subnet length.
func IsIPRange(str any, rest ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	var version any = ""
	if len(rest) > 0 {
		version = rest[0]
	}
	parts := strings.Split(str.(string), "/")
	if len(parts) != 2 || !subnetMaybe.Test(parts[1]) {
		return false, nil
	}
	if len(parts[1]) > 1 && strings.HasPrefix(parts[1], "0") {
		return false, nil
	}
	ok, err := lib_isip.IsIP(parts[0], version)
	if err != nil || !ok {
		return false, err
	}
	expected := 32
	switch jsval.ToString(version) {
	case "4":
	case "6":
		expected = 128
	default:
		if v6, err := lib_isip.IsIP(parts[0], "6"); err != nil {
			return false, err
		} else if v6 {
			expected = 128
		}
	}
	n, _ := strconv.Atoi(parts[1])
	return n <= expected && n >= 0, nil
}
