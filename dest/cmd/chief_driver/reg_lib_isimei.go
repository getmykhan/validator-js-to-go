package main

import (
	"encoding/json"

	"validator/lib_isimei"
)

func init() {
	fns["lib-isIMEI.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isimei.IsIMEI(first(a), rest(a)...)
	}
}
