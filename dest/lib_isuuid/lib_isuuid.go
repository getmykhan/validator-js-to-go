// Package lib_isuuid ports src/lib/isUUID.js.
package lib_isuuid

import (
	"strconv"

	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

func v(n string) *jsre.Re {
	return jsre.New(`^[0-9A-F]{8}-[0-9A-F]{4}-`+n+`[0-9A-F]{3}-[89AB][0-9A-F]{3}-[0-9A-F]{12}$`, "i")
}

var uuid = map[string]*jsre.Re{
	"nil":   jsre.New(`^00000000-0000-0000-0000-000000000000$`, "i"),
	"max":   jsre.New(`^ffffffff-ffff-ffff-ffff-ffffffffffff$`, "i"),
	"loose": jsre.New(`^[0-9A-F]{8}-[0-9A-F]{4}-[0-9A-F]{4}-[0-9A-F]{4}-[0-9A-F]{12}$`, "i"),
	"all":   jsre.New(`^(?:[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}|00000000-0000-0000-0000-000000000000|ffffffff-ffff-ffff-ffff-ffffffffffff)$`, "i"),
}

func init() {
	for i := 1; i <= 8; i++ {
		uuid[strconv.Itoa(i)] = v(strconv.Itoa(i))
	}
}

// IsUUID reports whether str is a UUID of the given version ("all" when version is undefined or null).
func IsUUID(str any, version ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	key := "all"
	if len(version) > 0 && version[0] != nil {
		key = jsval.ToString(version[0])
	}
	re, ok := uuid[key]
	return ok && re.Test(str.(string)), nil
}
