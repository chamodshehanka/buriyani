# Buriyani Language 🍗

A high-level, dynamically typed, garbage-collected parody language with Sinhala-flavoured keywords. The interpreter is written in Go and also compiles to WebAssembly for the web playground.

```
buriyani_start
  bath plates = [3, 5, 2]
  bath total = 0
  hama (p : plates) { total = total + p }
  kanna("Total plates:", total)
buriyani_finish
```

Playground: https://chamodshehanka.github.io/buriyani/

## Install the CLI

    go install github.com/chamodshehanka/buriyani/cmd/buriyani@latest
    buriyani run examples/hello.bry

`ahanna()` reads its answers from standard input, so you can answer live or pipe them in:

    printf 'Bdy\n24\now\n' | buriyani run examples/ahanna.bry

The CLI has no step limit. Add `--max-steps N` to stop runaway loops with a `PotOverflowError` (the playground uses 5,000,000).

## Develop

    make test    # run the tests
    make build   # CLI at bin/buriyani
    make serve   # build the WebAssembly playground and open http://localhost:8080

Pushing to `main` runs the tests and deploys `site/` to GitHub Pages.

To release, push a tag: `git tag v0.2.0 && git push origin v0.2.0`. GitHub Actions tests it, builds the CLI for Linux, macOS and Windows, and publishes a GitHub release with the binaries and generated notes.

## Layout

- `lang/`        lexer, parser (Pratt), tree-walking evaluator, built-ins, tests
- `cmd/buriyani` CLI
- `wasm/`        browser entry, exposes `window.buriyaniRun(src, input)`
- `examples/`    sample `.bry` programs
- `site/`        landing page and playground (GitHub Pages)
- `.github/`     CI: test, build WebAssembly, deploy Pages

## Keywords

| Buriyani | Meaning |
|---|---|
| `buriyani_start` / `buriyani_finish` | program start / end |
| `bath x = 5` | declare variable |
| `kanna(...)` | print |
| `ahanna("Nama? ")` | read a line of input (the prompt is optional); `his_pingana` once input runs out |
| `nam` / `nathnam` | if / else |
| `badagini_nam (c) {}` | while |
| `hama (x : list) {}` | for each (lists, map keys, strings, or 0..n-1) |
| `bada_piruna` / `thawa_ekak` | break / continue |
| `recipe f(a) { serve a }` | function / return |
| `ow` / `naha` / `his_pingana` | true / false / null |

Built-ins: `ahanna`, `dhiga`, `ekathu`, `wargaya`, `wachana`, `ganan`, `yathuru`.

In the playground, type the answers for `ahanna()` in the Input box, one per line.

## Contributing

Feature ideas and contributions are welcome! [Open an issue](https://github.com/chamodshehanka/buriyani/issues/new) to suggest a feature or report a bug, or read [CONTRIBUTING.md](CONTRIBUTING.md) to send a pull request.

## License

MIT. Made by [Chamod Shehanka](https://chamodshehanka.com).
