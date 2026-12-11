package main

import (
	"encoding/json"

	"validator/lib_isisrc"
)

func init() {
	fns["lib-isISRC.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isisrc.IsISRC(arg(a, 0))
	}
}
