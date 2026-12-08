//go:build js && wasm

// Package main exposes the Buriyani interpreter to the browser as
// window.buriyaniRun(source, input?) -> { output, error }.
// input, if given, holds the answers for ahanna(), one per line. Each answer
// is echoed after its prompt so the output reads like a terminal session.
package main

import (
	"strings"
	"syscall/js"

	"github.com/chamodshehanka/buriyani/lang"
)

func main() {
	js.Global().Set("buriyaniRun", js.FuncOf(func(this js.Value, args []js.Value) any {
		var out strings.Builder
		res := map[string]any{"output": "", "error": ""}
		if len(args) == 0 {
			res["error"] = "source code ekak dunne naha"
			return js.ValueOf(res)
		}
		opts := lang.Options{Out: &out, MaxSteps: lang.DefaultMaxSteps}
		if len(args) > 1 && args[1].Type() == js.TypeString {
			opts.In = strings.NewReader(args[1].String())
			opts.Echo = true
		}
		err := lang.RunWith(args[0].String(), opts)
		res["output"] = out.String()
		if err != nil {
			res["error"] = err.Error()
		}
		return js.ValueOf(res)
	}))
	js.Global().Set("buriyaniVersion", "0.1.0-draft")
	select {}
}
