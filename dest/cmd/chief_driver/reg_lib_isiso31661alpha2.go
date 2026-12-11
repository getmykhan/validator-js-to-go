package main

import (
	"encoding/json"

	"validator/lib_isiso31661alpha2"
)

func init() {
	fns["lib-isISO31661Alpha2.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isiso31661alpha2.IsISO31661Alpha2(first(a), rest(a)...)
	}
}
