package main

import (
	"encoding/json"

	"validator/lib_isisin"
)

func init() {
	fns["lib-isISIN.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isisin.IsISIN(arg(a, 0))
	}
}
