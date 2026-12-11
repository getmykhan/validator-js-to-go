package main

import (
	"encoding/json"

	"validator/lib_ismacaddress"
)

func init() {
	fns["lib-isMACAddress.default"] = func(a []json.RawMessage) (any, error) {
		return lib_ismacaddress.IsMACAddress(first(a), rest(a)...)
	}
}
