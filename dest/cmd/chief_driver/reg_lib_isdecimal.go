package main

import (
	"encoding/json"

	"validator/lib_isdecimal"
)

func init() {
	fns["lib-isDecimal.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isdecimal.IsDecimal(first(a), rest(a)...)
	}
}
