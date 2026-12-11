// Package lib_util_includesArray ports src/lib/util/includesArray.js.
package lib_util_includesArray

import "validator/jserr"

// Includes reports whether arr holds val under ===. arr must be an array, as JS arr.some needs.
func Includes(arr any, val any) (bool, error) {
	a, ok := arr.([]any)
	if !ok {
		return false, jserr.TypeError{Msg: "arr.some is not a function"}
	}
	for _, x := range a {
		if StrictEqual(val, x) {
			return true, nil
		}
	}
	return false, nil
}

// StrictEqual is JS === on JSON-shaped values (NaN is never equal; arrays and objects compare by identity, so never here).
func StrictEqual(a, b any) bool {
	switch x := a.(type) {
	case nil:
		return b == nil
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	case float64:
		y, ok := b.(float64)
		return ok && x == y
	case string:
		y, ok := b.(string)
		return ok && x == y
	}
	return false
}
