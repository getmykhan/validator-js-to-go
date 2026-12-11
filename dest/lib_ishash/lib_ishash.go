// Package lib_ishash ports src/lib/isHash.js.
package lib_ishash

import (
	"strconv"

	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

var lengths = map[string]int{
	"md5": 32, "md4": 32, "sha1": 40, "sha256": 64, "sha384": 96, "sha512": 128,
	"ripemd128": 32, "ripemd160": 40, "tiger128": 32, "tiger160": 40, "tiger192": 48,
	"crc32": 8, "crc32b": 8,
}

// IsHash reports whether str is a hex digest of the named algorithm. An unknown algorithm builds the
// JS pattern `^[a-fA-F0-9]{undefined}$`, where {undefined} is literal text.
func IsHash(str any, algorithm ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	n, ok := 0, false
	if len(algorithm) > 0 {
		n, ok = lengths[jsval.ToString(algorithm[0])]
	}
	pat := `^[a-fA-F0-9]\{undefined\}$`
	if ok {
		pat = `^[a-fA-F0-9]{` + strconv.Itoa(n) + `}$`
	}
	return jsre.New(pat, "").Test(str.(string)), nil
}
