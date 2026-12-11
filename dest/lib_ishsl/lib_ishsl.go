// Package lib_ishsl ports src/lib/isHSL.js.
package lib_ishsl

import (
	"strings"

	"validator/jsre"
	"validator/lib_util_assertString"
)

var hslComma = jsre.New(`^hsla?\(((\+|\-)?([0-9]+(\.[0-9]+)?(e(\+|\-)?[0-9]+)?|\.[0-9]+(e(\+|\-)?[0-9]+)?))(deg|grad|rad|turn)?(,(\+|\-)?([0-9]+(\.[0-9]+)?(e(\+|\-)?[0-9]+)?|\.[0-9]+(e(\+|\-)?[0-9]+)?)%){2}(,((\+|\-)?([0-9]+(\.[0-9]+)?(e(\+|\-)?[0-9]+)?|\.[0-9]+(e(\+|\-)?[0-9]+)?)%?))?\)$`, "i")
var hslSpace = jsre.New(`^hsla?\(((\+|\-)?([0-9]+(\.[0-9]+)?(e(\+|\-)?[0-9]+)?|\.[0-9]+(e(\+|\-)?[0-9]+)?))(deg|grad|rad|turn)?(\s(\+|\-)?([0-9]+(\.[0-9]+)?(e(\+|\-)?[0-9]+)?|\.[0-9]+(e(\+|\-)?[0-9]+)?)%){2}\s?(\/\s((\+|\-)?([0-9]+(\.[0-9]+)?(e(\+|\-)?[0-9]+)?|\.[0-9]+(e(\+|\-)?[0-9]+)?)%?)\s?)?\)$`, "i")
var runs = jsre.New(`\s+`, "")
var edges = jsre.New(`\s?(hsla?\(|\)|,)\s?`, "i")

// IsHSL reports whether str is an hsl()/hsla() colour in comma or space syntax.
func IsHSL(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	stripped := edges.ReplaceFunc(runs.ReplaceAll(str.(string), " "), func(g []string) string { return g[1] })
	if strings.Contains(stripped, ",") {
		return hslComma.Test(stripped), nil
	}
	return hslSpace.Test(stripped), nil
}
