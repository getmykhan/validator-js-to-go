package main

import (
	"encoding/json"

	"validator/lib_istaxid"
)

func init() {
	fns["lib-isTaxID.default"] = func(a []json.RawMessage) (any, error) {
		var locale any = "en-US"
		if present(a, 1) {
			locale = arg(a, 1)
		}
		return lib_istaxid.IsTaxID(arg(a, 0), locale)
	}
	listings["lib-isTaxID"] = `{"functions": {"default": [{"name": "str", "spec": {"oneof": [{"str": {"chars": "0123456789-/ ", "max": 14}}, "null", {"int": [0, 3]}, {"list": {"int": [0, 3]}, "max": 3}]}}, {"name": "locale", "spec": {"optional": {"enum": ["en-US", "bg-BG", "is-NOT"]}}}]}, "classes": {}}`
}
