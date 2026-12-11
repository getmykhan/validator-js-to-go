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
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.Encode(out)
}
