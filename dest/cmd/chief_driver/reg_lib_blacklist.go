package main

import (
	"encoding/json"

	"validator/lib_blacklist"
)

func init() {
	fns["lib-blacklist.default"] = func(a []json.RawMessage) (any, error) {
		return lib_blacklist.Blacklist(first(a), rest(a)...)
	}
}
