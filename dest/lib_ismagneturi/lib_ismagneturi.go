// Package lib_ismagneturi ports src/lib/isMagnetURI.js.
package lib_ismagneturi

import (
	"strings"

	"validator/jsre"
	"validator/lib_util_assertString"
)

var magnetURIComponent = jsre.New(`(?:^magnet:\?|[^?&]&)xt(?:\.1)?=urn:(?:(?:aich|bitprint|btih|ed2k|ed2khash|kzhash|md5|sha1|tree:tiger):[a-z0-9]{32}(?:[a-z0-9]{8})?|btmh:1220[a-z0-9]{64})(?:$|&)`, "i")

// IsMagnetURI reports whether url is a magnet URI with a supported xt parameter.
func IsMagnetURI(url any) (bool, error) {
	if err := lib_util_assertString.AssertString(url); err != nil {
		return false, err
	}
	s := url.(string)
	if !strings.HasPrefix(s, "magnet:?") {
		return false, nil
	}
	return magnetURIComponent.Test(s), nil
}
