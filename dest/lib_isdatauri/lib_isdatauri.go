// Package lib_isdatauri ports src/lib/isDataURI.js.
package lib_isdatauri

import (
	"strings"

	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

var validMediaType = jsre.New(`^[a-z]+\/[a-z0-9\-\+\._]+$`, "i")
var validAttribute = jsre.New(`^[a-z\-]+=[a-z0-9\-]+$`, "i")
var validData = jsre.New(`^[a-z0-9!\$&'\(\)\*\+,;=\-\._~:@\/\?%\s]*$`, "i")

// IsDataURI reports whether str is a data: URI with a valid media type, attributes and data.
func IsDataURI(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	data := strings.Split(str.(string), ",")
	if len(data) < 2 {
		return false, nil
	}
	attributes := strings.Split(jsval.Trim(data[0]), ";")
	data = data[1:]
	scheme := jsre.Units(attributes[0])
	attributes = attributes[1:]
	if len(scheme) < 5 || jsre.FromUnits(scheme[:5]) != "data:" {
		return false, nil
	}
	mediaType := jsre.FromUnits(scheme[5:])
	if mediaType != "" && !validMediaType.Test(mediaType) {
		return false, nil
	}
	for i, a := range attributes {
		if !(i == len(attributes)-1 && jsval.ToLower(a) == "base64") && !validAttribute.Test(a) {
			return false, nil
		}
	}
	for _, d := range data {
		if !validData.Test(d) {
			return false, nil
		}
	}
	return true, nil
}
