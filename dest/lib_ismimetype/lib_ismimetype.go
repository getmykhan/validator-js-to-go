package lib_ismimetype

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var mimeTypeSimple = jsre.New(`^(application|audio|font|image|message|model|multipart|text|video)\/[a-zA-Z0-9\.\-\+_]{1,100}$`, "i")
var mimeTypeText = jsre.New(`^text\/[a-zA-Z0-9\.\-\+]{1,100};\s?charset=("[a-zA-Z0-9\.\-\+\s]{0,70}"|[a-zA-Z0-9\.\-\+]{0,70})(\s?\([a-zA-Z0-9\.\-\+\s]{1,20}\))?$`, "i")
var mimeTypeMultipart = jsre.New(`^multipart\/[a-zA-Z0-9\.\-\+]{1,100}(;\s?(boundary|charset)=("[a-zA-Z0-9\.\-\+\s]{0,70}"|[a-zA-Z0-9\.\-\+]{0,70})(\s?\([a-zA-Z0-9\.\-\+\s]{1,20}\))?){0,2}$`, "i")

// IsMimeType reports whether str has the shape of a media type (RFC 2045 to 7231).
func IsMimeType(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	return mimeTypeSimple.Test(s) || mimeTypeText.Test(s) || mimeTypeMultipart.Test(s), nil
}
