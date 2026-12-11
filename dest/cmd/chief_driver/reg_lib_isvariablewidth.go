package main

import (
	"encoding/json"

	"validator/lib_isvariablewidth"
)

func init() {
	fns["lib-isVariableWidth.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isvariablewidth.IsVariableWidth(arg(a, 0))
	}
}
