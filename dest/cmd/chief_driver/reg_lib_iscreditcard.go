package main

import (
	"encoding/json"

	"validator/lib_iscreditcard"
)

func init() {
	fns["lib-isCreditCard.default"] = func(a []json.RawMessage) (any, error) {
		return lib_iscreditcard.IsCreditCard(first(a), rest(a)...)
	}
}
