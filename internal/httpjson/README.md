# httpjson

```go
import "github.com/evcorehq/tcsms/internal/httpjson"
```

Only this module can import this package.

Package httpjson reads and writes the JSON bodies of the HTTP API of tcsms.

## Reference

| Name | What it is |
| --- | --- |
| [`Error`](https://pkg.go.dev/github.com/evcorehq/tcsms/internal/httpjson#Error) | Error writes a refused request: the status code and {"error": message}. |
| [`NotAllowed`](https://pkg.go.dev/github.com/evcorehq/tcsms/internal/httpjson#NotAllowed) | NotAllowed answers 405 with the methods of the route in allow. |
| [`Read`](https://pkg.go.dev/github.com/evcorehq/tcsms/internal/httpjson#Read) | Read decodes the request body into target. |
| [`Write`](https://pkg.go.dev/github.com/evcorehq/tcsms/internal/httpjson#Write) | Write writes body as the JSON answer with the status code. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/tcsms/internal/httpjson).
This package is part of [`tcsms`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
