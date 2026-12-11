// Package lib_isdecimal ports src/lib/isDecimal.js.
package lib_isdecimal

import (
	"strings"

	"validator/jserr"
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_alpha"
	"validator/lib_util_assertString"
)

// IsDecimal ports isDecimal(str, options) with merge(options, { force_decimal: false, decimal_digits: '1,', locale: 'en-US' }).
func IsDecimal(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	o, err := jsopt.Merge(opts, 0, map[string]any{"force_decimal": false, "decimal_digits": "1,", "locale": "en-US"})
	if err != nil {
		return false, err
	}
	locale := jsval.ToString(o["locale"])
	sep, ok := lib_alpha.Decimal[locale]
	if !ok {
		return false, jserr.Error{Msg: "Invalid locale '" + locale + "'"}
	}
	switch strings.ReplaceAll(s, " ", "") {
	case "", "-", "+":
		return false, nil
	}
	opt := "?"
	if jsopt.Truthy(o["force_decimal"]) {
		opt = ""
	}
	re, err := jsre.Compile(`^[-+]?([0-9]+)?(\`+sep+`[0-9]{`+jsval.ToString(o["decimal_digits"])+`})`+opt+`$`, "")
	if err != nil {
		return false, err
	}
	return re.Test(s), nil
}
