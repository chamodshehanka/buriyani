//go:build js && wasm

// Package main exposes the Buriyani interpreter to the browser as
// window.buriyaniRun(source) -> { output, error }.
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
		err := lang.Run(args[0].String(), &out)
		res["output"] = out.String()
		if err != nil {
			res["error"] = err.Error()
		}
		return js.ValueOf(res)
	}))
	js.Global().Set("buriyaniVersion", "0.1.0-draft")
	select {}
}
