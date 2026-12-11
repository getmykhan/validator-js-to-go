package main

import (
	"encoding/json"

	"validator/lib_whitelist"
)

func init() {
	fns["lib-whitelist.default"] = func(a []json.RawMessage) (any, error) {
		return lib_whitelist.Whitelist(first(a), rest(a)...)
	}
}
