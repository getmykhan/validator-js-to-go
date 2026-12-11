// Package lib_util_includesString ports src/lib/util/includesString.js.
package lib_util_includesString

import (
	"strings"

	"validator/jserr"
	"validator/lib_util_includesArray"
	"validator/jsval"
)

// Includes is `str.indexOf(val) !== -1`. str must be a string or array; val is stringified for a string str.
func Includes(str any, val any) (bool, error) {
	switch s := str.(type) {
	case string:
		return strings.Contains(s, jsval.ToString(val)), nil
	case []any:
		for _, x := range s {
			if lib_util_includesArray.StrictEqual(val, x) {
				return true, nil
			}
		}
		return false, nil
	}
	return false, jserr.TypeError{Msg: "str.indexOf is not a function"}
}
