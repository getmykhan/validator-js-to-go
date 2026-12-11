// custom: hand-written registration (mk.py leaves it alone)
package main

import (
	"encoding/json"
	"fmt"

	"validator/lib_todate"
)

func init() {
	fns["lib-toDate.default"] = func(a []json.RawMessage) (any, error) {
		t, err := lib_todate.ToDate(arg(a, 0))
		if err != nil || t == nil {
			return nil, err
		}
		u := t.UTC()
		year := fmt.Sprintf("%04d", u.Year())
		if u.Year() < 0 {
			year = fmt.Sprintf("-%06d", -u.Year())
		} else if u.Year() > 9999 {
			year = fmt.Sprintf("+%06d", u.Year())
		}
		return map[string]any{"$time": year + u.Format("-01-02T15:04:05.000Z")}, nil
	}
}
