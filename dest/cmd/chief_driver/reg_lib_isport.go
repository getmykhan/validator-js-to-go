package main

import (
	"encoding/json"

	"validator/lib_isport"
)

func init() {
	fns["lib-isPort.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isport.IsPort(arg(a, 0))
	}
}
