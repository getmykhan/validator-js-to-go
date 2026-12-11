package main

import (
	"encoding/json"

	"validator/lib_isiso31661alpha3"
)

func init() {
	fns["lib-isISO31661Alpha3.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isiso31661alpha3.IsISO31661Alpha3(first(a), rest(a)...)
	}
}
