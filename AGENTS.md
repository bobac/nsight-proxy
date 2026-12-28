# nsight-proxy

Use synthetic XML fixtures. Do not load real API keys, call N-Sight or overwrite the tracked getdata executable.

Check both the Go version from go.mod and stable with GOTOOLCHAIN=local.

```sh
go test -mod=readonly -count=1 ./...
tempdir=$(mktemp -d)
go build -mod=readonly -o "$tempdir/" ./...
git status --short
```

Keep generated binaries out of Git. Review dependency updates manually.
