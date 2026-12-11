package lib_ismobilephone

import (
	"strings"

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
	{"am-AM", jsre.New(`^(\+?374|0)(33|4[134]|55|77|88|9[13-689])\d{6}$`, "")},
	{"ar-AE", jsre.New(`^((\+?971)|0)?5[024568]\d{7}$`, "")},
	{"ar-BH", jsre.New(`^(\+?973)?(3|6)\d{7}$`, "")},
	{"ar-DZ", jsre.New(`^(\+?213|0)(5|6|7)\d{8}$`, "")},
	{"ar-LB", jsre.New(`^(\+?961)?((3|81)\d{6}|7\d{7})$`, "")},
	{"ar-EG", jsre.New(`^((\+?20)|0)?1[0125]\d{8}$`, "")},
	{"ar-IQ", jsre.New(`^(\+?964|0)?7[0-9]\d{8}$`, "")},
	{"ar-JO", jsre.New(`^(\+?962|0)?7[789]\d{7}$`, "")},
	{"ar-KW", jsre.New(`^(\+?965)([569]\d{7}|41\d{6})$`, "")},
	{"ar-LY", jsre.New(`^((\+?218)|0)?(9[1-6]\d{7}|[1-8]\d{7,9})$`, "")},
	{"ar-MA", jsre.New(`^(?:(?:\+|00)212|0)[5-7]\d{8}$`, "")},
	{"ar-OM", jsre.New(`^((\+|00)968)?([79][1-9])\d{6}$`, "")},
	{"ar-PS", jsre.New(`^(\+?970|0)5[6|9](\d{7})$`, "")},
	{"ar-SA", jsre.New(`^(!?(\+?966)|0)?5\d{8}$`, "")},
	{"ar-SD", jsre.New(`^((\+?249)|0)?(9[012369]|1[012])\d{7}$`, "")},
	{"ar-SY", jsre.New(`^(!?(\+?963)|0)?9\d{8}$`, "")},
	{"ar-TN", jsre.New(`^(\+?216)?[2459]\d{7}$`, "")},
	{"az-AZ", jsre.New(`^(\+994|0)(10|5[015]|7[07]|99)\d{7}$`, "")},
	{"ar-QA", jsre.New(`^(\+?974|0)?([3567]\d{7})$`, "")},
	{"bs-BA", jsre.New(`^((((\+|00)3876)|06))((([0-3]|[5-6])\d{6})|(4\d{7}))$`, "")},
	{"be-BY", jsre.New(`^(\+?375)?(24|25|29|33|44)\d{7}$`, "")},
	{"bg-BG", jsre.New(`^(\+?359|0)?8[789]\d{7}$`, "")},
	{"bn-BD", jsre.New(`^(\+?880|0)1[13456789][0-9]{8}$`, "")},
	{"ca-AD", jsre.New(`^(\+376)?[346]\d{5}$`, "")},
	{"cs-CZ", jsre.New(`^(\+?420)? ?[1-9][0-9]{2} ?[0-9]{3} ?[0-9]{3}$`, "")},
	{"da-DK", jsre.New(`^(\+?45)?\s?\d{2}\s?\d{2}\s?\d{2}\s?\d{2}$`, "")},
	{"de-DE", jsre.New(`^((\+49|0)1)(5[0-25-9]\d|6([23]|0\d?)|7([0-57-9]|6\d))\d{7,9}$`, "")},
	{"de-AT", jsre.New(`^(\+43|0)\d{1,4}\d{3,12}$`, "")},
	{"de-CH", jsre.New(`^(\+41|0)([1-9])\d{1,9}$`, "")},
	{"de-LU", jsre.New(`^(\+352)?((6\d1)\d{6})$`, "")},
	{"dv-MV", jsre.New(`^(\+?960)?(7[2-9]|9[1-9])\d{5}$`, "")},
	{"el-GR", jsre.New(`^(\+?30|0)?6(8[5-9]|9(?![26])[0-9])\d{7}$`, "")},
	{"el-CY", jsre.New(`^(\+?357?)?(9(9|7|6|5|4)\d{6})$`, "")},
	{"en-AI", jsre.New(`^(\+?1|0)264(?:2(35|92)|4(?:6[1-2]|76|97)|5(?:3[6-9]|8[1-4])|7(?:2(4|9)|72))\d{4}$`, "")},
	{"en-AU", jsre.New(`^(\+?61|0)4\d{8}$`, "")},
	{"en-AG", jsre.New(`^(?:\+1|1)268(?:464|7(?:1[3-9]|[28]\d|3[0246]|64|7[0-689]))\d{4}$`, "")},
	{"en-BM", jsre.New(`^(\+?1)?441(((3|7)\d{6}$)|(5[0-3][0-9]\d{4}$)|(59\d{5}$))`, "")},
	{"en-BS", jsre.New(`^(\+?1[-\s]?|0)?\(?242\)?[-\s]?\d{3}[-\s]?\d{4}$`, "")},
	{"en-GB", jsre.New(`^(\+?44|0)7[1-9]\d{8}$`, "")},
	{"en-GG", jsre.New(`^(\+?44|0)1481\d{6}$`, "")},
	{"en-GH", jsre.New(`^(\+233|0)(20|50|24|54|27|57|26|56|23|53|28|55|59)\d{7}$`, "")},
	{"en-GY", jsre.New(`^(\+592|0)6\d{6}$`, "")},
	{"en-HK", jsre.New(`^(\+?852[-\s]?)?[456789]\d{3}[-\s]?\d{4}$`, "")},
	{"en-MO", jsre.New(`^(\+?853[-\s]?)?[6]\d{3}[-\s]?\d{4}$`, "")},
	{"en-IE", jsre.New(`^(\+?353|0)8[356789]\d{7}$`, "")},
	{"en-IN", jsre.New(`^(\+?91|0)?[6789]\d{9}$`, "")},
	{"en-JM", jsre.New(`^(\+?876)?\d{7}$`, "")},
	{"en-KE", jsre.New(`^(\+?254|0)(7|1)\d{8}$`, "")},
	{"fr-CF", jsre.New(`^(\+?236| ?)(70|75|77|72|21|22)\d{6}$`, "")},
	{"en-SS", jsre.New(`^(\+?211|0)(9[1257])\d{7}$`, "")},
	{"en-KI", jsre.New(`^((\+686|686)?)?( )?((6|7)(2|3|8)[0-9]{6})$`, "")},
	{"en-KN", jsre.New(`^(?:\+1|1)869(?:46\d|48[89]|55[6-8]|66\d|76[02-7])\d{4}$`, "")},
	{"en-LS", jsre.New(`^(\+?266)(22|28|57|58|59|27|52)\d{6}$`, "")},
	{"en-MT", jsre.New(`^(\+?356|0)?(99|79|77|21|27|22|25)[0-9]{6}$`, "")},
	{"en-MU", jsre.New(`^(\+?230|0)?\d{8}$`, "")},
	{"en-MW", jsre.New(`^(\+?265|0)(((77|88|31|99|98|21)\d{7})|(((111)|1)\d{6})|(32000\d{4}))$`, "")},
	{"en-NA", jsre.New(`^(\+?264|0)(6|8)\d{7}$`, "")},
	{"en-NG", jsre.New(`^(\+?234|0)?[789]\d{9}$`, "")},
	{"en-NZ", jsre.New(`^(\+?64|0)[28]\d{7,9}$`, "")},
	{"en-PG", jsre.New(`^(\+?675|0)?(7\d|8[18])\d{6}$`, "")},
	{"en-PK", jsre.New(`^((00|\+)?92|0)3[0-6]\d{8}$`, "")},
	{"en-PH", jsre.New(`^(09|\+639)\d{9}$`, "")},
	{"en-RW", jsre.New(`^(\+?250|0)?[7]\d{8}$`, "")},
	{"en-SG", jsre.New(`^(\+65)?[3689]\d{7}$`, "")},
	{"en-SL", jsre.New(`^(\+?232|0)\d{8}$`, "")},
	{"en-TZ", jsre.New(`^(\+?255|0)?[67]\d{8}$`, "")},
	{"en-UG", jsre.New(`^(\+?256|0)?[7]\d{8}$`, "")},
	{"en-US", jsre.New(`^((\+1|1)?( |-)?)?(\([2-9][0-9]{2}\)|[2-9][0-9]{2})( |-)?([2-9][0-9]{2}( |-)?[0-9]{4})$`, "")},
	{"en-ZA", jsre.New(`^(\+?27|0)\d{9}$`, "")},
	{"en-ZM", jsre.New(`^(\+?26)?0[79][567]\d{7}$`, "")},
	{"en-ZW", jsre.New(`^(\+263)[0-9]{9}$`, "")},
	{"en-BW", jsre.New(`^(\+?267)?(7[1-8]{1})\d{6}$`, "")},
	{"es-AR", jsre.New(`^\+?549(11|[2368]\d)\d{8}$`, "")},
	{"es-BO", jsre.New(`^(\+?591)?(6|7)\d{7}$`, "")},
	{"es-CO", jsre.New(`^(\+?57)?3(0(0|1|2|4|5)|1\d|2[0-4]|5(0|1))\d{7}$`, "")},
	{"es-CL", jsre.New(`^(\+?56|0)[2-9]\d{1}\d{7}$`, "")},
	{"es-CR", jsre.New(`^(\+506)?[2-8]\d{7}$`, "")},
	{"es-CU", jsre.New(`^(\+53|0053)?5\d{7}$`, "")},
	{"es-DO", jsre.New(`^(\+?1)?8[024]9\d{7}$`, "")},
	{"es-HN", jsre.New(`^(\+?504)?[9|8|3|2]\d{7}$`, "")},
	{"es-EC", jsre.New(`^(\+?593|0)([2-7]|9[2-9])\d{7}$`, "")},
	{"es-ES", jsre.New(`^(\+?34)?[6|7]\d{8}$`, "")},
	{"es-GT", jsre.New(`^(\+?502)?[2|6|7]\d{7}$`, "")},
	{"es-PE", jsre.New(`^(\+?51)?9\d{8}$`, "")},
	{"es-MX", jsre.New(`^(\+?52)?(1|01)?\d{10,11}$`, "")},
	{"es-NI", jsre.New(`^(\+?505)\d{7,8}$`, "")},
	{"es-PA", jsre.New(`^(\+?507)\d{7,8}$`, "")},
	{"es-PY", jsre.New(`^(\+?595|0)9[9876]\d{7}$`, "")},
	{"es-SV", jsre.New(`^(\+?503)?[67]\d{7}$`, "")},
	{"es-UY", jsre.New(`^(\+598|0)9[1-9][\d]{6}$`, "")},
	{"es-VE", jsre.New(`^(\+?58)?(2|4)\d{9}$`, "")},
	{"et-EE", jsre.New(`^(\+?372)?\s?(5|8[1-4])\s?([0-9]\s?){6,7}$`, "")},
	{"fa-IR", jsre.New(`^(\+?98[\-\s]?|0)9[0-39]\d[\-\s]?\d{3}[\-\s]?\d{4}$`, "")},
	{"fi-FI", jsre.New(`^(\+?358|0)\s?(4[0-6]|50)\s?(\d\s?){4,8}$`, "")},
	{"fj-FJ", jsre.New(`^(\+?679)?\s?\d{3}\s?\d{4}$`, "")},
	{"fo-FO", jsre.New(`^(\+?298)?\s?\d{2}\s?\d{2}\s?\d{2}$`, "")},
	{"fr-BF", jsre.New(`^(\+226|0)[67]\d{7}$`, "")},
	{"fr-BJ", jsre.New(`^(\+229)\d{8}$`, "")},
	{"fr-CD", jsre.New(`^(\+?243|0)?(8|9)\d{8}$`, "")},
	{"fr-CM", jsre.New(`^(\+?237)6[0-9]{8}$`, "")},
	{"fr-DJ", jsre.New(`^(?:\+253)?77[6-8]\d{5}$`, "")},
	{"fr-FR", jsre.New(`^(\+?33|0)[67]\d{8}$`, "")},
	{"fr-GF", jsre.New(`^(\+?594|0|00594)[67]\d{8}$`, "")},
	{"fr-GP", jsre.New(`^(\+?590|0|00590)[67]\d{8}$`, "")},
	{"fr-MQ", jsre.New(`^(\+?596|0|00596)[67]\d{8}$`, "")},
	{"fr-PF", jsre.New(`^(\+?689)?8[789]\d{6}$`, "")},
	{"fr-RE", jsre.New(`^(\+?262|0|00262)[67]\d{8}$`, "")},
	{"fr-WF", jsre.New(`^(\+681)?\d{6}$`, "")},
	{"he-IL", jsre.New(`^(\+972|0)([23489]|5[012345689]|77)[1-9]\d{6}$`, "")},
	{"hu-HU", jsre.New(`^(\+?36|06)(20|30|31|50|70)\d{7}$`, "")},
	{"id-ID", jsre.New(`^(\+?62|0)8(1[123456789]|2[1238]|3[1238]|5[12356789]|7[78]|9[56789]|8[123456789])([\s?|\d]{5,11})$`, "")},
	{"ir-IR", jsre.New(`^(\+98|0)?9\d{9}$`, "")},
	{"it-IT", jsre.New(`^(\+?39)?\s?3\d{2} ?\d{6,7}$`, "")},
	{"it-SM", jsre.New(`^((\+378)|(0549)|(\+390549)|(\+3780549))?6\d{5,9}$`, "")},
	{"ja-JP", jsre.New(`^(\+81[ \-]?(\(0\))?|0)[6789]0[ \-]?\d{4}[ \-]?\d{4}$`, "")},
	{"ka-GE", jsre.New(`^(\+?995)?(79\d{7}|5\d{8})$`, "")},
	{"kk-KZ", jsre.New(`^(\+?7|8)?7\d{9}$`, "")},
	{"kl-GL", jsre.New(`^(\+?299)?\s?\d{2}\s?\d{2}\s?\d{2}$`, "")},
	{"ko-KR", jsre.New(`^((\+?82)[ \-]?)?0?1([0|1|6|7|8|9]{1})[ \-]?\d{3,4}[ \-]?\d{4}$`, "")},
	{"ky-KG", jsre.New(`^(\+996\s?)?(22[0-9]|50[0-9]|55[0-9]|70[0-9]|75[0-9]|77[0-9]|880|990|995|996|997|998)\s?\d{3}\s?\d{3}$`, "")},
	{"lt-LT", jsre.New(`^(\+370|8)\d{8}$`, "")},
	{"lv-LV", jsre.New(`^(\+?371)2\d{7}$`, "")},
	{"mg-MG", jsre.New(`^((\+?261|0)(2|3)\d)?\d{7}$`, "")},
	{"mn-MN", jsre.New(`^(\+|00|011)?976(77|81|88|91|94|95|96|99)\d{6}$`, "")},
	{"my-MM", jsre.New(`^(\+?959|09|9)(2[5-7]|3[1-2]|4[0-5]|6[6-9]|7[5-9]|9[6-9])[0-9]{7}$`, "")},
	{"ms-MY", jsre.New(`^(\+?60|0)1(([0145](-|\s)?\d{7,8})|([236-9](-|\s)?\d{7}))$`, "")},
	{"mz-MZ", jsre.New(`^(\+?258)?8[234567]\d{7}$`, "")},
	{"nb-NO", jsre.New(`^(\+?47)?[49]\d{7}$`, "")},
	{"ne-NP", jsre.New(`^(\+?977)?9[78]\d{8}$`, "")},
	{"nl-BE", jsre.New(`^(\+?32|0)4\d{8}$`, "")},
	{"nl-NL", jsre.New(`^(((\+|00)?31\(0\))|((\+|00)?31)|0)6{1}\d{8}$`, "")},
	{"nl-AW", jsre.New(`^(\+)?297(56|59|64|73|74|99)\d{5}$`, "")},
	{"nn-NO", jsre.New(`^(\+?47)?[49]\d{7}$`, "")},
	{"pl-PL", jsre.New(`^(\+?48)? ?([5-8]\d|45) ?\d{3} ?\d{2} ?\d{2}$`, "")},
	{"pt-BR", jsre.New(`^((\+?55\ ?[1-9]{2}\ ?)|(\+?55\ ?\([1-9]{2}\)\ ?)|(0[1-9]{2}\ ?)|(\([1-9]{2}\)\ ?)|([1-9]{2}\ ?))((\d{4}\-?\d{4})|(9[1-9]{1}\d{3}\-?\d{4}))$`, "")},
	{"pt-PT", jsre.New(`^(\+?351)?9[1236]\d{7}$`, "")},
	{"pt-AO", jsre.New(`^(\+?244)?9\d{8}$`, "")},
	{"ro-MD", jsre.New(`^(\+?373|0)((6(0|1|2|6|7|8|9))|(7(6|7|8|9)))\d{6}$`, "")},
	{"ro-RO", jsre.New(`^(\+?40|0)\s?7\d{2}(\/|\s|\.|-)?\d{3}(\s|\.|-)?\d{3}$`, "")},
	{"ru-RU", jsre.New(`^(\+?7|8)?9\d{9}$`, "")},
	{"si-LK", jsre.New(`^(?:0|94|\+94)?(7(0|1|2|4|5|6|7|8)( |-)?)\d{7}$`, "")},
	{"sl-SI", jsre.New(`^(\+386\s?|0)(\d{1}\s?\d{3}\s?\d{2}\s?\d{2}|\d{2}\s?\d{3}\s?\d{3})$`, "")},
	{"sk-SK", jsre.New(`^(\+?421)? ?[1-9][0-9]{2} ?[0-9]{3} ?[0-9]{3}$`, "")},
	{"so-SO", jsre.New(`^(\+?252|0)((6[0-9])\d{7}|(7[1-9])\d{7})$`, "")},
	{"sq-AL", jsre.New(`^(\+355|0)6[2-9]\d{7}$`, "")},
	{"sr-RS", jsre.New(`^(\+3816|06)[- \d]{5,9}$`, "")},
	{"sv-SE", jsre.New(`^(\+?46|0)[\s\-]?7[\s\-]?[02369]([\s\-]?\d){7}$`, "")},
	{"tg-TJ", jsre.New(`^(\+?992)?[5][5]\d{7}$`, "")},
	{"th-TH", jsre.New(`^(\+66|66|0)\d{9}$`, "")},
	{"tr-TR", jsre.New(`^(\+?90|0)?5\d{9}$`, "")},
	{"tk-TM", jsre.New(`^(\+993|993|8)\d{8}$`, "")},
	{"uk-UA", jsre.New(`^(\+?38)?0(50|6[36-8]|7[357]|9[1-9])\d{7}$`, "")},
	{"uz-UZ", jsre.New(`^(\+?998)?(6[125-79]|7[1-69]|88|9\d)\d{7}$`, "")},
	{"vi-VN", jsre.New(`^((\+?84)|0)((3([2-9]))|(5([25689]))|(7([0|6-9]))|(8([1-9]))|(9([0-9])))([0-9]{7})$`, "")},
	{"zh-CN", jsre.New(`^((\+|00)86)?(1[3-9]|9[28])\d{9}$`, "")},
	{"zh-TW", jsre.New(`^(\+?886\-?|0)?9\d{8}$`, "")},
	{"dz-BT", jsre.New(`^(\+?975|0)?(17|16|77|02)\d{6}$`, "")},
	{"ar-YE", jsre.New(`^(((\+|00)9677|0?7)[0137]\d{7}|((\+|00)967|0)[1-7]\d{6})$`, "")},
	{"ar-EH", jsre.New(`^(\+?212|0)[\s\-]?(5288|5289)[\s\-]?\d{5}$`, "")},
	{"fa-AF", jsre.New(`^(\+93|0)?(2{1}[0-8]{1}|[3-5]{1}[0-4]{1})(\d{7})$`, "")},
	{"mk-MK", jsre.New(`^(\+?389|0)?((?:2[2-9]\d{6}|(?:3[1-4]|4[2-8])\d{6}|500\d{5}|5[2-9]\d{6}|7[0-9][2-9]\d{5}|8[1-9]\d{6}|800\d{5}|8009\d{4}))$`, "")},
}

var byKey = func() map[string]*jsre.Re {
	m := map[string]*jsre.Re{}
	for _, e := range patterns {
		m[e.key] = e.re
	}
	m["en-CA"] = m["en-US"]
	patterns = append(patterns, entry{"en-CA", m["en-CA"]})
	m["fr-CA"] = m["en-CA"]
	patterns = append(patterns, entry{"fr-CA", m["fr-CA"]})
	m["fr-BE"] = m["nl-BE"]
	patterns = append(patterns, entry{"fr-BE", m["fr-BE"]})
	m["zh-HK"] = m["en-HK"]
	patterns = append(patterns, entry{"zh-HK", m["zh-HK"]})
	m["zh-MO"] = m["en-MO"]
	patterns = append(patterns, entry{"zh-MO", m["zh-MO"]})
	m["ga-IE"] = m["en-IE"]
	patterns = append(patterns, entry{"ga-IE", m["ga-IE"]})
	m["fr-CH"] = m["de-CH"]
	patterns = append(patterns, entry{"fr-CH", m["fr-CH"]})
	m["it-CH"] = m["fr-CH"]
	patterns = append(patterns, entry{"it-CH", m["it-CH"]})
	m["en-CM"] = m["fr-CM"]
	patterns = append(patterns, entry{"en-CM", m["en-CM"]})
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

func has(key string) bool { _, ok := byKey[key]; return ok }

// IsMobilePhone ports isMobilePhone(str, locale, options): locale is one locale, a list of locales, or "any".
func IsMobilePhone(str any, rest ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	var locale, options any = jsval.Undef, jsval.Undef
	if len(rest) > 0 {
		locale = rest[0]
	}
	if len(rest) > 1 {
		options = rest[1]
	}
	if m, ok := options.(map[string]any); ok && truthy(m["strictMode"]) && !strings.HasPrefix(s, "+") {
		return false, nil
	}
	if list, ok := locale.([]any); ok {
		for _, k := range list {
			if re, in := byKey[jsval.ToString(k)]; in && re.Test(s) {
				return true, nil
			}
		}
		return false, nil
	}
	key := "undefined"
	if locale != jsval.Undef {
		key = jsval.ToString(locale)
	}
	if re, ok := byKey[key]; ok {
		return re.Test(s), nil
	}
	if !truthy(locale) || locale == "any" {
		for _, e := range patterns {
			if e.re.Test(s) {
				return true, nil
			}
		}
		return false, nil
	}
	return false, jserr.Error{Msg: "Invalid locale '" + key + "'"}
}

func truthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case float64:
		return t != 0 && t == t
	case string:
		return t != ""
	}
	return v != jsval.Undef
}
