# Synthetic HTTP observation bridge

Follow [the complete setup guide](../../docs/guides/http-source-bridge.md).

`config.json` approves an update to product P001's price. `products.json` is the initial
synthetic data. Copy both to a private temporary directory before running the example.
The Go helper is in [tools/http-source-bridge](../../tools/http-source-bridge/main.go).
It is a loopback-only read endpoint, not a native database connector or a write API.
