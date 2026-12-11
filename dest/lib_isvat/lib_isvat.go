package lib_isvat

import (
	"strconv"

	"validator/jserr"
	"validator/jsre"
	"validator/lib_util_algorithms"
	"validator/lib_util_assertString"
)

type entry struct {
	key string
	re  *jsre.Re
}

var vatRegexes = []entry{
	{"AT", jsre.New(`^(AT)?U\d{8}$`, "")},
	{"BE", jsre.New(`^(BE)?\d{10}$`, "")},
	{"BG", jsre.New(`^(BG)?\d{9,10}$`, "")},
	{"HR", jsre.New(`^(HR)?\d{11}$`, "")},
	{"CY", jsre.New(`^(CY)?\w{9}$`, "")},
	{"CZ", jsre.New(`^(CZ)?\d{8,10}$`, "")},
	{"DK", jsre.New(`^(DK)?\d{8}$`, "")},
	{"EE", jsre.New(`^(EE)?\d{9}$`, "")},
	{"FI", jsre.New(`^(FI)?\d{8}$`, "")},
	{"FR", jsre.New(`^(FR)([A-Z0-9]{2}\d{9})$`, "")},
	{"DE", jsre.New(`^(DE)?\d{9}$`, "")},
	{"EL", jsre.New(`^(EL)?\d{9}$`, "")},
	{"HU", jsre.New(`^(HU)?\d{8}$`, "")},
	{"IE", jsre.New(`^(IE)?\d{7}\w{1}(W)?$`, "")},
	{"IT", jsre.New(`^(IT)?\d{11}$`, "")},
	{"LV", jsre.New(`^(LV)?\d{11}$`, "")},
	{"LT", jsre.New(`^(LT)?\d{9,12}$`, "")},
	{"LU", jsre.New(`^(LU)?\d{8}$`, "")},
	{"MT", jsre.New(`^(MT)?\d{8}$`, "")},
	{"NL", jsre.New(`^(NL)?\d{9}B\d{2}$`, "")},
	{"PL", jsre.New(`^(PL)?(\d{10}|(\d{3}-\d{3}-\d{2}-\d{2})|(\d{3}-\d{2}-\d{2}-\d{3}))$`, "")},
	{"RO", jsre.New(`^(RO)?\d{2,10}$`, "")},
	{"SK", jsre.New(`^(SK)?\d{10}$`, "")},
	{"SI", jsre.New(`^(SI)?\d{8}$`, "")},
	{"ES", jsre.New(`^(ES)?(?:[ABEH]\d{8}|[NPQRSW]\d{7}[A-J]|[CDFGJUV]\d{7}[0-9A-J])$`, "")},
	{"SE", jsre.New(`^(SE)?\d{12}$`, "")},
	{"AL", jsre.New(`^(AL)?\w{9}[A-Z]$`, "")},
	{"MK", jsre.New(`^(MK)?\d{13}$`, "")},
	{"BY", jsre.New(`^(УНП )?\d{9}$`, "")},
	{"CA", jsre.New(`^(CA)?\d{9}$`, "")},
	{"IS", jsre.New(`^(IS)?\d{5,6}$`, "")},
	{"IN", jsre.New(`^(IN)?\d{15}$`, "")},
	{"ID", jsre.New(`^(ID)?(\d{15}|(\d{2}.\d{3}.\d{3}.\d{1}-\d{3}.\d{3}))$`, "")},
	{"IL", jsre.New(`^(IL)?\d{9}$`, "")},
	{"KZ", jsre.New(`^(KZ)?\d{12}$`, "")},
	{"NZ", jsre.New(`^(NZ)?\d{9}$`, "")},
	{"NG", jsre.New(`^(NG)?(\d{12}|(\d{8}-\d{4}))$`, "")},
	{"NO", jsre.New(`^(NO)?\d{9}MVA$`, "")},
	{"PH", jsre.New(`^(PH)?(\d{12}|\d{3} \d{3} \d{3} \d{3})$`, "")},
	{"RU", jsre.New(`^(RU)?(\d{10}|\d{12})$`, "")},
	{"SM", jsre.New(`^(SM)?\d{5}$`, "")},
	{"SA", jsre.New(`^(SA)?\d{15}$`, "")},
	{"RS", jsre.New(`^(RS)?\d{9}$`, "")},
	{"TR", jsre.New(`^(TR)?\d{10}$`, "")},
	{"UA", jsre.New(`^(UA)?\d{12}$`, "")},
	{"GB", jsre.New(`^GB((\d{3} \d{4} ([0-8][0-9]|9[0-6]))|(\d{9} \d{3})|(((GD[0-4])|(HA[5-9]))[0-9]{2}))$`, "")},
	{"UZ", jsre.New(`^(UZ)?\d{9}$`, "")},
	{"AR", jsre.New(`^(AR)?\d{11}$`, "")},
	{"BO", jsre.New(`^(BO)?\d{7}$`, "")},
	{"BR", jsre.New(`^(BR)?((\d{2}.\d{3}.\d{3}\/\d{4}-\d{2})|(\d{3}.\d{3}.\d{3}-\d{2}))$`, "")},
	{"CL", jsre.New(`^(CL)?\d{8}-\d{1}$`, "")},
	{"CO", jsre.New(`^(CO)?\d{10}$`, "")},
	{"CR", jsre.New(`^(CR)?\d{9,12}$`, "")},
	{"EC", jsre.New(`^(EC)?\d{13}$`, "")},
	{"SV", jsre.New(`^(SV)?\d{4}-\d{6}-\d{3}-\d{1}$`, "")},
	{"GT", jsre.New(`^(GT)?\d{7}-\d{1}$`, "")},
	{"HN", jsre.New(`^(HN)?$`, "")},
	{"MX", jsre.New(`^(MX)?\w{3,4}\d{6}\w{3}$`, "")},
	{"NI", jsre.New(`^(NI)?\d{3}-\d{6}-\d{4}\w{1}$`, "")},
	{"PA", jsre.New(`^(PA)?$`, "")},
	{"PY", jsre.New(`^(PY)?\d{6,8}-\d{1}$`, "")},
	{"PE", jsre.New(`^(PE)?\d{11}$`, "")},
	{"DO", jsre.New(`^(DO)?(\d{11}|(\d{3}-\d{7}-\d{1})|[145]{1}\d{8}|([145]{1})-\d{2}-\d{5}-\d{1})$`, "")},
	{"UY", jsre.New(`^(UY)?\d{12}$`, "")},
	{"VE", jsre.New(`^(VE)?[JGVE]{1}-(\d{9}|(\d{8}-\d{1}))$`, "")},
}

var auRe = jsre.New(`^(AU)?(\d{11})$`, "")
var auPrefix = jsre.New(`^AU`, "")
var chRe = jsre.New(`^(CHE[- ]?)?(\d{9}|(\d{3}\.\d{3}\.\d{3})|(\d{3} \d{3} \d{3})) ?(TVA|MWST|IVA)?$`, "")
var ptRe = jsre.New(`^(PT)?(\d{9})$`, "")

func au(str string) bool {
	if !auRe.Test(str) {
		return false
	}
	s := auPrefix.ReplaceAll(str, "")
	weights := [11]int{10, 1, 3, 5, 7, 9, 11, 13, 15, 17, 19}
	first := int(s[0]-'0') - 1
	if first < 0 {
		return false // "-1..." makes the JS sum NaN
	}
	abn := strconv.Itoa(first) + s[1:]
	total := 0
	for i := 0; i < 11; i++ {
		total += weights[i] * int(abn[i]-'0')
	}
	return total != 0 && total%89 == 0
}

func ch(str string) bool {
	if !chRe.Test(str) {
		return false
	}
	var digits []int
	for _, r := range str {
		if r >= '0' && r <= '9' {
			digits = append(digits, int(r-'0'))
		}
	}
	last := digits[len(digits)-1]
	digits = digits[:len(digits)-1]
	weights := [8]int{5, 4, 3, 2, 7, 6, 5, 4}
	sum := 0
	for i, d := range digits {
		sum += d * weights[i]
	}
	return last == (11-sum%11)%11
}

func pt(str string) bool {
	m := ptRe.Exec(str)
	if m == nil {
		return false
	}
	tin := m.Groups[2]
	ds := make([]float64, 8)
	for i := 0; i < 8; i++ {
		ds[i] = float64(tin[i] - '0')
	}
	checksum := 11 - int(lib_util_algorithms.ReverseMultiplyAndSum(ds, 9))%11
	if checksum > 9 {
		return tin[8] == '0'
	}
	return checksum == int(tin[8]-'0')
}

// IsVAT reports whether str is a VAT number of the country (an ISO 3166 style code such as DE).
func IsVAT(str any, countryCode any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	if err := lib_util_assertString.AssertString(countryCode); err != nil {
		return false, err
	}
	s, cc := str.(string), countryCode.(string)
	switch cc {
	case "AU":
		return au(s), nil
	case "CH":
		return ch(s), nil
	case "PT":
		return pt(s), nil
	}
	for _, e := range vatRegexes {
		if e.key == cc {
			return e.re.Test(s), nil
		}
	}
	return false, jserr.Error{Msg: "Invalid country code: '" + cc + "'"}
}
