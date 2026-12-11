package main

import (
	"encoding/json"

	"validator/lib_isuuid"
)

func init() {
	fns["lib-isUUID.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isuuid.IsUUID(first(a), rest(a)...)
	}
}
