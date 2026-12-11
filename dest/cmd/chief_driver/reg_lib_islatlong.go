package main

import (
	"encoding/json"

	"validator/lib_islatlong"
)

func init() {
	fns["lib-isLatLong.default"] = func(a []json.RawMessage) (any, error) {
		return lib_islatlong.IsLatLong(first(a), rest(a)...)
	}
}
