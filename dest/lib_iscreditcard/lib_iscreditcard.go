// Package lib_iscreditcard ports src/lib/isCreditCard.js.
package lib_iscreditcard

import (
	"validator/jserr"
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_isluhnnumber"
	"validator/lib_util_assertString"
)

var cards = []struct {
	name string
	re   *jsre.Re
}{
	{"amex", jsre.New(`^3[47][0-9]{13}$`, "")},
	{"dinersclub", jsre.New(`^3(?:0[0-5]|[68][0-9])[0-9]{11}$`, "")},
	{"discover", jsre.New(`^6(?:011|5[0-9][0-9])[0-9]{12,15}$`, "")},
	{"jcb", jsre.New(`^(?:2131|1800|35\d{3})\d{11}$`, "")},
	{"mastercard", jsre.New(`^5[1-5][0-9]{2}|(222[1-9]|22[3-9][0-9]|2[3-6][0-9]{2}|27[01][0-9]|2720)[0-9]{12}$`, "")},
	{"unionpay", jsre.New(`^(6[27][0-9]{14}|^(81[0-9]{14,17}))$`, "")},
	{"visa", jsre.New(`^(?:4[0-9]{12})(?:[0-9]{3,6})?$`, "")},
}

var separators = jsre.New(`[- ]+`, "")

// IsCreditCard ports isCreditCard(card, options = {}) with provider.
func IsCreditCard(card any, rest ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(card); err != nil {
		return false, err
	}
	var options any = map[string]any{}
	if len(rest) > 0 {
		options = rest[0]
	}
	if options == nil {
		return false, jserr.TypeError{Msg: "Cannot destructure property 'provider' of 'options' as it is null."}
	}
	provider := jsopt.Prop(options, "provider")
	sanitized := separators.ReplaceAll(card.(string), "")
	if jsopt.Truthy(provider) {
		p, ok := provider.(string)
		if !ok {
			return false, jserr.TypeError{Msg: "provider.toLowerCase is not a function"}
		}
		lower := jsval.ToLower(p)
		found := false
		for _, c := range cards {
			if c.name == lower {
				found = true
				if !c.re.Test(sanitized) {
					return false, nil
				}
			}
		}
		if !found {
			return false, jserr.Error{Msg: p + " is not a valid credit card provider."}
		}
	} else {
		any := false
		for _, c := range cards {
			any = any || c.re.Test(sanitized)
		}
		if !any {
			return false, nil
		}
	}
	return lib_isluhnnumber.IsLuhnNumber(card)
}
