package main

import (
	"encoding/json"

	"validator/lib_isjson"
)

func init() {
	fns["lib-isJSON.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isjson.IsJSON(first(a), rest(a)...)
	}
}
