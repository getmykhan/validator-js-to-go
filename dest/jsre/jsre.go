// Package jsre runs ECMAScript regular expressions the way JS does: over UTF-16 code units.
// Patterns are written exactly as in the JS source; regexp2's ECMAScript mode supplies lookahead,
// backreferences and the JS meaning of \d \w \s.
package jsre

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/dlclark/regexp2"
)

// Re is a compiled JS regular expression (no g/y flag state).
type Re struct {
	re *regexp2.Regexp
	// Source and Flags are the pattern text and flags as written in the JS source.
	Source, Flags string
}

// Surrogate code units are shifted into the private-use area (+0x1800) in both the pattern and the
// input, because regexp2 cannot hold surrogate runes in a character class.
const shift = 0x1800

func shiftUnit(u rune) rune {
	if u >= 0xD800 && u <= 0xDFFF {
		return u + shift
	}
	return u
}

var surrogateEscape = regexp.MustCompile(`\\u([dD][89a-fA-F][0-9a-fA-F]{2})`)

// New compiles pattern with JS flags (i, m, s; g, u and y are ignored). It panics on a bad pattern.
func New(pattern, flags string) *Re {
	var opts regexp2.RegexOptions = regexp2.ECMAScript
	if strings.Contains(flags, "i") {
		opts |= regexp2.IgnoreCase
	}
	if strings.Contains(flags, "m") {
		opts |= regexp2.Multiline
	}
	if strings.Contains(flags, "s") {
		opts |= regexp2.Singleline
	}
	pattern = surrogateEscape.ReplaceAllStringFunc(pattern, func(m string) string {
		n, _ := strconv.ParseUint(m[2:], 16, 32)
		return fmt.Sprintf(`\u%04X`, shiftUnit(rune(n)))
	})
	return &Re{re: regexp2.MustCompile(translate(pattern, strings.Contains(flags, "s")), opts), Source: pattern, Flags: flags}
}

const jsSpace = `\u0009\u000a\u000b\u000c\u000d\u0020\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000\ufeff`

// translate rewrites the parts of a JS pattern where regexp2's ECMAScript mode differs from JS:
// \s covers the full JS whitespace set, and . excludes all four JS line terminators.
func translate(p string, dotAll bool) string {
	var b strings.Builder
	inClass := false
	rs := []rune(p)
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		switch {
		case c == '\\' && i+1 < len(rs):
			i++
			switch n := rs[i]; {
			case n == 's' && inClass:
				// JS reads a hyphen next to a class escape as a literal hyphen, not a range
				if cur := b.String(); strings.HasSuffix(cur, "-") && !strings.HasSuffix(cur, `\-`) && !strings.HasSuffix(cur, "[-") && !strings.HasSuffix(cur, "[^-") {
					b.Reset()
					b.WriteString(cur[:len(cur)-1] + `\-`)
				}
				b.WriteString(jsSpace)
				if i+2 < len(rs) && rs[i+1] == '-' && rs[i+2] != ']' {
					b.WriteString(`\-`)
					i++
				}
			case n == 's':
				b.WriteString("[" + jsSpace + "]")
			case n == 'S' && !inClass:
				b.WriteString("[^" + jsSpace + "]")
			default:
				b.WriteRune('\\')
				b.WriteRune(n)
			}
		case c == '[' && !inClass:
			inClass = true
			b.WriteRune(c)
		case c == ']' && inClass:
			inClass = false
			b.WriteRune(c)
		case c == '.' && !inClass && !dotAll:
			b.WriteString(`[^\n\r  ]`)
		default:
			b.WriteRune(c)
		}
	}
	return b.String()
}

// SyntaxError is a JS SyntaxError raised by an invalid dynamic pattern or flags.
type SyntaxError struct{ Msg string }

func (e SyntaxError) Error() string { return "SyntaxError: " + e.Msg }
func (SyntaxError) Kind() string    { return "SyntaxError" }

// Compile is new RegExp(pattern, flags): an invalid pattern or flag set raises SyntaxError.
func Compile(pattern, flags string) (re *Re, err error) {
	seen := map[rune]bool{}
	for _, f := range flags {
		if !strings.ContainsRune("dgimsuvy", f) || seen[f] {
			return nil, SyntaxError{"Invalid flags"}
		}
		seen[f] = true
	}
	defer func() {
		if r := recover(); r != nil {
			re, err = nil, SyntaxError{"Invalid regular expression"}
		}
	}()
	return New(pattern, flags), nil
}

// Units is s as UTF-16 code units, one per rune slot, so surrogates match like in JS.
func Units(s string) []rune {
	u := utf16.Encode([]rune(s))
	out := make([]rune, len(u))
	for i, c := range u {
		out[i] = shiftUnit(rune(c))
	}
	return out
}

// FromUnits turns UTF-16 code units back into a Go string.
func FromUnits(u []rune) string {
	c := make([]uint16, len(u))
	for i, r := range u {
		if r >= 0xD800+shift && r <= 0xDFFF+shift {
			r -= shift
		}
		c[i] = uint16(r)
	}
	return string(utf16.Decode(c))
}

// Test is re.test(s).
func (r *Re) Test(s string) bool {
	ok, _ := r.re.MatchRunes(Units(s))
	return ok
}

// Match is the result of re.exec(s): Groups[0] is the whole match; Ok[i] is false for a group that did not take part.
type Match struct {
	Groups []string
	Ok     []bool
	Index  int // in UTF-16 units
}

// Exec is re.exec(s); nil when there is no match.
func (r *Re) Exec(s string) *Match {
	u := Units(s)
	m, err := r.re.FindRunesMatch(u)
	if err != nil || m == nil {
		return nil
	}
	gs := m.Groups()
	out := &Match{Groups: make([]string, len(gs)), Ok: make([]bool, len(gs)), Index: m.Index}
	for i, g := range gs {
		if len(g.Captures) == 0 {
			continue
		}
		c := g.Captures[len(g.Captures)-1]
		out.Groups[i] = FromUnits(u[c.Index : c.Index+c.Length])
		out.Ok[i] = true
	}
	return out
}

// ReplaceAll replaces every match with the literal text repl (JS str.replace(/re/g, repl) without $ patterns).
func (r *Re) ReplaceAll(s, repl string) string {
	return r.ReplaceFunc(s, func([]string) string { return repl })
}

// ReplaceFunc replaces every match with f(groups), groups[0] being the whole match ("$1" is groups[1]).
func (r *Re) ReplaceFunc(s string, f func(groups []string) string) string {
	u := Units(s)
	var b []rune
	last := 0
	m, _ := r.re.FindRunesMatch(u)
	for m != nil {
		b = append(b, u[last:m.Index]...)
		gs := make([]string, len(m.Groups()))
		for i, g := range m.Groups() {
			if len(g.Captures) > 0 {
				c := g.Captures[len(g.Captures)-1]
				gs[i] = FromUnits(u[c.Index : c.Index+c.Length])
			}
		}
		b = append(b, Units(f(gs))...)
		last = m.Index + m.Length
		if m.Length == 0 {
			if last < len(u) {
				b = append(b, u[last])
			}
			last++
		}
		m, _ = r.re.FindNextMatch(m)
	}
	if last < len(u) {
		b = append(b, u[last:]...)
	}
	return FromUnits(b)
}
