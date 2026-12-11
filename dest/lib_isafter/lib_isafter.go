// Package lib_isafter ports src/lib/isAfter.js.
package lib_isafter

import (
	"time"

	"validator/jserr"
	"validator/jsopt"
	"validator/lib_todate"
)

// Dates returns the parsed date and comparison date of isAfter/isBefore(date, options): options is a
// comparison date string or an object with comparisonDate; a falsy comparison date means now.
func Dates(date any, opts []any) (original, comparison *time.Time, err error) {
	o := jsopt.Get(opts, 0)
	cd := o
	if jsopt.IsObject(o) {
		if o == nil {
			return nil, nil, jserr.TypeError{Msg: "Cannot read properties of null (reading 'comparisonDate')"}
		}
		cd = jsopt.Prop(o, "comparisonDate")
	}
	if jsopt.Truthy(cd) {
		comparison, err = lib_todate.ToDate(cd)
	} else {
		now := time.Now().Truncate(time.Second).UTC() // Date().toString() has second precision
		comparison = &now
	}
	if err != nil {
		return nil, nil, err
	}
	original, err = lib_todate.ToDate(date)
	return original, comparison, err
}

// IsAfter reports whether date is later than the comparison date.
func IsAfter(date any, opts ...any) (bool, error) {
	original, comparison, err := Dates(date, opts)
	if err != nil {
		return false, err
	}
	return original != nil && comparison != nil && original.After(*comparison), nil
}
