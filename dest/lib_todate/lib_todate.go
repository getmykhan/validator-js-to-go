// Package lib_todate ports src/lib/toDate.js.
package lib_todate

import (
	"time"

	"validator/jsval"
	"validator/lib_util_assertString"
)

// ToDate is `new Date(Date.parse(date))`, or nil (JS null) for an unparseable string.
// Only the ES5 ISO format is parsed.
func ToDate(date any) (*time.Time, error) {
	if err := lib_util_assertString.AssertString(date); err != nil {
		return nil, err
	}
	ms, ok := jsval.ParseDate(date.(string))
	if !ok {
		return nil, nil
	}
	t := time.UnixMilli(int64(ms)).UTC()
	return &t, nil
}
