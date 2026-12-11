package main

import (
	"encoding/json"

	"validator/lib_isdatauri"
)

func init() {
	fns["lib-isDataURI.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isdatauri.IsDataURI(arg(a, 0))
	}
}
