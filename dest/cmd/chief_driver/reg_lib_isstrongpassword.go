package main

import (
	"encoding/json"

	"validator/lib_isstrongpassword"
)

func init() {
	fns["lib-isStrongPassword.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isstrongpassword.IsStrongPassword(first(a), rest(a)...)
	}
}
