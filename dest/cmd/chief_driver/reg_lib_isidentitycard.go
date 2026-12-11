package main

import (
	"encoding/json"

	"validator/lib_isidentitycard"
)

func init() {
	fns["lib-isIdentityCard.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isidentitycard.IsIdentityCard(first(a), rest(a)...)
	}
}
