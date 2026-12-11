package main

import (
	"encoding/json"

	"validator/lib_ishexcolor"
)

func init() {
	fns["lib-isHexColor.default"] = func(a []json.RawMessage) (any, error) {
		return lib_ishexcolor.IsHexColor(arg(a, 0))
	}
}
