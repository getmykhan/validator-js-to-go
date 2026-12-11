// chief driver (wire protocol v2): lets `chief verify` call this module.
// Each unit registers its calls from a reg_<unit>.go file (see helpers.go); this file is plumbing.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

// call is one public function or method. The error reports its Kind() when it has one, else "Error".
type call func(a []json.RawMessage) (any, error)

// fns maps "unit.function" to a call; filled by init() in reg_*.go.
var fns = map[string]call{}

// classes maps "unit.Class" to a constructor returning the object's methods.
var classes = map[string]func(a []json.RawMessage) (map[string]call, error){}

// listings is what CHIEF_MODE=list prints, per unit.
var listings = map[string]string{}

func listingFor(unit string) string {
	if l, ok := listings[unit]; ok {
		return l
	}
	return `{"functions": {}, "classes": {}}`
}

type unencodable struct{ typ string }

// invoke runs one call and answers it; a panic becomes {"err": "chief:panic"}.
func invoke(f call, a []json.RawMessage) (ans map[string]any) {
	defer func() {
		if r := recover(); r != nil {
			if u, ok := r.(unencodable); ok {
				ans = map[string]any{"err": "chief:unencodable:" + u.typ}
				return
			}
			if k, ok := r.(interface{ Kind() string }); ok {
				ans = map[string]any{"err": k.Kind()}
				return
			}
			ans = map[string]any{"err": "chief:panic"}
		}
	}()
	v, err := f(a)
	if err != nil {
		var k interface{ Kind() string }
		if errors.As(err, &k) {
			return map[string]any{"err": k.Kind()}
		}
		return map[string]any{"err": "Error"}
	}
	return map[string]any{"ok": enc(v)}
}

type request struct {
	Fn   string            `json:"fn"`
	New  string            `json:"new"`
	Args []json.RawMessage `json:"args"`
	Ops  []json.RawMessage `json:"ops"`
}

func answer(unit string, req request) map[string]any {
	if req.New == "" {
		f, ok := fns[unit+"."+req.Fn]
		if !ok {
			return map[string]any{"err": "chief:missing:" + req.Fn}
		}
		return invoke(f, req.Args)
	}
	ctor, ok := classes[unit+"."+req.New]
	if !ok {
		return map[string]any{"err": "chief:missing:" + req.New}
	}
	var methods map[string]call
	made := invoke(func(a []json.RawMessage) (any, error) {
		m, err := ctor(a)
		methods = m
		return nil, err
	}, req.Args)
	if _, failed := made["err"]; failed {
		return made
	}
	steps := []any{}
	for _, op := range req.Ops {
		var pair [2]json.RawMessage
		var name string
		var args []json.RawMessage
		if json.Unmarshal(op, &pair) != nil || json.Unmarshal(pair[0], &name) != nil || json.Unmarshal(pair[1], &args) != nil {
			steps = append(steps, map[string]any{"err": "chief:panic"})
		} else if m, ok := methods[name]; ok {
			steps = append(steps, invoke(m, args))
		} else {
			steps = append(steps, map[string]any{"err": "chief:missing:" + name})
		}
	}
	return map[string]any{"ok": steps}
}

func main() {
	unit := os.Getenv("CHIEF_UNIT")
	if len(os.Args) > 1 {
		unit = os.Args[1]
	}
	out := bufio.NewWriter(os.Stdout)
	os.Stdout = os.Stderr // prints from the code under test must not corrupt the protocol
	if os.Getenv("CHIEF_MODE") == "list" {
		var buf bytes.Buffer
		json.Compact(&buf, []byte(listingFor(unit)))
		fmt.Fprintln(out, buf.String())
		out.Flush()
		return
	}
	w := json.NewEncoder(out)
	w.SetEscapeHTML(false)
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 64<<20)
	var elapsed time.Duration
	for in.Scan() {
		if len(in.Bytes()) == 0 {
			continue
		}
		var req request
		start := time.Now()
		ans := map[string]any{"err": "chief:protocol"}
		if json.Unmarshal(in.Bytes(), &req) == nil {
			ans = answer(unit, req)
		}
		elapsed += time.Since(start)
		w.Encode(ans)
		out.Flush()
	}
	if err := in.Err(); err != nil {
		w.Encode(map[string]any{"err": "chief:protocol"})
		out.Flush()
		fmt.Fprintln(os.Stderr, "chief driver: cannot read request:", err)
		os.Exit(1)
	}
	w.Encode(map[string]any{"$elapsed_ns": elapsed.Nanoseconds()})
	out.Flush()
}
