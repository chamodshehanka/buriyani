# Buriyani Language

.PHONY: test build site og serve clean

test:
	go test ./...

# CLI binary
build:
	go build -o bin/buriyani ./cmd/buriyani

# WebAssembly playground (wasm_exec.js must match the Go version that built the .wasm)
site:
	GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o site/buriyani.wasm ./wasm
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" site/ 2>/dev/null || cp "$$(go env GOROOT)/misc/wasm/wasm_exec.js" site/

# Social preview image and touch icon, rendered from assets/*.html with headless Chrome (committed)
CHROME ?= /Applications/Google Chrome.app/Contents/MacOS/Google Chrome
og:
	"$(CHROME)" --headless=new --disable-gpu --hide-scrollbars --force-device-scale-factor=1 --window-size=1200,630 --virtual-time-budget=5000 --screenshot=site/og.png "file://$(CURDIR)/assets/og.html"
	"$(CHROME)" --headless=new --disable-gpu --hide-scrollbars --force-device-scale-factor=1 --window-size=180,180 --screenshot=site/apple-touch-icon.png "file://$(CURDIR)/assets/icon.html"

serve: site
	cd site && python3 -m http.server 8080

clean:
	rm -rf bin site/buriyani.wasm site/wasm_exec.js
