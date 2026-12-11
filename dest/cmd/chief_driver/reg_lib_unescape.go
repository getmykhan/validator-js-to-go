package main

import (
	"encoding/json"

	"validator/lib_unescape"
)

func init() {
	fns["lib-unescape.default"] = func(a []json.RawMessage) (any, error) {
		return lib_unescape.Unescape(arg(a, 0))
	}
}
