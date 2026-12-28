# postgres

```go
import "github.com/evcorehq/tcsms/postgres"
```

Package postgres keeps the data of tcsms in PostgreSQL 19 or later.

Every table lives in the PostgreSQL schema tcsms, so tcsms can share a database
with the engine, whose pieces keep their own schemas.

[Migrate] creates and updates the tables. It runs the embedded migrations (files
NNNN_name.up.sql) in version order, each once, with golang-migrate, and keeps
the version in tcsms.migration. [TokenStore] is the [token.Store] on the table
tcsms.token, and [BootStore] is the [boot.Store] on the table tcsms.boot_answer.

The package reference also explains:

- [Getting started](https://pkg.go.dev/github.com/evcorehq/tcsms/postgres#hdr-Getting_started)
- [The SQL](https://pkg.go.dev/github.com/evcorehq/tcsms/postgres#hdr-The_SQL)

## Reference

| Name | What it is |
| --- | --- |
| [`Migrate`](https://pkg.go.dev/github.com/evcorehq/tcsms/postgres#Migrate) | Migrate brings the schema tcsms of db up to date with golang-migrate. |
| [`BootStore`](https://pkg.go.dev/github.com/evcorehq/tcsms/postgres#BootStore) | BootStore is the boot.Store on the table boot_answer. |
| [`NewBootStore`](https://pkg.go.dev/github.com/evcorehq/tcsms/postgres#NewBootStore) | NewBootStore returns a BootStore on conn. |
| [`TokenStore`](https://pkg.go.dev/github.com/evcorehq/tcsms/postgres#TokenStore) | TokenStore is the token.Store on the token table. |
| [`NewTokenStore`](https://pkg.go.dev/github.com/evcorehq/tcsms/postgres#NewTokenStore) | NewTokenStore returns a TokenStore on conn. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/tcsms/postgres).
This package is part of [`tcsms`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[BootStore]: https://pkg.go.dev/github.com/evcorehq/tcsms/postgres#BootStore
[Migrate]: https://pkg.go.dev/github.com/evcorehq/tcsms/postgres#Migrate
[TokenStore]: https://pkg.go.dev/github.com/evcorehq/tcsms/postgres#TokenStore
[boot.Store]: https://pkg.go.dev/github.com/evcorehq/tcsms/boot#Store
[token.Store]: https://pkg.go.dev/github.com/evcorehq/tcsms/token#Store
