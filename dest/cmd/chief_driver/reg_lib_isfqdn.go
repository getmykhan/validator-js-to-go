package main

import (
	"encoding/json"

	"validator/lib_isfqdn"
)

func init() {
	fns["lib-isFQDN.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isfqdn.IsFQDN(first(a), rest(a)...)
	}
}
