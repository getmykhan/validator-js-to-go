// Package lib_isbefore ports src/lib/isBefore.js.
package lib_isbefore

import "validator/lib_isafter"

// IsBefore reports whether date is earlier than the comparison date.
func IsBefore(date any, opts ...any) (bool, error) {
	original, comparison, err := lib_isafter.Dates(date, opts)
	if err != nil {
		return false, err
	}
	return original != nil && comparison != nil && original.Before(*comparison), nil
}
