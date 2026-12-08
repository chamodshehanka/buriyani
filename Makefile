# Buriyani Language

.PHONY: test build site serve clean

test:
	go test ./...

# CLI binary
build:
	go build -o bin/buriyani ./cmd/buriyani

# WebAssembly playground (wasm_exec.js must match the Go version that built the .wasm)
site:
	GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o site/buriyani.wasm ./wasm
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" site/ 2>/dev/null || cp "$$(go env GOROOT)/misc/wasm/wasm_exec.js" site/

serve: site
	cd site && python3 -m http.server 8080

clean:
	rm -rf bin site/buriyani.wasm site/wasm_exec.js
