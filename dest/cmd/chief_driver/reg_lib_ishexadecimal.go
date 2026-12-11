package main

import (
	"encoding/json"

	"validator/lib_ishexadecimal"
)

func init() {
	fns["lib-isHexadecimal.default"] = func(a []json.RawMessage) (any, error) {
		return lib_ishexadecimal.IsHexadecimal(arg(a, 0))
	}
}
