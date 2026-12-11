package main

import (
	"encoding/json"

	"validator/lib_toint"
)

func init() {
	fns["lib-toInt.default"] = func(a []json.RawMessage) (any, error) {
		return lib_toint.ToInt(first(a), rest(a)...)
	}
}
