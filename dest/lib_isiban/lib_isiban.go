package lib_isiban

import (
	"strconv"
	"strings"

	"validator/jserr"
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

type entry struct {
	key string
	re  *jsre.Re
}

var ibanRegexThroughCountryCode = []entry{
	{"AD", jsre.New(`^(AD[0-9]{2})\d{8}[A-Z0-9]{12}$`, "")},
	{"AE", jsre.New(`^(AE[0-9]{2})\d{3}\d{16}$`, "")},
	{"AL", jsre.New(`^(AL[0-9]{2})\d{8}[A-Z0-9]{16}$`, "")},
	{"AT", jsre.New(`^(AT[0-9]{2})\d{16}$`, "")},
	{"AZ", jsre.New(`^(AZ[0-9]{2})[A-Z0-9]{4}\d{20}$`, "")},
	{"BA", jsre.New(`^(BA[0-9]{2})\d{16}$`, "")},
	{"BE", jsre.New(`^(BE[0-9]{2})\d{12}$`, "")},
	{"BG", jsre.New(`^(BG[0-9]{2})[A-Z]{4}\d{6}[A-Z0-9]{8}$`, "")},
	{"BH", jsre.New(`^(BH[0-9]{2})[A-Z]{4}[A-Z0-9]{14}$`, "")},
	{"BR", jsre.New(`^(BR[0-9]{2})\d{23}[A-Z]{1}[A-Z0-9]{1}$`, "")},
	{"BY", jsre.New(`^(BY[0-9]{2})[A-Z0-9]{4}\d{20}$`, "")},
	{"CH", jsre.New(`^(CH[0-9]{2})\d{5}[A-Z0-9]{12}$`, "")},
	{"CR", jsre.New(`^(CR[0-9]{2})\d{18}$`, "")},
	{"CY", jsre.New(`^(CY[0-9]{2})\d{8}[A-Z0-9]{16}$`, "")},
	{"CZ", jsre.New(`^(CZ[0-9]{2})\d{20}$`, "")},
	{"DE", jsre.New(`^(DE[0-9]{2})\d{18}$`, "")},
	{"DK", jsre.New(`^(DK[0-9]{2})\d{14}$`, "")},
	{"DO", jsre.New(`^(DO[0-9]{2})[A-Z]{4}\d{20}$`, "")},
	{"DZ", jsre.New(`^(DZ\d{24})$`, "")},
	{"EE", jsre.New(`^(EE[0-9]{2})\d{16}$`, "")},
	{"EG", jsre.New(`^(EG[0-9]{2})\d{25}$`, "")},
	{"ES", jsre.New(`^(ES[0-9]{2})\d{20}$`, "")},
	{"FI", jsre.New(`^(FI[0-9]{2})\d{14}$`, "")},
	{"FO", jsre.New(`^(FO[0-9]{2})\d{14}$`, "")},
	{"FR", jsre.New(`^(FR[0-9]{2})\d{10}[A-Z0-9]{11}\d{2}$`, "")},
	{"GB", jsre.New(`^(GB[0-9]{2})[A-Z]{4}\d{14}$`, "")},
	{"GE", jsre.New(`^(GE[0-9]{2})[A-Z0-9]{2}\d{16}$`, "")},
	{"GI", jsre.New(`^(GI[0-9]{2})[A-Z]{4}[A-Z0-9]{15}$`, "")},
	{"GL", jsre.New(`^(GL[0-9]{2})\d{14}$`, "")},
	{"GR", jsre.New(`^(GR[0-9]{2})\d{7}[A-Z0-9]{16}$`, "")},
	{"GT", jsre.New(`^(GT[0-9]{2})[A-Z0-9]{4}[A-Z0-9]{20}$`, "")},
	{"HR", jsre.New(`^(HR[0-9]{2})\d{17}$`, "")},
	{"HU", jsre.New(`^(HU[0-9]{2})\d{24}$`, "")},
	{"IE", jsre.New(`^(IE[0-9]{2})[A-Z]{4}\d{14}$`, "")},
	{"IL", jsre.New(`^(IL[0-9]{2})\d{19}$`, "")},
	{"IQ", jsre.New(`^(IQ[0-9]{2})[A-Z]{4}\d{15}$`, "")},
	{"IR", jsre.New(`^(IR[0-9]{2})0\d{2}0\d{18}$`, "")},
	{"IS", jsre.New(`^(IS[0-9]{2})\d{22}$`, "")},
	{"IT", jsre.New(`^(IT[0-9]{2})[A-Z]{1}\d{10}[A-Z0-9]{12}$`, "")},
	{"JO", jsre.New(`^(JO[0-9]{2})[A-Z]{4}\d{22}$`, "")},
	{"KW", jsre.New(`^(KW[0-9]{2})[A-Z]{4}[A-Z0-9]{22}$`, "")},
	{"KZ", jsre.New(`^(KZ[0-9]{2})\d{3}[A-Z0-9]{13}$`, "")},
	{"LB", jsre.New(`^(LB[0-9]{2})\d{4}[A-Z0-9]{20}$`, "")},
	{"LC", jsre.New(`^(LC[0-9]{2})[A-Z]{4}[A-Z0-9]{24}$`, "")},
	{"LI", jsre.New(`^(LI[0-9]{2})\d{5}[A-Z0-9]{12}$`, "")},
	{"LT", jsre.New(`^(LT[0-9]{2})\d{16}$`, "")},
	{"LU", jsre.New(`^(LU[0-9]{2})\d{3}[A-Z0-9]{13}$`, "")},
	{"LV", jsre.New(`^(LV[0-9]{2})[A-Z]{4}[A-Z0-9]{13}$`, "")},
	{"MA", jsre.New(`^(MA[0-9]{26})$`, "")},
	{"MC", jsre.New(`^(MC[0-9]{2})\d{10}[A-Z0-9]{11}\d{2}$`, "")},
	{"MD", jsre.New(`^(MD[0-9]{2})[A-Z0-9]{20}$`, "")},
	{"ME", jsre.New(`^(ME[0-9]{2})\d{18}$`, "")},
	{"MK", jsre.New(`^(MK[0-9]{2})\d{3}[A-Z0-9]{10}\d{2}$`, "")},
	{"MR", jsre.New(`^(MR[0-9]{2})\d{23}$`, "")},
	{"MT", jsre.New(`^(MT[0-9]{2})[A-Z]{4}\d{5}[A-Z0-9]{18}$`, "")},
	{"MU", jsre.New(`^(MU[0-9]{2})[A-Z]{4}\d{19}[A-Z]{3}$`, "")},
	{"MZ", jsre.New(`^(MZ[0-9]{2})\d{21}$`, "")},
	{"NL", jsre.New(`^(NL[0-9]{2})[A-Z]{4}\d{10}$`, "")},
	{"NO", jsre.New(`^(NO[0-9]{2})\d{11}$`, "")},
	{"PK", jsre.New(`^(PK[0-9]{2})[A-Z0-9]{4}\d{16}$`, "")},
	{"PL", jsre.New(`^(PL[0-9]{2})\d{24}$`, "")},
	{"PS", jsre.New(`^(PS[0-9]{2})[A-Z]{4}[A-Z0-9]{21}$`, "")},
	{"PT", jsre.New(`^(PT[0-9]{2})\d{21}$`, "")},
	{"QA", jsre.New(`^(QA[0-9]{2})[A-Z]{4}[A-Z0-9]{21}$`, "")},
	{"RO", jsre.New(`^(RO[0-9]{2})[A-Z]{4}[A-Z0-9]{16}$`, "")},
	{"RS", jsre.New(`^(RS[0-9]{2})\d{18}$`, "")},
	{"SA", jsre.New(`^(SA[0-9]{2})\d{2}[A-Z0-9]{18}$`, "")},
	{"SC", jsre.New(`^(SC[0-9]{2})[A-Z]{4}\d{20}[A-Z]{3}$`, "")},
	{"SE", jsre.New(`^(SE[0-9]{2})\d{20}$`, "")},
	{"SI", jsre.New(`^(SI[0-9]{2})\d{15}$`, "")},
	{"SK", jsre.New(`^(SK[0-9]{2})\d{20}$`, "")},
	{"SM", jsre.New(`^(SM[0-9]{2})[A-Z]{1}\d{10}[A-Z0-9]{12}$`, "")},
	{"SV", jsre.New(`^(SV[0-9]{2})[A-Z0-9]{4}\d{20}$`, "")},
	{"TL", jsre.New(`^(TL[0-9]{2})\d{19}$`, "")},
	{"TN", jsre.New(`^(TN[0-9]{2})\d{20}$`, "")},
	{"TR", jsre.New(`^(TR[0-9]{2})\d{5}[A-Z0-9]{17}$`, "")},
	{"UA", jsre.New(`^(UA[0-9]{2})\d{6}[A-Z0-9]{19}$`, "")},
	{"VA", jsre.New(`^(VA[0-9]{2})\d{18}$`, "")},
	{"VG", jsre.New(`^(VG[0-9]{2})[A-Z]{4}\d{16}$`, "")},
	{"XK", jsre.New(`^(XK[0-9]{2})\d{16}$`, "")},
}

// Locales lists the country codes the table holds, in table order.
func Locales() []string {
	out := make([]string, len(ibanRegexThroughCountryCode))
	for i, e := range ibanRegexThroughCountryCode {
		out[i] = e.key
	}
	return out
}

func lookup(code string) (*jsre.Re, bool) {
	for _, e := range ibanRegexThroughCountryCode {
		if e.key == code {
			return e.re, true
		}
	}
	return nil, false
}

var separators = jsre.New(`[\s\-]+`, "")
var notAlnum = jsre.New(`[^A-Za-z0-9]+`, "")

// includes is arr.some(v => code === v); arr must be an array.
func includes(arr any, code string) (bool, error) {
	list, ok := arr.([]any)
	if !ok {
		return false, jserr.TypeError{Msg: "arr.some is not a function"}
	}
	for _, x := range list {
		if s, ok := x.(string); ok && s == code {
			return true, nil
		}
	}
	return false, nil
}

func hasValidIbanFormat(str string, options any) (bool, error) {
	stripped := jsval.ToUpper(separators.ReplaceAll(str, ""))
	u := jsre.Units(stripped)
	if len(u) > 2 {
		u = u[:2]
	}
	code := jsval.ToUpper(jsre.FromUnits(u))
	re, inTable := lookup(code)

	if wl := jsopt.Prop(options, "whitelist"); jsopt.Truthy(wl) {
		list, ok := wl.([]any)
		if !ok {
			return false, jserr.TypeError{Msg: "countryCodeArray.filter is not a function"}
		}
		for _, c := range list {
			if _, known := lookup(jsval.ToString(c)); !known {
				return false, nil
			}
		}
		in, err := includes(wl, code)
		if err != nil || !in {
			return false, err
		}
	}
	if bl := jsopt.Prop(options, "blacklist"); jsopt.Truthy(bl) {
		in, err := includes(bl, code)
		if err != nil || in {
			return false, err
		}
	}
	return inTable && re.Test(stripped), nil
}

func hasValidIbanChecksum(str string) bool {
	stripped := jsval.ToUpper(notAlnum.ReplaceAll(str, ""))
	u := jsre.Units(stripped)
	if len(u) < 4 {
		return false
	}
	rearranged := jsre.FromUnits(append(append([]rune{}, u[4:]...), u[:4]...))
	var digits strings.Builder
	for _, r := range rearranged {
		if r >= 'A' && r <= 'Z' {
			digits.WriteString(strconv.Itoa(int(r) - 55))
		} else {
			digits.WriteRune(r)
		}
	}
	d := digits.String()
	acc := ""
	rem := 0
	for i := 0; i < len(d); i += 7 {
		end := i + 7
		if end > len(d) {
			end = len(d)
		}
		n, err := strconv.Atoi(acc + d[i:end])
		if err != nil {
			return false
		}
		rem = n % 97
		acc = strconv.Itoa(rem)
	}
	return rem == 1
}

// IsIBAN ports isIBAN(str, options = {}) with whitelist and blacklist of country codes.
func IsIBAN(str any, rest ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	var options any = map[string]any{}
	if len(rest) > 0 {
		options = rest[0]
	}
	if options == nil {
		return false, jserr.TypeError{Msg: "Cannot read properties of null (reading 'whitelist')"}
	}
	ok, err := hasValidIbanFormat(str.(string), options)
	if err != nil || !ok {
		return false, err
	}
	return hasValidIbanChecksum(str.(string)), nil
}
