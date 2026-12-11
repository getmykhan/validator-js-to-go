// Package lib_util_toString ports src/lib/util/toString.js.
package lib_util_toString

import (
	"math"

	"validator/jsval"
)

// ToString coerces a JSON-shaped value to a string: null becomes "", objects and arrays use
// their toString, and a NaN-like value with no length becomes "".
func ToString(input any) string {
	switch t := input.(type) {
	case nil:
		return ""
	case float64:
		if math.IsNaN(t) {
			return ""
		}
	case []any, map[string]any:
		return jsval.ToString(t)
	}
	return jsval.ToString(input)
}
