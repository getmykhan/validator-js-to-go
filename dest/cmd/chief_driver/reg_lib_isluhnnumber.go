package main

import (
	"encoding/json"

	"validator/lib_isluhnnumber"
)

func init() {
	fns["lib-isLuhnNumber.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isluhnnumber.IsLuhnNumber(arg(a, 0))
	}
}
