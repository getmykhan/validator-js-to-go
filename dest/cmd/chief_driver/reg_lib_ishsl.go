package main

import (
	"encoding/json"

	"validator/lib_ishsl"
)

func init() {
	fns["lib-isHSL.default"] = func(a []json.RawMessage) (any, error) {
		return lib_ishsl.IsHSL(arg(a, 0))
	}
}
