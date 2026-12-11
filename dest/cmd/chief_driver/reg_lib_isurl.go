package main

import (
	"encoding/json"

	"validator/lib_isurl"
)

func init() {
	fns["lib-isURL.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isurl.IsURL(first(a), rest(a)...)
	}
}
