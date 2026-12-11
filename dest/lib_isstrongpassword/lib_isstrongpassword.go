// Package lib_isstrongpassword ports src/lib/isStrongPassword.js.
package lib_isstrongpassword

import (
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

var upperCaseRegex = jsre.New(`^[A-Z]$`, "")
var lowerCaseRegex = jsre.New(`^[a-z]$`, "")
var numberRegex = jsre.New(`^[0-9]$`, "")
var symbolRegex = jsre.New(`^[-#!$@£%^&*()_+|~=`+"`"+`{}\[\]:";'<>?,.\/\\ ]$`, "")

var defaultOptions = map[string]any{
	"minLength":                 float64(8),
	"minLowercase":              float64(1),
	"minUppercase":              float64(1),
	"minNumbers":                float64(1),
	"minSymbols":                float64(1),
	"returnScore":               false,
	"pointsPerUnique":           float64(1),
	"pointsPerRepeat":           0.5,
	"pointsForContainingLower":  float64(10),
	"pointsForContainingUpper":  float64(10),
	"pointsForContainingNumber": float64(10),
	"pointsForContainingSymbol": float64(10),
}

type analysis struct {
	length, uniqueChars                                      float64
	uppercaseCount, lowercaseCount, numberCount, symbolCount float64
}

func analyze(password string) analysis {
	counts := map[string]float64{}
	for _, r := range password { // Array.from walks code points
		counts[string(r)]++
	}
	a := analysis{length: float64(jsval.Len(password)), uniqueChars: float64(len(counts))}
	for ch, n := range counts {
		switch {
		case upperCaseRegex.Test(ch):
			a.uppercaseCount += n
		case lowerCaseRegex.Test(ch):
			a.lowercaseCount += n
		case numberRegex.Test(ch):
			a.numberCount += n
		case symbolRegex.Test(ch):
			a.symbolCount += n
		}
	}
	return a
}

func num(o map[string]any, key string) float64 { return jsval.ToNumber(o[key]) }

// IsStrongPassword ports isStrongPassword(str, options = null): a bool, or the score when returnScore is set.
func IsStrongPassword(str any, opts ...any) (any, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return nil, err
	}
	a := analyze(str.(string))
	var given any
	if len(opts) > 0 {
		given = opts[0]
	}
	if !jsopt.Truthy(given) {
		given = map[string]any{}
	}
	o, err := jsopt.Merge([]any{given}, 0, defaultOptions)
	if err != nil {
		return nil, err
	}
	if jsopt.Truthy(o["returnScore"]) {
		points := a.uniqueChars * num(o, "pointsPerUnique")
		points += (a.length - a.uniqueChars) * num(o, "pointsPerRepeat")
		if a.lowercaseCount > 0 {
			points += num(o, "pointsForContainingLower")
		}
		if a.uppercaseCount > 0 {
			points += num(o, "pointsForContainingUpper")
		}
		if a.numberCount > 0 {
			points += num(o, "pointsForContainingNumber")
		}
		if a.symbolCount > 0 {
			points += num(o, "pointsForContainingSymbol")
		}
		return points, nil
	}
	return a.length >= num(o, "minLength") &&
		a.lowercaseCount >= num(o, "minLowercase") &&
		a.uppercaseCount >= num(o, "minUppercase") &&
		a.numberCount >= num(o, "minNumbers") &&
		a.symbolCount >= num(o, "minSymbols"), nil
}
