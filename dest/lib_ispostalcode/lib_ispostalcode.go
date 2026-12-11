package lib_ispostalcode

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
	{"AD", jsre.New(`^AD\d{3}$`, "")},
	{"AR", jsre.New(`^([A-HJ-NP-Z]\d{4}[A-Z]{3}|[1-9]\d{3})$`, "i")},
	{"AT", jsre.New(`^\d{4}$`, "")},
	{"AU", jsre.New(`^\d{4}$`, "")},
	{"AZ", jsre.New(`^AZ\d{4}$`, "")},
	{"BA", jsre.New(`^([7-8]\d{4}$)`, "")},
	{"BD", jsre.New(`^([1-8][0-9]{3}|9[0-4][0-9]{2})$`, "")},
	{"BE", jsre.New(`^\d{4}$`, "")},
	{"BG", jsre.New(`^\d{4}$`, "")},
	{"BR", jsre.New(`^\d{5}-?\d{3}$`, "")},
	{"BY", jsre.New(`^2[1-4]\d{4}$`, "")},
	{"CA", jsre.New(`^[ABCEGHJKLMNPRSTVXY]\d[ABCEGHJ-NPRSTV-Z][\s\-]?\d[ABCEGHJ-NPRSTV-Z]\d$`, "i")},
	{"CH", jsre.New(`^\d{4}$`, "")},
	{"CN", jsre.New(`^(0[1-7]|1[012356]|2[0-7]|3[0-6]|4[0-7]|5[1-7]|6[1-7]|7[1-5]|8[1345]|9[09])\d{4}$`, "")},
	{"CO", jsre.New(`^(05|08|11|13|15|17|18|19|20|23|25|27|41|44|47|50|52|54|63|66|68|70|73|76|81|85|86|88|91|94|95|97|99)(\d{4})$`, "")},
	{"CZ", jsre.New(`^\d{3}\s?\d{2}$`, "")},
	{"DE", jsre.New(`^\d{5}$`, "")},
	{"DK", jsre.New(`^\d{4}$`, "")},
	{"DO", jsre.New(`^\d{5}$`, "")},
	{"DZ", jsre.New(`^\d{5}$`, "")},
	{"EE", jsre.New(`^\d{5}$`, "")},
	{"ES", jsre.New(`^(5[0-2]{1}|[0-4]{1}\d{1})\d{3}$`, "")},
	{"FI", jsre.New(`^\d{5}$`, "")},
	{"FR", jsre.New(`^(?:(?:0[1-9]|[1-8]\d|9[0-5])\d{3}|97[1-46]\d{2})$`, "")},
	{"GB", jsre.New(`^(gir\s?0aa|[a-z]{1,2}\d[\da-z]?\s?(\d[a-z]{2})?)$`, "i")},
	{"GR", jsre.New(`^\d{3}\s?\d{2}$`, "")},
	{"HR", jsre.New(`^([1-5]\d{4}$)`, "")},
	{"HT", jsre.New(`^HT\d{4}$`, "")},
	{"HU", jsre.New(`^\d{4}$`, "")},
	{"ID", jsre.New(`^\d{5}$`, "")},
	{"IE", jsre.New(`^(?!.*(?:o))[A-Za-z]\d[\dw]\s\w{4}$`, "i")},
	{"IL", jsre.New(`^(\d{5}|\d{7})$`, "")},
	{"IN", jsre.New(`^((?!10|29|35|54|55|65|66|86|87|88|89)[1-9][0-9]{5})$`, "")},
	{"IR", jsre.New(`^(?!(\d)\1{3})[13-9]{4}[1346-9][013-9]{5}$`, "")},
	{"IS", jsre.New(`^\d{3}$`, "")},
	{"IT", jsre.New(`^\d{5}$`, "")},
	{"JO", jsre.New(`^\d{5}$`, "")},
	{"JP", jsre.New(`^\d{3}\-\d{4}$`, "")},
	{"KE", jsre.New(`^\d{5}$`, "")},
	{"KR", jsre.New(`^(\d{5}|\d{6})$`, "")},
	{"LI", jsre.New(`^(948[5-9]|949[0-7])$`, "")},
	{"LT", jsre.New(`^LT\-\d{5}$`, "")},
	{"LU", jsre.New(`^\d{4}$`, "")},
	{"LV", jsre.New(`^LV\-\d{4}$`, "")},
	{"LK", jsre.New(`^\d{5}$`, "")},
	{"MC", jsre.New(`^980\d{2}$`, "")},
	{"MG", jsre.New(`^\d{3}$`, "")},
	{"MX", jsre.New(`^\d{5}$`, "")},
	{"MT", jsre.New(`^[A-Za-z]{3}\s{0,1}\d{4}$`, "")},
	{"MY", jsre.New(`^\d{5}$`, "")},
	{"NL", jsre.New(`^[1-9]\d{3}\s?(?!sa|sd|ss)[a-z]{2}$`, "i")},
	{"NO", jsre.New(`^\d{4}$`, "")},
	{"NP", jsre.New(`^(10|21|22|32|33|34|44|45|56|57)\d{3}$|^(977)$`, "i")},
	{"NZ", jsre.New(`^\d{4}$`, "")},
	{"PK", jsre.New(`^\d{5}$`, "")},
	{"PL", jsre.New(`^\d{2}\-\d{3}$`, "")},
	{"PR", jsre.New(`^00[679]\d{2}([ -]\d{4})?$`, "")},
	{"PT", jsre.New(`^\d{4}\-\d{3}?$`, "")},
	{"RO", jsre.New(`^\d{6}$`, "")},
	{"RU", jsre.New(`^\d{6}$`, "")},
	{"SA", jsre.New(`^\d{5}$`, "")},
	{"SE", jsre.New(`^[1-9]\d{2}\s?\d{2}$`, "")},
	{"SG", jsre.New(`^\d{6}$`, "")},
	{"SI", jsre.New(`^\d{4}$`, "")},
	{"SK", jsre.New(`^\d{3}\s?\d{2}$`, "")},
	{"TH", jsre.New(`^\d{5}$`, "")},
	{"TN", jsre.New(`^\d{4}$`, "")},
	{"TW", jsre.New(`^\d{3}(\d{2,3})?$`, "")},
	{"UA", jsre.New(`^\d{5}$`, "")},
	{"US", jsre.New(`^\d{5}(-\d{4})?$`, "")},
	{"ZA", jsre.New(`^\d{4}$`, "")},
	{"ZM", jsre.New(`^\d{5}$`, "")},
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

// IsPostalCode reports whether str is a postal code of the locale; locale "any" tries every locale.
func IsPostalCode(str any, locale ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	key := "undefined"
	if len(locale) > 0 {
		key = jsval.ToString(locale[0])
	}
	if re, ok := byKey[key]; ok {
		return re.Test(s), nil
	}
	if len(locale) > 0 {
		if l, ok := locale[0].(string); ok && l == "any" {
			for _, e := range patterns {
				if e.re.Test(s) {
					return true, nil
				}
			}
			return false, nil
		}
	}
	return false, jserr.Error{Msg: "Invalid locale '" + key + "'"}
}
