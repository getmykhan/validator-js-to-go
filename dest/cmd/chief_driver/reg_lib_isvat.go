package main

import (
	"encoding/json"

	"validator/lib_isvat"
)

func init() {
	fns["lib-isVAT.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isvat.IsVAT(arg(a, 0), arg(a, 1))
	}
}
