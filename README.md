# go-uid

Go package providing a common interface for generating unique identifiers

## Documentation

Documentation is incomplete at this time.

### ULIDs

Use `uid.NewProvider(ctx, "ulid://")` to generate identifiers with
[oklog/ulid](https://github.com/oklog/ulid). Each call to `provider.UID(ctx)`
returns a new identifier whose `String()` and `Value()` both provide the
canonical 26-character ULID string.

```sh
go run ./cmd/uid -uri ulid://
```

## Important

Although the interfaces in this package are nearly stable in advance of a `v1.0.0` release they may still change.

## See also

* https://github.com/aaronland/go-uid-snowflake
* https://github.com/aaronland/go-uid-proxy