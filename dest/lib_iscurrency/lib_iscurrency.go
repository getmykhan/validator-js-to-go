// Package lib_iscurrency ports src/lib/isCurrency.js.
package lib_iscurrency

import (
	"strings"

	"validator/jserr"
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

var defaults = map[string]any{
	"symbol":                          "$",
	"require_symbol":                  false,
	"allow_space_after_symbol":        false,
	"symbol_after_digits":             false,
	"allow_negatives":                 true,
	"parens_for_negatives":            false,
	"negative_sign_before_digits":     false,
	"negative_sign_after_digits":      false,
	"allow_negative_sign_placeholder": false,
	"thousands_separator":             ",",
	"decimal_separator":               ".",
	"allow_decimal":                   true,
	"require_decimal":                 false,
	"digits_after_decimal":            []any{float64(2)},
	"allow_space_after_digits":        false,
}

func isWordChar(r rune) bool {
	return r == '_' || (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

// currencyRegex builds the pattern string exactly as the JS source does.
func currencyRegex(o map[string]any) (*jsre.Re, error) {
	digits, _ := o["digits_after_decimal"].([]any)
	if len(digits) == 0 {
		return nil, jserr.TypeError{Msg: "digits_after_decimal must be a non-empty array"}
	}
	decimalDigits := `\d{` + jsval.ToString(digits[0]) + `}`
	for i, d := range digits {
		if i != 0 {
			decimalDigits += `|\d{` + jsval.ToString(d) + `}`
		}
	}
	sym, ok := o["symbol"].(string)
	if !ok {
		return nil, jserr.TypeError{Msg: "options.symbol.replace is not a function"}
	}
	rs := []rune(sym)
	for i, r := range rs { // replace(/\W/, ...) hits the first non-word character only
		if !isWordChar(r) {
			sym = string(rs[:i]) + `\` + string(r) + string(rs[i+1:])
			break
		}
	}
	opt := func(key string) string {
		if jsopt.Truthy(o[key]) {
			return ""
		}
		return "?"
	}
	symbol := "(" + sym + ")" + opt("require_symbol")
	negative := "-?"
	wholeWithout := `[1-9]\d*`
	wholeWith := `[1-9]\d{0,2}(\` + jsval.ToString(o["thousands_separator"]) + `\d{3})*`
	wholeAmount := "(" + strings.Join([]string{"0", wholeWithout, wholeWith}, "|") + ")?"
	decimalAmount := `(\` + jsval.ToString(o["decimal_separator"]) + "(" + decimalDigits + "))" + opt("require_decimal")
	pattern := wholeAmount
	if jsopt.Truthy(o["allow_decimal"]) || jsopt.Truthy(o["require_decimal"]) {
		pattern += decimalAmount
	}
	if jsopt.Truthy(o["allow_negatives"]) && !jsopt.Truthy(o["parens_for_negatives"]) {
		if jsopt.Truthy(o["negative_sign_after_digits"]) {
			pattern += negative
		} else if jsopt.Truthy(o["negative_sign_before_digits"]) {
			pattern = negative + pattern
		}
	}
	if jsopt.Truthy(o["allow_negative_sign_placeholder"]) {
		pattern = `( (?!\-))?` + pattern
	} else if jsopt.Truthy(o["allow_space_after_symbol"]) {
		pattern = ` ?` + pattern
	} else if jsopt.Truthy(o["allow_space_after_digits"]) {
		pattern += `( (?!$))?`
	}
	if jsopt.Truthy(o["symbol_after_digits"]) {
		pattern += symbol
	} else {
		pattern = symbol + pattern
	}
	if jsopt.Truthy(o["allow_negatives"]) {
		if jsopt.Truthy(o["parens_for_negatives"]) {
			pattern = `(\(` + pattern + `\)|` + pattern + `)`
		} else if !(jsopt.Truthy(o["negative_sign_before_digits"]) || jsopt.Truthy(o["negative_sign_after_digits"])) {
			pattern = negative + pattern
		}
	}
	return jsre.Compile(`^(?!-? )(?=.*\d)`+pattern+`$`, "")
}

// IsCurrency ports isCurrency(str, options) with merge(options, defaults).
func IsCurrency(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	o, err := jsopt.Merge(opts, 0, defaults)
	if err != nil {
		return false, err
	}
	re, err := currencyRegex(o)
	if err != nil {
		return false, err
	}
	return re.Test(str.(string)), nil
}
