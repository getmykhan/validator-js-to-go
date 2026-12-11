package main

import (
	"encoding/json"

	"validator/lib_ismobilephone"
)

func init() {
	fns["lib-isMobilePhone.default"] = func(a []json.RawMessage) (any, error) {
		return lib_ismobilephone.IsMobilePhone(first(a), rest(a)...)
	}
}
