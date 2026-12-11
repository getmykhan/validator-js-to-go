package main

import (
	"encoding/json"

	"validator/lib_equals"
)

func init() {
	fns["lib-equals.default"] = func(a []json.RawMessage) (any, error) {
		return lib_equals.Equals(arg(a, 0), arg(a, 1))
	}
	listings["lib-equals"] = `{"functions": {"default": [{"name": "str", "spec": {"str": {"chars": "ascii", "max": 5}}}, {"name": "comparison", "spec": {"oneof": [{"str": {"chars": "ascii", "max": 5}}, "null", {"int": [0, 3]}]}}]}, "classes": {}}`
}
