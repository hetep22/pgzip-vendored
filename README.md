# pgzip-vendored

A Go module that pins [`github.com/klauspost/pgzip`](https://github.com/klauspost/pgzip)
and vendors it, together with all of its dependencies, into `vendor/` so it builds
with no network access.

| Module | Version | License |
|---|---|---|
| github.com/klauspost/pgzip | v1.3.1 | MIT (`vendor/github.com/klauspost/pgzip/LICENSE`) |
| github.com/klauspost/compress | v1.21.0 | BSD-3-Clause and others (`vendor/github.com/klauspost/compress/LICENSE`) |

## Build / test offline

```sh
GOFLAGS=-mod=vendor GOPROXY=off go test ./...
```

## Updating

```sh
go get github.com/klauspost/pgzip@latest
go mod tidy
go mod vendor
```
