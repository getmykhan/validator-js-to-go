package main

import (
	"encoding/json"

	"validator/lib_ishash"
)

func init() {
	fns["lib-isHash.default"] = func(a []json.RawMessage) (any, error) {
		return lib_ishash.IsHash(first(a), rest(a)...)
	}
}
