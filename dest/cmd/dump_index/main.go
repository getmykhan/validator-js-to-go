// dump_index prints the shape of the index port as JSON, as .chief/tools/dump_index.mjs does for src/index.js:
// "function" for each function, the value itself for everything else.
package main

import (
	"encoding/json"
	"os"
	"reflect"

	"validator/index"
)

func main() {
	out := map[string]any{}
	for k, v := range index.Validator {
		if reflect.TypeOf(v).Kind() == reflect.Func {
			out[k] = "function"
		} else {
			out[k] = v
		}
	}
	// Behavior probe: toString must be the real sanitizer, not Object.prototype.toString.
	toString := index.Validator["toString"].(func(any) string)
	probe := []string{}
	for _, x := range []any{nil, nil, float64(123), "test", " bar ", ""} {
		probe = append(probe, toString(x))
	}
	out["toStringProbe"] = probe
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.Encode(out)
}
