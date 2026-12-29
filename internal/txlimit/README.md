# txlimit

```go
import "github.com/evcorehq/tcsms/internal/txlimit"
```

Only this module can import this package.

Package txlimit checks the limit of a transaction (OCPP 2.1,
TransactionLimitType) that comes from outside tcsms.

## Reference

| Name | What it is |
| --- | --- |
| [`Check`](https://pkg.go.dev/github.com/evcorehq/tcsms/internal/txlimit#Check) | Check returns ErrInvalid when limit has no part, or a part out of its range (TransactionLimitType). |
| [`ErrInvalid`](https://pkg.go.dev/github.com/evcorehq/tcsms/internal/txlimit#ErrInvalid) | ErrInvalid is returned by Check. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/tcsms/internal/txlimit).
This package is part of [`tcsms`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
