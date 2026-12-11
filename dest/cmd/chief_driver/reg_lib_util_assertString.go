package main

import (
	"encoding/json"

	"validator/lib_util_assertString"
)

func init() {
	fns["lib-util-assertString.default"] = func(a []json.RawMessage) (any, error) {
		return nil, lib_util_assertString.AssertString(arg(a, 0))
	}
	listings["lib-util-assertString"] = `{"functions": {"default": [{"name": "input", "spec": {"oneof": [{"str": {"chars": "ascii", "max": 5}}, "null", "bool", {"int": [-3, 3]}, {"list": {"int": [0, 3]}, "max": 3}, {"record": {"a": {"int": [0, 3]}}}]}}]}, "classes": {}}`
}
