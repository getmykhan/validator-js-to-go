// Package lib_istaxid ports src/lib/isTaxID.js.
package lib_istaxid

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"validator/jserr"
	"validator/jsval"
	"validator/lib_isdate"
	"validator/lib_util_algorithms"
	"validator/lib_util_assertString"
)

// sp is the JS \s class.
const sp = `\t\n\v\f\r \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

// ---- helpers ----

// slice is String.prototype.slice(a, b) for non-negative bounds on ASCII text.
func slice(s string, a, b int) string {
	if b > len(s) {
		b = len(s)
	}
	if a > len(s) {
		a = len(s)
	}
	if a >= b {
		return ""
	}
	return s[a:b]
}

// atoi parses a string of ASCII digits (callers only pass digits).
func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// pInt is JS parseInt(s, 10) with NaN for no digits.
func pInt(s string) float64 {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	start := i
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	ds := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == ds {
		return math.NaN()
	}
	f, _ := strconv.ParseFloat(s[start:i], 64)
	return f
}

func digitsOf(s string) []int {
	out := make([]int, len(s))
	for i := 0; i < len(s); i++ {
		out[i] = int(s[i] - '0')
	}
	return out
}

func floats(d []int) []float64 {
	out := make([]float64, len(d))
	for i, x := range d {
		out[i] = float64(x)
	}
	return out
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

func isDate(date, format string) bool {
	ok, _ := lib_isdate.IsDate(date, format)
	return ok
}

// stripFirstNonWord is s.replace(/\W/, ”).
func stripFirstNonWord(s string) string {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_') {
			return s[:i] + s[i+1:]
		}
	}
	return s
}

func upper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
	}
	return string(b)
}

// insertZero is the "add missing zero" step for three-character years.
func insertZero(y string) string {
	if len(y) == 3 {
		return y[:2] + "0" + y[2:]
	}
	return y
}

// ---- locale checks ----

func bgBgCheck(tin string) bool {
	cy := slice(tin, 0, 2)
	month := atoi(slice(tin, 2, 4))
	if month > 40 {
		month -= 40
		cy = "20" + cy
	} else if month > 20 {
		month -= 20
		cy = "18" + cy
	} else {
		cy = "19" + cy
	}
	if !isDate(cy+"/"+pad2(month)+"/"+slice(tin, 4, 6), "YYYY/MM/DD") {
		return false
	}
	d := digitsOf(tin)
	mult := []int{2, 4, 8, 5, 10, 9, 7, 3, 6}
	checksum := 0
	for i, m := range mult {
		checksum += d[i] * m
	}
	if checksum%11 == 10 {
		checksum = 0
	} else {
		checksum = checksum % 11
	}
	return checksum == d[9]
}

func isCanadianSIN(input string) bool {
	d := digitsOf(input)
	var chars []int
	for i := 0; i < len(d); i += 2 {
		chars = append(chars, d[i])
	}
	for i := 1; i < len(d); i += 2 {
		for _, c := range strconv.Itoa(d[i] * 2) {
			chars = append(chars, int(c-'0'))
		}
	}
	total := 0
	for _, c := range chars {
		total += c
	}
	return total%10 == 0
}

func csCzCheck(tin string) bool {
	tin = stripFirstNonWord(tin)
	fy := atoi(slice(tin, 0, 2))
	var fys string
	if len(tin) == 10 {
		if fy < 54 {
			fys = "20" + strconv.Itoa(fy)
		} else {
			fys = "19" + strconv.Itoa(fy)
		}
	} else {
		if slice(tin, 6, len(tin)) == "000" {
			return false
		}
		if fy < 54 {
			fys = "19" + strconv.Itoa(fy)
		} else {
			return false
		}
	}
	fys = insertZero(fys)
	month := atoi(slice(tin, 2, 4))
	if month > 50 {
		month -= 50
	}
	if month > 20 {
		if atoi(fys) < 2004 {
			return false
		}
		month -= 20
	}
	if !isDate(fys+"/"+pad2(month)+"/"+slice(tin, 4, 6), "YYYY/MM/DD") {
		return false
	}
	if len(tin) == 10 {
		if atoi(tin)%11 != 0 {
			checkdigit := atoi(slice(tin, 0, 9)) % 11
			if atoi(fys) < 1986 && checkdigit == 10 {
				if atoi(slice(tin, 9, len(tin))) != 0 {
					return false
				}
			} else {
				return false
			}
		}
	}
	return true
}

func deAtCheck(tin string) bool { return lib_util_algorithms.LuhnCheck(tin) }

func deDeCheck(tin string) bool {
	d := digitsOf(tin)
	var occ []string
	for i := 0; i < len(d)-1; i++ {
		s := ""
		for j := 0; j < len(d)-1; j++ {
			if d[i] == d[j] {
				s += strconv.Itoa(j)
			}
		}
		occ = append(occ, s)
	}
	var f []string
	for _, o := range occ {
		if len(o) > 1 {
			f = append(f, o)
		}
	}
	if len(f) != 2 && len(f) != 3 {
		return false
	}
	if len(f[0]) == 3 {
		loc := digitsOf(f[0])
		recurrent := 0
		for i := 0; i < len(loc)-1; i++ {
			if loc[i]+1 == loc[i+1] {
				recurrent++
			}
		}
		if recurrent == 2 {
			return false
		}
	}
	return lib_util_algorithms.Iso7064Check(tin)
}

func dkDkCheck(tin string) bool {
	tin = stripFirstNonWord(tin)
	year := atoi(slice(tin, 4, 6))
	ys := strconv.Itoa(year)
	var full string
	switch slice(tin, 6, 7) {
	case "0", "1", "2", "3":
		full = "19" + ys
	case "4", "9":
		if year < 37 {
			full = "20" + ys
		} else {
			full = "19" + ys
		}
	default:
		if year < 58 {
			full = "20" + ys
		} else {
			full = "18" + ys
		}
	}
	full = insertZero(full)
	if !isDate(full+"/"+slice(tin, 2, 4)+"/"+slice(tin, 0, 2), "YYYY/MM/DD") {
		return false
	}
	d := digitsOf(tin)
	checksum := 0
	weight := 4
	for i := 0; i < 9; i++ {
		checksum += d[i] * weight
		weight--
		if weight == 1 {
			weight = 7
		}
	}
	checksum %= 11
	if checksum == 1 {
		return false
	}
	if checksum == 0 {
		return d[9] == 0
	}
	return d[9] == 11-checksum
}

func elCyCheck(tin string) bool {
	d := digitsOf(slice(tin, 0, 8))
	checksum := 0
	for i := 1; i < len(d); i += 2 {
		checksum += d[i]
	}
	for i := 0; i < len(d); i += 2 {
		if d[i] < 2 {
			checksum += 1 - d[i]
		} else {
			checksum += 2*(d[i]-2) + 5
			if d[i] > 4 {
				checksum += 2
			}
		}
	}
	return string(rune(checksum%26+65)) == slice(tin, 8, 9)
}

func elGrCheck(tin string) bool {
	d := digitsOf(tin)
	checksum := 0
	for i := 0; i < 8; i++ {
		checksum += d[i] * (1 << uint(8-i))
	}
	return (checksum%11)%10 == d[8]
}

func enIeCheck(tin string) bool {
	checksum := lib_util_algorithms.ReverseMultiplyAndSum(floats(digitsOf(slice(tin, 0, 7))), 8)
	if len(tin) == 9 && tin[8] != 'W' {
		checksum += float64(int(tin[8])-64) * 9
	}
	checksum = math.Mod(checksum, 23)
	c := upper(slice(tin, 7, 8))
	if checksum == 0 {
		return c == "W"
	}
	return c == string(rune(64+int(checksum)))
}

var enUsPrefixes = map[string]bool{}

func init() {
	lists := [][]string{
		{"10", "12"},
		{"60", "67"},
		{"50", "53"},
		{"01", "02", "03", "04", "05", "06", "11", "13", "14", "16", "21", "22", "23", "25", "34", "51", "52", "54", "55", "56", "57", "58", "59", "65"},
		{"30", "32", "35", "36", "37", "38", "61"},
		{"15", "24"},
		{"20", "26", "27", "45", "46", "47"},
		{"40", "44"},
		{"94", "95"},
		{"80", "90"},
		{"33", "39", "41", "42", "43", "46", "48", "62", "63", "64", "66", "68", "71", "72", "73", "74", "75", "76", "77", "81", "82", "83", "84", "85", "86", "87", "88", "91", "92", "93", "98", "99"},
		{"31"},
	}
	for _, l := range lists {
		for _, p := range l {
			enUsPrefixes[p] = true
		}
	}
}

func enUsCheck(tin string) bool { return enUsPrefixes[slice(tin, 0, 2)] }

func esArCheck(tin string) bool {
	// The format regex is unanchored, but any input longer than 11 UTF-16 units reads
	// digits[-1] (undefined), which turns the sum into NaN and never matches.
	if jsval.Len(tin) != 11 {
		return false
	}
	d := digitsOf(tin[:10])
	digit := int(tin[10] - '0')
	accum := 0
	for i := 0; i < 10; i++ {
		accum += d[9-i] * (2 + i%6)
	}
	verif := 11 - accum%11
	if verif == 11 {
		verif = 0
	} else if verif == 10 {
		verif = 9
	}
	return digit == verif
}

func esEsCheck(tin string) bool {
	up := upper(tin)
	chars := strings.Split(up, "")
	if math.IsNaN(pInt(chars[0])) && len(chars) > 1 {
		lead := "0"
		switch chars[0] {
		case "Y":
			lead = "1"
		case "Z":
			lead = "2"
		}
		chars[0] = lead
	} else {
		for len(chars) < 9 {
			chars = append([]string{"0"}, chars...)
		}
	}
	lookup := "TRWAGMYFPDXBNJZSQVHLCKE"
	joined := strings.Join(chars, "")
	checksum := math.Mod(pInt(slice(joined, 0, 8)), 23)
	if math.IsNaN(checksum) || len(joined) < 9 {
		return false
	}
	return joined[8] == lookup[int(checksum)]
}

func etEeCheck(tin string) bool {
	fy := slice(tin, 1, 3)
	switch slice(tin, 0, 1) {
	case "1", "2":
		fy = "18" + fy
	case "3", "4":
		fy = "19" + fy
	default:
		fy = "20" + fy
	}
	if !isDate(fy+"/"+slice(tin, 3, 5)+"/"+slice(tin, 5, 7), "YYYY/MM/DD") {
		return false
	}
	d := digitsOf(tin)
	checksum := 0
	weight := 1
	for i := 0; i < 10; i++ {
		checksum += d[i] * weight
		weight++
		if weight == 10 {
			weight = 1
		}
	}
	if checksum%11 == 10 {
		checksum = 0
		weight = 3
		for i := 0; i < 10; i++ {
			checksum += d[i] * weight
			weight++
			if weight == 10 {
				weight = 1
			}
		}
		if checksum%11 == 10 {
			return d[10] == 0
		}
	}
	return checksum%11 == d[10]
}

func fiFiCheck(tin string) bool {
	fy := slice(tin, 4, 6)
	switch slice(tin, 6, 7) {
	case "+":
		fy = "18" + fy
	case "-":
		fy = "19" + fy
	default:
		fy = "20" + fy
	}
	if !isDate(fy+"/"+slice(tin, 2, 4)+"/"+slice(tin, 0, 2), "YYYY/MM/DD") {
		return false
	}
	checksum := atoi(slice(tin, 0, 6)+slice(tin, 7, 10)) % 31
	last := slice(tin, 10, len(tin))
	if checksum < 10 {
		return float64(checksum) == pInt(last)
	}
	checksum -= 10
	letters := []string{"A", "B", "C", "D", "E", "F", "H", "J", "K", "L", "M", "N", "P", "R", "S", "T", "U", "V", "W", "X", "Y"}
	return letters[checksum] == last
}

func frBeCheck(tin string) bool {
	if slice(tin, 2, 4) != "00" || slice(tin, 4, 6) != "00" {
		if !isDate(slice(tin, 0, 2)+"/"+slice(tin, 2, 4)+"/"+slice(tin, 4, 6), "YY/MM/DD") {
			return false
		}
	}
	checksum := 97 - atoi(slice(tin, 0, 9))%97
	cd := atoi(slice(tin, 9, 11))
	if checksum != cd {
		checksum = 97 - atoi("2"+slice(tin, 0, 9))%97
		if checksum != cd {
			return false
		}
	}
	return true
}

var spaceRe = regexp.MustCompile(`[` + sp + `]`)

func frFrCheck(tin string) bool {
	tin = spaceRe.ReplaceAllString(tin, "")
	checksum := atoi(slice(tin, 0, 10)) % 511
	cd := atoi(slice(tin, 10, 13))
	return checksum == cd
}

func frLuCheck(tin string) bool {
	if !isDate(slice(tin, 0, 4)+"/"+slice(tin, 4, 6)+"/"+slice(tin, 6, 8), "YYYY/MM/DD") {
		return false
	}
	if !lib_util_algorithms.LuhnCheck(slice(tin, 0, 12)) {
		return false
	}
	return lib_util_algorithms.VerhoeffCheck(slice(tin, 0, 11) + slice(tin, 12, 13))
}

func hrHrCheck(tin string) bool { return lib_util_algorithms.Iso7064Check(tin) }

func huHuCheck(tin string) bool {
	d := digitsOf(tin)
	checksum := 8
	for i := 1; i < 9; i++ {
		checksum += d[i] * (i + 1)
	}
	return checksum%11 == d[9]
}

func itItNameCheck(name []byte) bool {
	vowel, x := false, false
	for i := 0; i < 3; i++ {
		isV := strings.IndexByte("AEIOU", name[i]) >= 0
		if !vowel && isV {
			vowel = true
		} else if !x && vowel && name[i] == 'X' {
			x = true
		} else if i > 0 {
			if vowel && !x {
				if !isV {
					return false
				}
			}
			if x {
				if name[i] != 'X' {
					return false
				}
			}
		}
	}
	return true
}

var itOddConvert = [26]int{1, 0, 5, 7, 9, 13, 15, 17, 19, 21, 2, 4, 18, 20, 11, 3, 6, 8, 12, 14, 16, 10, 22, 25, 24, 23}

func itItCheck(tin string) bool {
	chars := []byte(upper(tin))
	if !itItNameCheck(chars[0:3]) || !itItNameCheck(chars[3:6]) {
		return false
	}
	numReplace := map[byte]byte{'L': '0', 'M': '1', 'N': '2', 'P': '3', 'Q': '4', 'R': '5', 'S': '6', 'T': '7', 'U': '8', 'V': '9'}
	for _, i := range []int{6, 7, 9, 10, 12, 13, 14} {
		if r, ok := numReplace[chars[i]]; ok {
			chars[i] = r
		}
	}
	monthReplace := map[byte]string{'A': "01", 'B': "02", 'C': "03", 'D': "04", 'E': "05", 'H': "06", 'L': "07", 'M': "08", 'P': "09", 'R': "10", 'S': "11", 'T': "12"}
	month := monthReplace[chars[8]]
	day := atoi(string(chars[9:11]))
	if day > 40 {
		day -= 40
	}
	if !isDate(string(chars[6:8])+"/"+month+"/"+pad2(day), "YY/MM/DD") {
		return false
	}
	checksum := 0
	for i := 1; i < len(chars)-1; i += 2 {
		c := chars[i]
		if c >= '0' && c <= '9' {
			checksum += int(c - '0')
		} else {
			checksum += int(c) - 65
		}
	}
	for i := 0; i < len(chars)-1; i += 2 {
		c := chars[i]
		switch {
		case c >= 'A' && c <= 'Z':
			checksum += itOddConvert[c-'A']
		case c == '0':
			checksum += 1
		case c == '1':
			checksum += 0
		default:
			m := int(c - '0')
			v := 2*m + 1
			if m > 4 {
				v += 2
			}
			checksum += v
		}
	}
	return byte(65+checksum%26) == chars[15]
}

func lvLvCheck(tin string) bool {
	tin = stripFirstNonWord(tin)
	day := slice(tin, 0, 2)
	if day != "32" {
		month := slice(tin, 2, 4)
		if month != "00" {
			fy := slice(tin, 4, 6)
			switch slice(tin, 6, 7) {
			case "0":
				fy = "18" + fy
			case "1":
				fy = "19" + fy
			default:
				fy = "20" + fy
			}
			if !isDate(fy+"/"+slice(tin, 2, 4)+"/"+day, "YYYY/MM/DD") {
				return false
			}
		}
		d := digitsOf(tin)
		checksum := 1101
		lookup := []int{1, 6, 3, 7, 9, 10, 5, 8, 4, 2}
		for i := 0; i < len(tin)-1; i++ {
			checksum -= d[i] * lookup[i]
		}
		return d[10] == (checksum%11)%10
	}
	return true
}

func mtMtCheck(tin string) bool {
	if len(tin) != 9 {
		chars := strings.Split(upper(tin), "")
		for len(chars) < 8 {
			chars = append([]string{"0"}, chars...)
		}
		if len(tin) > 7 && (tin[7] == 'A' || tin[7] == 'P') {
			if pInt(chars[6]) == 0 {
				return false
			}
		} else {
			joined := strings.Join(chars, "")
			first := pInt(slice(joined, 0, 5))
			if first > 32000 {
				return false
			}
			second := pInt(slice(joined, 5, 7))
			if first == second {
				return false
			}
		}
	}
	return true
}

func nlNlCheck(tin string) bool {
	d := digitsOf(tin)
	return math.Mod(lib_util_algorithms.ReverseMultiplyAndSum(floats(d[:8]), 9), 11) == float64(d[8])
}

func plPlCheck(tin string) bool {
	d := digitsOf(tin)
	if len(tin) == 10 {
		lookup := []int{6, 5, 7, 2, 3, 4, 5, 6, 7}
		checksum := 0
		for i, l := range lookup {
			checksum += d[i] * l
		}
		checksum %= 11
		if checksum == 10 {
			return false
		}
		return checksum == d[9]
	}
	fy := slice(tin, 0, 2)
	month := atoi(slice(tin, 2, 4))
	if month > 80 {
		fy = "18" + fy
		month -= 80
	} else if month > 60 {
		fy = "22" + fy
		month -= 60
	} else if month > 40 {
		fy = "21" + fy
		month -= 40
	} else if month > 20 {
		fy = "20" + fy
		month -= 20
	} else {
		fy = "19" + fy
	}
	if !isDate(fy+"/"+pad2(month)+"/"+slice(tin, 4, 6), "YYYY/MM/DD") {
		return false
	}
	checksum := 0
	multiplier := 1
	for i := 0; i < len(tin)-1; i++ {
		checksum += (d[i] * multiplier) % 10
		multiplier += 2
		if multiplier > 10 {
			multiplier = 1
		} else if multiplier == 5 {
			multiplier += 2
		}
	}
	checksum = (10 - checksum%10) % 10
	return checksum == d[10]
}

func ptBrCheck(tin string) bool {
	// Strip CPF formatting (XXX.XXX.XXX-XX)
	tin = strings.NewReplacer(".", "", "-", "", "/", "").Replace(tin)
	d := digitsOf(tin)
	if len(tin) == 11 {
		if tin == "11111111111" || tin == "22222222222" || tin == "33333333333" || tin == "44444444444" ||
			tin == "55555555555" || tin == "66666666666" || tin == "77777777777" || tin == "88888888888" ||
			tin == "99999999999" || tin == "00000000000" {
			return false
		}
		sum := 0
		for i := 1; i <= 9; i++ {
			sum += d[i-1] * (11 - i)
		}
		rem := (sum * 10) % 11
		if rem == 10 {
			rem = 0
		}
		if rem != d[9] {
			return false
		}
		sum = 0
		for i := 1; i <= 10; i++ {
			sum += d[i-1] * (12 - i)
		}
		rem = (sum * 10) % 11
		if rem == 10 {
			rem = 0
		}
		return rem == d[10]
	}
	return validateCnpj(tin)
}

// cnpjCharToValue is the ASCII code minus 48: digits map to 0-9, letters A-Z to 17-42.
func cnpjCharToValue(c byte) int {
	return int(c) - 48
}

// validateCnpj checks numeric and alphanumeric CNPJs (module 11, weights 2-9).
func validateCnpj(cnpj string) bool {
	up := strings.ToUpper(cnpj)
	if len(up) != 14 {
		return false
	}
	same := true
	for i := 1; i < len(up); i++ {
		if up[i] != up[0] {
			same = false
		}
	}
	if same {
		return false
	}
	ident := up[:12]
	dv := func(first int, extra int) int {
		sum := 0
		weight := first
		for i := 0; i < 12; i++ {
			sum += cnpjCharToValue(ident[i]) * weight
			if weight == 2 {
				weight = 9
			} else {
				weight--
			}
		}
		sum += extra
		if r := sum % 11; r >= 2 {
			return 11 - r
		}
		return 0
	}
	first := dv(5, 0)
	if first != int(up[12]-'0') {
		return false
	}
	return dv(6, first*2) == int(up[13]-'0')
}

func ptPtCheck(tin string) bool {
	d := digitsOf(tin)
	checksum := 11 - int(math.Mod(lib_util_algorithms.ReverseMultiplyAndSum(floats(d[:8]), 9), 11))
	if checksum > 9 {
		return d[8] == 0
	}
	return checksum == d[8]
}

func roRoCheck(tin string) bool {
	if slice(tin, 0, 4) != "9000" {
		fy := slice(tin, 1, 3)
		switch tin[0] {
		case '1', '2':
			fy = "19" + fy
		case '3', '4':
			fy = "18" + fy
		case '5', '6':
			fy = "20" + fy
		}
		date := fy + "/" + slice(tin, 3, 5) + "/" + slice(tin, 5, 7)
		if len(date) == 8 {
			if !isDate(date, "YY/MM/DD") {
				return false
			}
		} else if !isDate(date, "YYYY/MM/DD") {
			return false
		}
		d := digitsOf(tin)
		mult := []int{2, 7, 9, 1, 4, 6, 3, 5, 8, 2, 7, 9}
		checksum := 0
		for i, m := range mult {
			checksum += d[i] * m
		}
		if checksum%11 == 10 {
			return d[12] == 1
		}
		return d[12] == checksum%11
	}
	return true
}

func skSkCheck(tin string) bool {
	if len(tin) == 9 {
		tin = stripFirstNonWord(tin)
		if slice(tin, 6, len(tin)) == "000" {
			return false
		}
		fy := atoi(slice(tin, 0, 2))
		if fy > 53 {
			return false
		}
		var fys string
		if fy < 10 {
			fys = "190" + strconv.Itoa(fy)
		} else {
			fys = "19" + strconv.Itoa(fy)
		}
		month := atoi(slice(tin, 2, 4))
		if month > 50 {
			month -= 50
		}
		if !isDate(fys+"/"+pad2(month)+"/"+slice(tin, 4, 6), "YYYY/MM/DD") {
			return false
		}
	}
	return true
}

func slSiCheck(tin string) bool {
	d := digitsOf(tin)
	checksum := 11 - int(math.Mod(lib_util_algorithms.ReverseMultiplyAndSum(floats(d[:7]), 8), 11))
	if checksum == 10 {
		return d[7] == 0
	}
	return checksum == d[7]
}

func svSeCheck(tin string) bool {
	tinCopy := tin
	if len(tin) > 11 {
		tinCopy = tinCopy[2:]
	}
	month := slice(tinCopy, 2, 4)
	day := atoi(slice(tinCopy, 4, 6))
	var fy string
	if len(tin) > 11 {
		fy = slice(tin, 0, 4)
	} else {
		fy = slice(tin, 0, 2)
		if len(tin) == 11 && day < 60 {
			cy := time.Now().Year()
			century := cy / 100
			if tin[6] == '-' {
				if atoi(strconv.Itoa(century)+fy) > cy {
					fy = strconv.Itoa(century-1) + fy
				} else {
					fy = strconv.Itoa(century) + fy
				}
			} else {
				fy = strconv.Itoa(century-1) + fy
				if cy-atoi(fy) < 100 {
					return false
				}
			}
		}
	}
	if day > 60 {
		day -= 60
	}
	date := fy + "/" + month + "/" + pad2(day)
	if len(date) == 8 {
		if !isDate(date, "YY/MM/DD") {
			return false
		}
	} else if !isDate(date, "YYYY/MM/DD") {
		return false
	}
	return lib_util_algorithms.LuhnCheck(stripFirstNonWord(tin))
}

func ukUaCheck(tin string) bool {
	d := digitsOf(tin)
	mult := []int{-1, 5, 7, 9, 4, 6, 10, 5, 7}
	checksum := 0
	for i, m := range mult {
		checksum += d[i] * m
	}
	if checksum%11 == 10 {
		return d[9] == 0
	}
	return d[9] == checksum%11
}

// ---- format tables ----

func re(p string) func(string) bool {
	r := regexp.MustCompile(p)
	return r.MatchString
}

func isDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isAsciiLetter(c byte) bool { return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' }

// enGbFormat is /^\d{10}$|^(?!GB|NK|TN|ZZ)(?![DFIQUV])[A-Z](?![DFIQUVO])[A-Z]\d{6}[ABCD ]$/i.
func enGbFormat(s string) bool {
	if len(s) == 10 && isDigits(s) {
		return true
	}
	if len(s) != 9 || !isAsciiLetter(s[0]) || !isAsciiLetter(s[1]) {
		return false
	}
	pre := upper(s[:2])
	if pre == "GB" || pre == "NK" || pre == "TN" || pre == "ZZ" {
		return false
	}
	if strings.IndexByte("DFIQUV", pre[0]) >= 0 || strings.IndexByte("DFIQUVO", pre[1]) >= 0 {
		return false
	}
	return isDigits(s[2:8]) && strings.IndexByte("ABCDabcd ", s[8]) >= 0
}

// mtMtFormat is /^\d{3,7}[APMGLHBZ]$|^([1-8])\1\d{7}$/i.
func mtMtFormat(s string) bool {
	n := len(s)
	if n >= 4 && n <= 8 && isDigits(s[:n-1]) && strings.IndexByte("APMGLHBZapmglhbz", s[n-1]) >= 0 {
		return true
	}
	return n == 9 && s[0] >= '1' && s[0] <= '8' && s[1] == s[0] && isDigits(s[2:])
}

const itL = `[L-NP-Vl-np-v0-9]`

var enInPattern = regexp.MustCompile(`^[A-Z]{3}[ABCFGHLJPT][A-Z][0-9]{4}[A-Z]$`)

// enInFormat is /^[A-Z]{3}[ABCFGHLJPT][A-Z](?!0000)[0-9]{4}[A-Z]$/; Go has no lookahead.
func enInFormat(s string) bool {
	return enInPattern.MatchString(s) && s[5:9] != "0000"
}

var taxIdFormat =map[string]func(string) bool{
	"bg-BG": re(`^[0-9]{10}$`),
	"cs-CZ": re(`^[0-9]{6}/{0,1}[0-9]{3,4}$`),
	"de-AT": re(`^[0-9]{9}$`),
	"de-DE": re(`^[1-9][0-9]{10}$`),
	"dk-DK": re(`^[0-9]{6}-{0,1}[0-9]{4}$`),
	"el-CY": re(`^[09][0-9]{7}[A-Z]$`),
	"el-GR": re(`^([0-4]|[7-9])[0-9]{8}$`),
	"en-CA": re(`^[0-9]{9}$`),
	"en-GB": enGbFormat,
	"en-IE": re(`^[0-9]{7}[A-Wa-w][A-IWa-iw]{0,1}$`),
	"en-IN": enInFormat,
	"en-US": re(`^[0-9]{2}[- ]{0,1}[0-9]{7}$`),
	"es-AR": re(`(20|23|24|27|30|33|34)[0-9]{8}[0-9]`),
	"es-ES": re(`^([0-9]{0,8}|[XYZKLMxyzklm][0-9]{7})[A-HJ-NP-TV-Za-hj-np-tv-z]$`),
	"et-EE": re(`^[1-6][0-9]{6}(00[1-9]|0[1-9][0-9]|[1-6][0-9]{2}|70[0-9]|710)[0-9]$`),
	"fi-FI": re(`^[0-9]{6}[-+Aa][0-9]{3}[0-9A-FHJ-NPR-Ya-fhj-npr-y]$`),
	"fr-BE": re(`^[0-9]{11}$`),
	"fr-FR": re(`^[0-3][0-9]{12}$|^[0-3][0-9][` + sp + `][0-9]{2}([` + sp + `][0-9]{3}){3}$`),
	"fr-LU": re(`^[0-9]{13}$`),
	"hr-HR": re(`^[0-9]{11}$`),
	"hu-HU": re(`^8[0-9]{9}$`),
	"it-IT": re(`^[A-Za-z]{6}` + itL + `{2}[A-EHLMPRSTa-ehlmprst]` + itL + `{2}[A-ILMZa-ilmz]` + itL + `{3}[A-Za-z]$`),
	"lv-LV": re(`^[0-9]{6}-{0,1}[0-9]{5}$`),
	"mt-MT": mtMtFormat,
	"nl-NL": re(`^[0-9]{9}$`),
	"pl-PL": re(`^[0-9]{10,11}$`),
	"pt-BR": re(`(?:^[0-9]{3}\.[0-9]{3}\.[0-9]{3}-[0-9]{2}$)|(?:^[0-9]{11}$)|(?:^[A-Za-z0-9]{12}[0-9]{2}$)`),
	"pt-PT": re(`^[0-9]{9}$`),
	"ro-RO": re(`^[0-9]{13}$`),
	"sk-SK": re(`^[0-9]{6}/{0,1}[0-9]{3,4}$`),
	"sl-SI": re(`^[1-9][0-9]{7}$`),
	"sv-SE": re(`^([0-9]{6}[-+]{0,1}[0-9]{4}|(18|19|20)[0-9]{6}[-+]{0,1}[0-9]{4})$`),
	"uk-UA": re(`^[0-9]{10}$`),
}

var taxIdCheck = map[string]func(string) bool{
	"bg-BG": bgBgCheck,
	"cs-CZ": csCzCheck,
	"de-AT": deAtCheck,
	"de-DE": deDeCheck,
	"dk-DK": dkDkCheck,
	"el-CY": elCyCheck,
	"el-GR": elGrCheck,
	"en-CA": isCanadianSIN,
	"en-IE": enIeCheck,
	"en-US": enUsCheck,
	"es-AR": esArCheck,
	"es-ES": esEsCheck,
	"et-EE": etEeCheck,
	"fi-FI": fiFiCheck,
	"fr-BE": frBeCheck,
	"fr-FR": frFrCheck,
	"fr-LU": frLuCheck,
	"hr-HR": hrHrCheck,
	"hu-HU": huHuCheck,
	"it-IT": itItCheck,
	"lv-LV": lvLvCheck,
	"mt-MT": mtMtCheck,
	"nl-NL": nlNlCheck,
	"pl-PL": plPlCheck,
	"pt-BR": ptBrCheck,
	"pt-PT": ptPtCheck,
	"ro-RO": roRoCheck,
	"sk-SK": skSkCheck,
	"sl-SI": slSiCheck,
	"sv-SE": svSeCheck,
	"uk-UA": ukUaCheck,
}

func init() {
	for _, al := range [][2]string{{"lb-LU", "fr-LU"}, {"lt-LT", "et-EE"}, {"nl-BE", "fr-BE"}, {"fr-CA", "en-CA"}} {
		taxIdFormat[al[0]] = taxIdFormat[al[1]]
		taxIdCheck[al[0]] = taxIdCheck[al[1]]
	}
}

const allSymbols = "-\\/!@#$%^&*()+=[]"

func sanitize(locale, s string) string {
	switch locale {
	case "de-AT", "fr-BE", "nl-BE":
		return strings.Map(func(r rune) rune {
			if strings.ContainsRune(allSymbols, r) {
				return -1
			}
			return r
		}, s)
	case "de-DE":
		return strings.Map(func(r rune) rune {
			if r == '/' || r == '\\' {
				return -1
			}
			return r
		}, s)
	}
	return s
}

// objectProto lists property names that `in` finds on a plain object through its prototype.
var objectProto = map[string]bool{
	"constructor": true, "hasOwnProperty": true, "isPrototypeOf": true, "propertyIsEnumerable": true,
	"toLocaleString": true, "toString": true, "valueOf": true, "__proto__": true,
	"__defineGetter__": true, "__defineSetter__": true, "__lookupGetter__": true, "__lookupSetter__": true,
}

// IsTaxID ports isTaxID(str, locale). locale is any JS value; an omitted argument is passed as "en-US".
func IsTaxID(str any, locale any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	key := jsval.ToString(locale)
	if objectProto[key] {
		return false, jserr.TypeError{Msg: "taxIdFormat[locale].test is not a function"}
	}
	format, ok := taxIdFormat[key]
	if !ok {
		return false, jserr.Error{Msg: "Invalid locale '" + key + "'"}
	}
	s = sanitize(key, s)
	if !format(s) {
		return false, nil
	}
	if check, ok := taxIdCheck[key]; ok {
		return check(s), nil
	}
	return true, nil
}
