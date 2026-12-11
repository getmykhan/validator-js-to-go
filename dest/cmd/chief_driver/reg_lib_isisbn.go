package main

import (
	"encoding/json"

	"validator/lib_isisbn"
)

func init() {
	fns["lib-isISBN.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isisbn.IsISBN(first(a), rest(a)...)
	}
}
