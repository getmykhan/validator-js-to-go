package main

import (
	"encoding/json"

	"validator/lib_isiso15924"
)

func init() {
	fns["lib-isISO15924.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isiso15924.IsISO15924(arg(a, 0))
	}
}
