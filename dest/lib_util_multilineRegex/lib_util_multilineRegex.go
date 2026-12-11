// Package lib_util_multilineRegex ports src/lib/util/multilineRegex.js.
package lib_util_multilineRegex

import (
	"strings"

	"github.com/dlclark/regexp2"
)

// MultilineRegexp joins parts and compiles them as an ECMAScript-style regexp. flags may hold i, m, s.
// An invalid pattern raises SyntaxError.
func MultilineRegexp(parts []string, flags string) (*regexp2.Regexp, error) {
	var opts regexp2.RegexOptions = regexp2.ECMAScript
	seen := map[rune]bool{}
	for _, f := range flags {
		if seen[f] {
			return nil, syntaxError{"Invalid flags"}
		}
		seen[f] = true
		switch f {
		case 'i':
			opts |= regexp2.IgnoreCase
		case 'm':
			opts |= regexp2.Multiline
		case 's':
			opts |= regexp2.Singleline
		case 'g', 'u', 'y', 'd':
		default:
			return nil, syntaxError{"Invalid flags"}
		}
	}
	re, err := regexp2.Compile(strings.Join(parts, ""), opts)
	if err != nil {
		return nil, syntaxError{err.Error()}
	}
	return re, nil
}

type syntaxError struct{ msg string }

func (e syntaxError) Error() string { return "SyntaxError: " + e.msg }
func (syntaxError) Kind() string    { return "SyntaxError" }
