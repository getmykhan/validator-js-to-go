package main

import (
	"encoding/json"

	"validator/lib_escape"
)

func init() {
	fns["lib-escape.default"] = func(a []json.RawMessage) (any, error) {
		return lib_escape.Escape(arg(a, 0))
	}
}
