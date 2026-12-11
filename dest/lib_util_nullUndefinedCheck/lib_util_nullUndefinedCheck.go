// Package lib_util_nullUndefinedCheck ports src/lib/util/nullUndefinedCheck.js.
package lib_util_nullUndefinedCheck

// IsNullOrUndefined reports whether value is null or undefined (both are nil here).
func IsNullOrUndefined(value any) bool {
	return value == nil
}
