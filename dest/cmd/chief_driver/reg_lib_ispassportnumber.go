package main

import (
	"encoding/json"

	"validator/lib_ispassportnumber"
)

func init() {
	fns["lib-isPassportNumber.default"] = func(a []json.RawMessage) (any, error) {
		return lib_ispassportnumber.IsPassportNumber(first(a), rest(a)...)
	}
}
