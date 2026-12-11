package main

import (
	"encoding/json"

	"validator/lib_isdate"
)

func init() {
	fns["lib-isDate.default"] = func(a []json.RawMessage) (any, error) {
		var opts any = map[string]any{}
		if present(a, 1) {
			opts = arg(a, 1)
		}
		return lib_isdate.IsDate(arg(a, 0), opts)
	}
	listings["lib-isDate"] = `{"functions": {"default": [{"name": "input", "spec": {"oneof": [{"str": {"chars": "0123456789/-.", "max": 12}}, "null", {"int": [0, 3]}, {"list": {"int": [0, 3]}, "max": 3}]}}, {"name": "options", "spec": {"oneof": [{"enum": ["YYYY/MM/DD", "DD/MM/YYYY", "MM-DD-YY", "YY.MM.DD", "dd-mm-yyyy", "D/M/YYYY", "YYYY-MM-DD", "bogus"]}, "null", {"record": {"format": {"enum": ["YYYY/MM/DD", "DD/MM/YYYY", "MM-DD-YY", "YYYY.MM.DD", "YYYY-MM-DD"]}, "delimiters": {"list": {"enum": ["/", "-", "."]}, "max": 3}, "strictMode": "bool"}}]}}]}, "classes": {}}`
}
