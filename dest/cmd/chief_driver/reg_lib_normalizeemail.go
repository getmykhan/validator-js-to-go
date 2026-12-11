package main

import (
	"encoding/json"

	"validator/lib_normalizeemail"
)

func init() {
	fns["lib-normalizeEmail.default"] = func(a []json.RawMessage) (any, error) {
		return lib_normalizeemail.NormalizeEmail(first(a), rest(a)...)
	}
}
