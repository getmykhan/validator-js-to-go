package main

import (
	"encoding/json"

	"validator/lib_ismailtouri"
)

func init() {
	fns["lib-isMailtoURI.default"] = func(a []json.RawMessage) (any, error) {
		return lib_ismailtouri.IsMailtoURI(first(a), rest(a)...)
	}
}
