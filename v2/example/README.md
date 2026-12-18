# Example

```sh
go generate
GOOS=js GOARCH=wasm go build -o dist/toaster.wasm .
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/
cp "$(go list -m -f '{{.Dir}}' github.com/realPy/hogosuru/v2)/glue/hogosuru.js" dist/
```

Then serve `dist`, for example with `python3 -m http.server -d dist`.
