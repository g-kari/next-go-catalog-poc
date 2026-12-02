# Next.js Go conventions on Workers: sample catalog

Synthetic data only. This PoC uses a real Go route handler and Go Proxy with the vendored Next.js Proxy SDK (vercel/next.js canary 71dc43cd15162a4a66f9ddc38997ec95c6125295). The JavaScript Worker selects and invokes handlers directly; it does not include the Next.js build, React, OpenNext, or Next.js's full routing engine.

- GET /api/go/items/42: the Go handler returns JSON. X-Catalog-Runtime: go-wasm.
- GET /old/items/42: Go Proxy issues an internal rewrite to the Go route. X-Catalog-Proxy: go.
- HEAD and OPTIONS are supported; other methods return 405. An invalid item path returns 404.
- No database, external calls, authentication, or production data.

## Build and test

1. Install an official Go toolchain (validated with Go 1.27.3).
2. Run ./build.sh. The build copies the Next.js dynamic route source into a Go-importable generated package; brackets are not valid in Go import paths. This sample has no external Go modules apart from the included Next.js SDK.
3. Run workerd serve workerd.capnp. This configuration pins the same 2026-11-24 compatibility date used in testing, listens only on 127.0.0.1:9817.
4. Run python smoke.py http://127.0.0.1:9817. The smoke checks 200, rewritten 200, HEAD, OPTIONS, 405, 404, and eight requests with four concurrent clients.

The shipped WASM is compiled from this source. Versions and deployment results should be validated for the intended account and plan before use. Request bodies, external rewrites, cookies/override parity, streaming, and real Next.js/OpenNext integration are out of scope for this demo.
