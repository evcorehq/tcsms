# commandapi

```go
import "github.com/evcorehq/tcsms/commandapi"
```

Package commandapi serves the operator commands of tcsms over HTTP. An operator,
or a test rig that plays the operator, asks the CSMS to send an OCPP operation
to a station. The CSMS sends it through the Command API of the engine (package
github.com/evcorehq/ocppapi/command) and returns the station's answer.

There is one route:

```text
POST /stations/{id}/commands/{action}
```

id is the identity of the station, percent-encoded. action is the name of a
message that the CSMS sends. The operator does not say the OCPP version: the
engine knows it from the connection of the station.

The body is the payload of the request as OCPP 2.1 writes it (Part 2, chapter
Messages), for a station of every version. The engine puts it in the words of
the version of the station. The messages that only OCPP 1.6 has, such as
ChangeConfiguration, have the payload of OCPP 1.6.

The answer is the payload of the response, with one more member, exchange: the
CALL that the station got and the CALLRESULT that it sent, as they went over the
wire. Its member omitted has the required fields that the version of the station
has no place for:

```text
POST /stations/CP001/commands/RequestStopTransaction
{"transactionId": "4182"}

200 {
  "status": "Accepted",
  "exchange": {
    "ocppVersion": "1.6",
    "action": "RemoteStopTransaction",
    "request": {"transactionId": 4182},
    "response": {"status": "Accepted"}
  }
}
```

Commands to one station run one after the other, as the engine sends them.

The package reference also explains:

- [The limit of a list](https://pkg.go.dev/github.com/evcorehq/tcsms/commandapi#hdr-The_limit_of_a_list)
- [Errors](https://pkg.go.dev/github.com/evcorehq/tcsms/commandapi#hdr-Errors)

## Example

The operator asks the CSMS to soft-reset Charge Point CP001.

```go
package main

import (
    "context"
    "fmt"
    "io"
    "net"
    "net/http"
    "net/http/httptest"
    "strings"

    "github.com/evcorehq/ocppapi/command"
    "github.com/evcorehq/ocppapi/ocpp21/types"
    "github.com/evcorehq/tcsms/commandapi"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
)

// engine stands in for the engine's Command API: it accepts every Reset.
type engine struct {
    command.UnimplementedCommandServiceServer
}

func (engine) Reset(
    context.Context,
    *command.ResetRequest,
) (*command.ResetResponse, error) {
    answer := new(command.ResetResponse)
    answer.Status = types.ResetStatusEnumType_RESET_STATUS_ENUM_TYPE_ACCEPTED

    return answer, nil
}

// The operator asks the CSMS to soft-reset Charge Point CP001.
func main() {
    ctx := context.Background()

    listener, _ := new(net.ListenConfig).Listen(ctx, "tcp", "127.0.0.1:0")
    server := grpc.NewServer()
    command.RegisterCommandServiceServer(server, engine{
        UnimplementedCommandServiceServer: command.
            UnimplementedCommandServiceServer{},
    })

    go func() { _ = server.Serve(listener) }()

    defer server.Stop()

    conn, _ := grpc.NewClient(
        listener.Addr().String(),
        grpc.WithTransportCredentials(insecure.NewCredentials()),
    )
    defer func() { _ = conn.Close() }()

    api := httptest.NewServer(
        commandapi.NewHandler(conn),
    )
    defer api.Close()

    request, _ := http.NewRequestWithContext(
        ctx, http.MethodPost, api.URL+"/stations/CP001/commands/Reset",
        strings.NewReader(`{"type":"Soft"}`),
    )

    response, err := http.DefaultClient.Do(request)
    if err != nil {
        fmt.Println(err)

        return
    }

    defer func() { _ = response.Body.Close() }()

    body, _ := io.ReadAll(response.Body)
    fmt.Print(response.StatusCode, " ", string(body))
}
```

Output:

```text
200 {"status":"Accepted"}
```

## Reference

| Name | What it is |
| --- | --- |
| [`NewHandler`](https://pkg.go.dev/github.com/evcorehq/tcsms/commandapi#NewHandler) | NewHandler returns an http.Handler that serves the operator commands through engine, a connection to the APIs of the engine (package engineapi). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/tcsms/commandapi).
This package is part of [`tcsms`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
