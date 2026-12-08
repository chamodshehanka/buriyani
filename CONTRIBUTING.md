# Contributing to Buriyani

Thanks for wanting to help cook! Feature ideas, bug reports and pull requests are all welcome, and first-time contributors are encouraged.

## Suggest a feature or report a bug

Open an [issue](https://github.com/chamodshehanka/buriyani/issues/new). For a feature, describe what you want to write in Buriyani and what it should do. For a bug, include the `.bry` code that triggers it and the output you got.

Some ideas we would love help with:

- New keywords and built-in recipes
- Friendlier (and funnier) error messages
- Editor support, such as syntax highlighting for `.bry` files
- More examples in `examples/`
- Improvements to the playground site

## Make a change

You need Go 1.22 or newer.

1. Fork the repo and create a branch.
2. Make your change. The interpreter lives in `lang/` (lexer, parser, evaluator), the CLI in `cmd/buriyani/`, the WebAssembly bridge in `wasm/` and the website in `site/`.
3. Add or update tests in `lang/lang_test.go`.
4. Check everything works:
   ```
   make test     # run the tests
   make build    # build the CLI into bin/
   make serve    # build the playground and serve the site on http://localhost:8080
   ```
5. Run `gofmt -w .` and open a pull request describing what you changed and why.

Keep pull requests small and focused; they are easier to review and merge.

## License

By contributing, you agree that your contributions are licensed under the [MIT License](LICENSE).
