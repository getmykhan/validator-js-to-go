package lib_ispassportnumber

import (
	"validator/jserr"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

type entry struct {
	key string
	re  *jsre.Re
}

var patterns = []entry{
	{"AM", jsre.New(`^[A-Z]{2}\d{7}$`, "")},
	{"AR", jsre.New(`^[A-Z]{3}\d{6}$`, "")},
	{"AT", jsre.New(`^[A-Z]\d{7}$`, "")},
	{"AU", jsre.New(`^[A-Z]\d{7}$`, "")},
	{"AZ", jsre.New(`^[A-Z]{1}\d{8}$`, "")},
	{"BE", jsre.New(`^[A-Z]{2}\d{6}$`, "")},
	{"BG", jsre.New(`^\d{9}$`, "")},
	{"BR", jsre.New(`^[A-Z]{2}\d{6}$`, "")},
	{"BY", jsre.New(`^[A-Z]{2}\d{7}$`, "")},
	{"CA", jsre.New(`^[A-Z]{2}\d{6}$|^[A-Z]\d{6}[A-Z]{2}$`, "")},
	{"CH", jsre.New(`^[A-Z]\d{7}$`, "")},
	{"CN", jsre.New(`^G\d{8}$|^E(?![IO])[A-Z0-9]\d{7}$`, "")},
	{"CY", jsre.New(`^[A-Z](\d{6}|\d{8})$`, "")},
	{"CZ", jsre.New(`^\d{8}$`, "")},
	{"DE", jsre.New(`^[CFGHJKLMNPRTVWXYZ0-9]{9}$`, "")},
	{"DK", jsre.New(`^\d{9}$`, "")},
	{"DZ", jsre.New(`^\d{9}$`, "")},
	{"EE", jsre.New(`^([A-Z]\d{7}|[A-Z]{2}\d{7})$`, "")},
	{"ES", jsre.New(`^[A-Z0-9]{2}([A-Z0-9]?)\d{6}$`, "")},
	{"FI", jsre.New(`^[A-Z]{2}\d{7}$`, "")},
	{"FR", jsre.New(`^\d{2}[A-Z]{2}\d{5}$`, "")},
	{"GB", jsre.New(`^\d{9}$`, "")},
	{"GR", jsre.New(`^[A-Z]{2}\d{7}$`, "")},
	{"HR", jsre.New(`^\d{9}$`, "")},
	{"HU", jsre.New(`^[A-Z]{2}(\d{6}|\d{7})$`, "")},
	{"IE", jsre.New(`^[A-Z0-9]{2}\d{7}$`, "")},
	{"IN", jsre.New(`^[A-Z]{1}-?\d{7}$`, "")},
	{"ID", jsre.New(`^[A-C]\d{7}$`, "")},
	{"IR", jsre.New(`^[A-Z]\d{8}$`, "")},
	{"IS", jsre.New(`^(A)\d{7}$`, "")},
	{"IT", jsre.New(`^[A-Z0-9]{2}\d{7}$`, "")},
	{"JM", jsre.New(`^[Aa]\d{7}$`, "")},
	{"JP", jsre.New(`^[A-Z]{2}\d{7}$`, "")},
	{"KR", jsre.New(`^[MS]\d{8}$`, "")},
	{"KZ", jsre.New(`^[a-zA-Z]\d{7}$`, "")},
	{"LI", jsre.New(`^[a-zA-Z]\d{5}$`, "")},
	{"LT", jsre.New(`^[A-Z0-9]{8}$`, "")},
	{"LU", jsre.New(`^[A-Z0-9]{8}$`, "")},
	{"LV", jsre.New(`^[A-Z0-9]{2}\d{7}$`, "")},
	{"LY", jsre.New(`^[A-Z0-9]{8}$`, "")},
	{"MT", jsre.New(`^\d{7}$`, "")},
	{"MZ", jsre.New(`^([A-Z]{2}\d{7})|(\d{2}[A-Z]{2}\d{5})$`, "")},
	{"MY", jsre.New(`^[AHK]\d{8}$`, "")},
	{"MX", jsre.New(`^[A-Z]\d{8}$`, "")},
	{"NL", jsre.New(`^[A-Z]{2}[A-Z0-9]{6}\d$`, "")},
	{"NZ", jsre.New(`^([Ll]([Aa]|[Dd]|[Ff]|[Hh])|[Ee]([Aa]|[Pp])|[Nn])\d{6}$`, "")},
	{"PH", jsre.New(`^([A-Z](\d{6}|\d{7}[A-Z]))|([A-Z]{2}(\d{6}|\d{7}))$`, "")},
	{"PK", jsre.New(`^[A-Z]{2}\d{7}$`, "")},
	{"PL", jsre.New(`^[A-Z]{2}\d{7}$`, "")},
	{"PT", jsre.New(`^[A-Z]\d{6}$`, "")},
	{"RO", jsre.New(`^\d{8,9}$`, "")},
	{"RU", jsre.New(`^\d{9}$`, "")},
	{"SE", jsre.New(`^\d{8}$`, "")},
	{"SL", jsre.New(`^(P)[A-Z]\d{7}$`, "")},
	{"SK", jsre.New(`^[0-9A-Z]\d{7}$`, "")},
	{"TH", jsre.New(`^[A-Z]{1,2}\d{6,7}$`, "")},
	{"TR", jsre.New(`^[A-Z]\d{8}$`, "")},
	{"UA", jsre.New(`^[A-Z]{2}\d{6}$`, "")},
	{"US", jsre.New(`^\d{9}$|^[A-Z]\d{8}$`, "")},
	{"ZA", jsre.New(`^[TAMD]\d{8}$`, "")},
}

var byKey = func() map[string]*jsre.Re {
	m := map[string]*jsre.Re{}
	for _, e := range patterns {
		m[e.key] = e.re
	}
	return m
}()

// Locales lists the keys the table holds.
func Locales() []string {
	out := make([]string, len(patterns))
	for i, e := range patterns {
		out[i] = e.key
	}
	return out
}

var _ = jserr.Error{}
var _ = jsval.Undef

// IsPassportNumber reports whether str, without whitespace and upper-cased, matches the country's pattern.
// The table is looked up by the upper-cased code first and by the code as given second, as the JS does,
// so a lower-case code raises TypeError (no entry to call .test on).
func IsPassportNumber(str any, countryCode ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	normalized := jsval.ToUpper(removeSpace(str.(string)))
	cc, ok := "", false
	if len(countryCode) > 0 {
		cc, ok = countryCode[0].(string)
	}
	if !ok {
		return false, jserr.TypeError{Msg: "countryCode.toUpperCase is not a function"}
	}
	if _, in := byKey[jsval.ToUpper(cc)]; !in {
		return false, nil
	}
	re, in := byKey[cc]
	if !in {
		return false, jserr.TypeError{Msg: "Cannot read properties of undefined (reading 'test')"}
	}
	return re.Test(normalized), nil
}

var spaces = jsre.New(`\s`, "g")

func removeSpace(s string) string { return spaces.ReplaceAll(s, "") }
