package main

import (
	"encoding/json"

	"validator/lib_isemail"
)

func init() {
	fns["lib-isEmail.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isemail.IsEmail(first(a), rest(a)...)
	}
}
