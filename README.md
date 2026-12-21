# go-high-performance-api

Benchmark an HTTP lookup with precomputed JSON.

## Run and test

Use a clean checkout. CI runs the same commands.

```sh
go test -race ./...
go test -bench=. -benchmem -benchtime=100ms
```

## Example

Run `go run .` then `curl http://127.0.0.1:8080/items/7` for a JSON record. Run `go test -bench=. -benchmem` to measure handler costs. Compare with per-request encoding for your own payloads.

## Limitations

Static records only. The benchmark includes recorder allocation and excludes network latency. No throughput guarantee.

[Contribute](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT](LICENSE)
