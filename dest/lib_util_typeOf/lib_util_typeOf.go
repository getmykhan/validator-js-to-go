// Package lib_util_typeOf ports src/lib/util/typeOf.js.
package lib_util_typeOf

// TypeOf is the lowercased Object.prototype.toString tag of a JSON-shaped value.
func TypeOf(input any) string {
	switch input.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64:
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	}
	return "object"
}
