// Package lib_isidentitycard ports src/lib/isIdentityCard.js.
package lib_isidentitycard

import (
	"strconv"
	"strings"
	"time"

	"validator/jserr"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_isint"
	"validator/lib_util_algorithms"
	"validator/lib_util_assertString"
)

func digit(c byte) int { return int(c - '0') }

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func pl(str string) bool {
	if jsval.Len(str) != 11 {
		return false
	}
	if ok, _ := lib_isint.IsInt(str, map[string]any{"allow_leading_zeroes": true}); !ok {
		return false
	}
	if !isDigits(str) {
		return false // a sign makes the JS sum NaN
	}
	weights := [10]int{1, 3, 7, 9, 1, 3, 7, 9, 1, 3}
	sum := 0
	for i := 0; i < 10; i++ {
		sum += digit(str[i]) * weights[i]
	}
	modulo := sum % 10
	last := digit(str[10])
	return (modulo == 0 && last == 0) || last == 10-modulo
}

var esDNI = jsre.New(`^[0-9X-Z][0-9]{7}[TRWAGMYFPDXBNJZSQVHLCKE]$`, "")

func es(str string) bool {
	s := jsval.ToUpper(jsval.Trim(str))
	if !esDNI.Test(s) {
		return false
	}
	head := s[:len(s)-1]
	switch head[0] {
	case 'X':
		head = "0" + head[1:]
	case 'Y':
		head = "1" + head[1:]
	case 'Z':
		head = "2" + head[1:]
	}
	n, _ := strconv.Atoi(head)
	return strings.HasSuffix(s, string("TRWAGMYFPDXBNJZSQVHLCKE"[n%23]))
}

var fiRe = jsre.New(`^\d{6}[\-A\+]\d{3}[0-9ABCDEFHJKLMNPRSTUVWXY]{1}$`, "")

func fi(str string) bool {
	if jsval.Len(str) != 11 || !fiRe.Test(str) {
		return false
	}
	id := jsval.ParseInt(str[:6], 10)*1000 + jsval.ParseInt(str[7:10], 10)
	return string("0123456789ABCDEFHJKLMNPRSTUVWXY"[int(id)%31]) == str[10:11]
}

var inRe = jsre.New(`^[1-9]\d{3}\s?\d{4}\s?\d{4}$`, "")

func in(str string) bool {
	s := jsval.Trim(str)
	if !inRe.Test(s) {
		return false
	}
	var digits strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			digits.WriteByte(s[i])
		}
	}
	return lib_util_algorithms.VerhoeffCheck(digits.String())
}

var irRe = jsre.New(`^\d{10}$`, "")

func ir(str string) bool {
	if !irRe.Test(str) {
		return false
	}
	if jsval.ParseInt(str[3:9], 10) == 0 {
		return false
	}
	last := digit(str[9])
	sum := 0
	for i := 0; i < 9; i++ {
		sum += digit(str[i]) * (10 - i)
	}
	sum %= 11
	return (sum < 2 && last == sum) || (sum >= 2 && last == 11-sum)
}

var itRe = jsre.New(`C[A-Z]\d{5}[A-Z]{2}`, "is")

func it(str string) bool {
	if jsval.Len(str) != 9 || str == "CA00000AA" {
		return false
	}
	return itRe.Test(str)
}

func no(str string) bool {
	s := jsval.Trim(str)
	if len(s) != 11 || !isDigits(s) || s == "00000000000" {
		return false
	}
	f := make([]int, 11)
	for i := range f {
		f[i] = digit(s[i])
	}
	k1 := (11 - (3*f[0]+7*f[1]+6*f[2]+1*f[3]+8*f[4]+9*f[5]+4*f[6]+5*f[7]+2*f[8])%11) % 11
	k2 := (11 - (5*f[0]+4*f[1]+3*f[2]+2*f[3]+7*f[4]+6*f[5]+5*f[6]+4*f[7]+3*f[8]+2*k1)%11) % 11
	return k1 == f[9] && k2 == f[10]
}

var thRe = jsre.New(`^[1-8]\d{12}$`, "")

func th(str string) bool {
	if !thRe.Test(str) {
		return false
	}
	sum := 0
	for i := 0; i < 12; i++ {
		sum += digit(str[i]) * (13 - i)
	}
	return str[12:13] == strconv.Itoa((11-sum%11)%10)
}

var lkOld = jsre.New(`^[1-9]\d{8}[vx]$`, "i")
var lkNew = jsre.New(`^[1-9]\d{11}$`, "i")

func lk(str string) bool {
	n := jsval.Len(str)
	return (n == 10 && lkOld.Test(str)) || (n == 12 && lkNew.Test(str))
}

var heRe = jsre.New(`^\d{9}$`, "")

func he(str string) bool {
	s := jsval.Trim(str)
	if !heRe.Test(s) {
		return false
	}
	sum := 0
	for i := 0; i < len(s); i++ {
		inc := digit(s[i]) * (i%2 + 1)
		if inc > 9 {
			inc -= 9
		}
		sum += inc
	}
	return sum%10 == 0
}

func trimmedMatch(re *jsre.Re) func(string) bool {
	return func(str string) bool { return re.Test(jsval.Trim(str)) }
}

var arLY = trimmedMatch(jsre.New(`^(1|2)\d{11}$`, ""))
var arTN = trimmedMatch(jsre.New(`^\d{8}$`, ""))
var pk = trimmedMatch(jsre.New(`^[1-7][0-9]{4}-[0-9]{7}-[1-9]$`, ""))

var provinces = map[string]bool{}

func init() {
	for _, p := range strings.Fields("11 12 13 14 15 21 22 23 31 32 33 34 35 36 37 41 42 43 44 45 46 50 51 52 53 54 61 62 63 64 65 71 81 82 91") {
		provinces[p] = true
	}
}

func checkBirthDayCode(code string) bool {
	yyyy := int(jsval.ParseInt(code[0:4], 10))
	mm := int(jsval.ParseInt(code[4:6], 10))
	dd := int(jsval.ParseInt(code[6:], 10))
	if yyyy < 100 {
		yyyy += 1900
	}
	x := time.Date(yyyy, time.Month(mm), dd, 0, 0, 0, 0, time.Local)
	if x.After(time.Now()) {
		return false
	}
	return x.Year() == int(jsval.ParseInt(code[0:4], 10)) && int(x.Month()) == mm && x.Day() == dd
}

var cn15 = jsre.New(`^[1-9]\d{7}((0[1-9])|(1[0-2]))((0[1-9])|([1-2][0-9])|(3[0-1]))\d{3}$`, "")
var cn18 = jsre.New(`^[1-9]\d{5}[1-9]\d{3}((0[1-9])|(1[0-2]))((0[1-9])|([1-2][0-9])|(3[0-1]))\d{3}(\d|x|X)$`, "")
var cnAny = jsre.New(`^\d{15}|(\d{17}(\d|x|X))$`, "")

func cn(str string) bool {
	if !cnAny.Test(str) {
		return false
	}
	if jsval.Len(str) == 15 {
		return cn15.Test(str) && provinces[str[:2]] && checkBirthDayCode("19"+str[6:12])
	}
	if !cn18.Test(str) || !provinces[str[:2]] || !checkBirthDayCode(str[6:14]) {
		return false
	}
	powers := []int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}
	parityBit := []string{"1", "0", "X", "9", "8", "7", "6", "5", "4", "3", "2"}
	power := 0
	for i := 0; i < 17; i++ {
		power += digit(str[i]) * powers[i]
	}
	return parityBit[power%11] == strings.ToUpper(str[17:18])
}

var hkRe = jsre.New(`^[A-Z]{1,2}[0-9]{6}((\([0-9A]\))|(\[[0-9A]\])|([0-9A]))$`, "")
var hkBrackets = jsre.New(`\[|\]|\(|\)`, "")

func hk(str string) bool {
	s := jsval.ToUpper(jsval.Trim(str))
	if !hkRe.Test(s) {
		return false
	}
	s = hkBrackets.ReplaceAll(s, "")
	if len(s) == 8 {
		s = "3" + s
	}
	sum := 0
	for i := 0; i <= 7; i++ {
		v := 0
		if s[i] >= '0' && s[i] <= '9' {
			v = digit(s[i])
		} else {
			v = (int(s[i]) - 55) % 11
		}
		sum += v * (9 - i)
	}
	sum %= 11
	conv := ""
	switch sum {
	case 0:
		conv = "0"
	case 1:
		conv = "A"
	default:
		conv = strconv.Itoa(11 - sum)
	}
	return conv == s[len(s)-1:]
}

var twCodes = map[byte]int{'A': 10, 'B': 11, 'C': 12, 'D': 13, 'E': 14, 'F': 15, 'G': 16, 'H': 17, 'I': 34, 'J': 18, 'K': 19, 'L': 20, 'M': 21, 'N': 22, 'O': 35, 'P': 23, 'Q': 24, 'R': 25, 'S': 26, 'T': 27, 'U': 28, 'V': 29, 'W': 32, 'X': 30, 'Y': 31, 'Z': 33}
var twRe = jsre.New(`^[A-Z][0-9]{9}$`, "")

func tw(str string) bool {
	s := jsval.ToUpper(jsval.Trim(str))
	if !twRe.Test(s) {
		return false
	}
	code := twCodes[s[0]]
	sum := (code%10)*9 + code/10
	for i := 1; i <= 8; i++ {
		sum += digit(s[i]) * (9 - i)
	}
	return (10-sum%10-digit(s[9]))%10 == 0
}

var validators = []struct {
	key string
	fn  func(string) bool
}{
	{"PL", pl}, {"ES", es}, {"FI", fi}, {"IN", in}, {"IR", ir}, {"IT", it}, {"NO", no}, {"TH", th}, {"LK", lk},
	{"he-IL", he}, {"ar-LY", arLY}, {"ar-TN", arTN}, {"zh-CN", cn}, {"zh-HK", hk}, {"zh-TW", tw}, {"PK", pk},
}

// IsIdentityCard reports whether str is a national identity number of the locale; locale "any" tries every locale.
func IsIdentityCard(str any, locale ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	key := "undefined"
	if len(locale) > 0 {
		key = jsval.ToString(locale[0])
	}
	for _, v := range validators {
		if v.key == key {
			return v.fn(s), nil
		}
	}
	if len(locale) > 0 {
		if l, ok := locale[0].(string); ok && l == "any" {
			for _, v := range validators {
				if v.fn(s) {
					return true, nil
				}
			}
			return false, nil
		}
	}
	return false, jserr.Error{Msg: "Invalid locale '" + key + "'"}
}
