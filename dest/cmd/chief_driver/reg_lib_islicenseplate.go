package main

import (
	"encoding/json"

	"validator/lib_islicenseplate"
)

func init() {
	fns["lib-isLicensePlate.default"] = func(a []json.RawMessage) (any, error) {
		return lib_islicenseplate.IsLicensePlate(first(a), rest(a)...)
	}
}
