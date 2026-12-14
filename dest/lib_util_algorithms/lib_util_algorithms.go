// Package lib_util_algorithms ports src/lib/util/algorithms.js.
package lib_util_algorithms

import (
	"unicode/utf16"

	"validator/jserr"
)

// digit is parseInt(c, 10) for one character; ok is false for NaN.
func digit(c byte) (int, bool) {
	if c >= '0' && c <= '9' {
		return int(c - '0'), true
	}
	return 0, false
}

// Iso7064Check validates str (check digit included) by ISO 7064 (MOD 11, 10).
// Input is ASCII digits; any other character makes the JS arithmetic NaN, which never matches.
func Iso7064Check(str string) bool {
	checkvalue := 10
	for i := 0; i < len(str)-1; i++ {
		d, ok := digit(str[i])
		if !ok {
			return false
		}
		if (d+checkvalue)%10 == 0 {
			checkvalue = (10 * 2) % 11
		} else {
			checkvalue = (((d + checkvalue) % 10) * 2) % 11
		}
	}
	if checkvalue == 1 {
		checkvalue = 0
	} else {
		checkvalue = 11 - checkvalue
	}
	if len(str) <= 10 {
		return false
	}
	d, ok := digit(str[10])
	return ok && checkvalue == d
}

// LuhnCheck validates str (check digit included) with the Luhn algorithm.
func LuhnCheck(str string) bool {
	checksum := 0
	second := false
	for i := len(str) - 1; i >= 0; i-- {
		d, ok := digit(str[i])
		if !ok {
			return false
		}
		if second {
			product := d * 2
			if product > 9 {
				checksum += product/10 + product%10
			} else {
				checksum += product
			}
		} else {
			checksum += d
		}
		second = !second
	}
	return checksum%10 == 0
}

// ReverseMultiplyAndSum sums digits[i] * (base - i).
func ReverseMultiplyAndSum(digits []float64, base float64) float64 {
	total := 0.0
	for i, d := range digits {
		total += d * (base - float64(i))
	}
	return total
}

var dTable = [10][10]int{
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
	{1, 2, 3, 4, 0, 6, 7, 8, 9, 5},
	{2, 3, 4, 0, 1, 7, 8, 9, 5, 6},
	{3, 4, 0, 1, 2, 8, 9, 5, 6, 7},
	{4, 0, 1, 2, 3, 9, 5, 6, 7, 8},
	{5, 9, 8, 7, 6, 0, 4, 3, 2, 1},
	{6, 5, 9, 8, 7, 1, 0, 4, 3, 2},
	{7, 6, 5, 9, 8, 2, 1, 0, 4, 3},
	{8, 7, 6, 5, 9, 3, 2, 1, 0, 4},
	{9, 8, 7, 6, 5, 4, 3, 2, 1, 0},
}

var pTable = [8][10]int{
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
	{1, 5, 7, 6, 2, 8, 3, 0, 9, 4},
	{5, 8, 0, 3, 7, 9, 6, 1, 4, 2},
	{8, 9, 1, 6, 0, 4, 3, 5, 2, 7},
	{9, 4, 5, 3, 1, 2, 6, 8, 7, 0},
	{4, 2, 8, 6, 5, 7, 3, 9, 0, 1},
	{2, 7, 9, 3, 8, 0, 6, 4, 1, 5},
	{7, 0, 4, 6, 9, 1, 3, 2, 5, 8},
}

// VerhoeffCheck validates a digit string with the Verhoeff algorithm.
func VerhoeffCheck(str string) bool {
	checksum := 0
	n := len(str)
	for i := 0; i < n; i++ {
		d, ok := digit(str[n-1-i])
		if !ok {
			return false
		}
		checksum = dTable[checksum][pTable[i%8][d]]
	}
	return checksum == 0
}

// VerhoeffCheckStrict is VerhoeffCheck with the JS failure mode: a non-digit makes the checksum
// undefined, so the next table lookup throws a TypeError; only a non-digit in the last
// iteration (the first character) just fails the comparison.
func VerhoeffCheckStrict(str string) (bool, error) {
	units := utf16.Encode([]rune(str))
	checksum := 0
	n := len(units)
	for i := 0; i < n; i++ {
		c := units[n-1-i]
		if c < '0' || c > '9' {
			if i < n-1 {
				return false, jserr.TypeError{Msg: "Cannot read properties of undefined (reading 'undefined')"}
			}
			return false, nil
		}
		checksum = dTable[checksum][pTable[i%8][int(c-'0')]]
	}
	return checksum == 0, nil
}
