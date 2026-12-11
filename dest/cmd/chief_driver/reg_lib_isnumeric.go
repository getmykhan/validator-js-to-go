package main

import (
	"encoding/json"

	"validator/lib_isnumeric"
)

func init() {
	fns["lib-isNumeric.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isnumeric.IsNumeric(first(a), rest(a)...)
	}
}
