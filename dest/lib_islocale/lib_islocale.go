// Package lib_islocale ports src/lib/isLocale.js (BCP 47 language tags, RFC 5646).
package lib_islocale

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

const (
	extlang    = `([A-Za-z]{3}(-[A-Za-z]{3}){0,2})`
	language   = `(([a-zA-Z]{2,3}(-` + extlang + `)?)|([a-zA-Z]{5,8}))`
	script     = `([A-Za-z]{4})`
	region     = `([A-Za-z]{2}|\d{3})`
	variant    = `([A-Za-z0-9]{5,8}|(\d[A-Z-a-z0-9]{3}))`
	singleton  = `(\d|[A-W]|[Y-Z]|[a-w]|[y-z])`
	extension  = `(` + singleton + `(-[A-Za-z0-9]{2,8})+)`
	privateuse = `(x(-[A-Za-z0-9]{1,8})+)`
	irregular  = `((en-GB-oed)|(i-ami)|(i-bnn)|(i-default)|(i-enochian)|` +
		`(i-hak)|(i-klingon)|(i-lux)|(i-mingo)|(i-navajo)|(i-pwn)|(i-tao)|` +
		`(i-tay)|(i-tsu)|(sgn-BE-FR)|(sgn-BE-NL)|(sgn-CH-DE))`
	regular = `((art-lojban)|(cel-gaulish)|(no-bok)|(no-nyn)|(zh-guoyu)|` +
		`(zh-hakka)|(zh-min)|(zh-min-nan)|(zh-xiang))`
	grandfathered = `(` + irregular + `|` + regular + `)`
	delimiter     = `(-|_)`
	langtag       = language + `(` + delimiter + script + `)?(` + delimiter + region + `)?(` + delimiter + variant + `)*(` + delimiter + extension + `)*(` + delimiter + privateuse + `)?`
)

var languageTagRegex = jsre.New(`(^`+privateuse+`$)|(^`+grandfathered+`$)|(^`+langtag+`$)`, "")

// IsLocale reports whether str is a well-formed language tag.
func IsLocale(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	return languageTagRegex.Test(str.(string)), nil
}
