# fleet

```go
import "github.com/evcorehq/tcsms/fleet"
```

Package fleet rebuilds the state of the Charge Points from the events of the
engine's Events API (github.com/evcorehq/ocppapi). It knows the events of OCPP
1.6 only.

[Fleet] is the state: which Charge Points are connected, the status of each
connector, the open transactions and the latest meter values. Apply changes it
with one event. It keeps what the Charge Points reported, and it applies no OCPP
rule: that is the engine's work.

[Log] keeps the events with the state they lead to. It drops an event that
arrives twice, because the Events API delivers at least once. It can also
rebuild the state at an earlier event, so a program can show the past.

Both hold a limited number of samples, status changes and events, so a program
can run for a long time. Nothing is stored: after a restart, the program reads
the events again.

Heartbeat and Authorize are not events, so they do not show here.

## Example

```go
log := fleet.NewLog(1000)

connected := &events.Event{
    EventId:   "1",
    StationId: "CP001",
    Body: &events.Event_Ocpp16{
        Ocpp16: &events16.Event{Body: &events16.Event_Connected{
            Connected: &events16.Connected{Subprotocol: "ocpp1.6"},
        }},
    },
}

fmt.Println(log.Append(connected))
fmt.Println(log.Append(connected)) // delivered twice

for _, station := range log.Now().Stations() {
    fmt.Println(station.ID, station.Connected, station.Subprotocol)
}

fmt.Println(log.LastEventID())
```

Output:

```text
true
false
CP001 true ocpp1.6
1
```

## Reference

| Name | What it is |
| --- | --- |
| [`Connector`](https://pkg.go.dev/github.com/evcorehq/tcsms/fleet#Connector) | Connector is what a Charge Point reported about one connector. |
| [`Fleet`](https://pkg.go.dev/github.com/evcorehq/tcsms/fleet#Fleet) | Fleet is the state of every Charge Point that sent an event. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/tcsms/fleet#New) | New returns a Fleet without Charge Points. |
| [`Log`](https://pkg.go.dev/github.com/evcorehq/tcsms/fleet#Log) | Log keeps the last events and the state they lead to. |
| [`NewLog`](https://pkg.go.dev/github.com/evcorehq/tcsms/fleet#NewLog) | NewLog returns an empty Log that keeps the last limit events, at least one. |
| [`Quantity`](https://pkg.go.dev/github.com/evcorehq/tcsms/fleet#Quantity) | Quantity is what a series of samples measures. |
| [`Sample`](https://pkg.go.dev/github.com/evcorehq/tcsms/fleet#Sample) | Sample is a measured value. |
| [`Station`](https://pkg.go.dev/github.com/evcorehq/tcsms/fleet#Station) | Station is what one Charge Point reported. |
| [`StatusChange`](https://pkg.go.dev/github.com/evcorehq/tcsms/fleet#StatusChange) | StatusChange is the moment a connector took a status. |
| [`Transaction`](https://pkg.go.dev/github.com/evcorehq/tcsms/fleet#Transaction) | Transaction is an open transaction. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/tcsms/fleet).
This package is part of [`tcsms`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Fleet]: https://pkg.go.dev/github.com/evcorehq/tcsms/fleet#Fleet
[Log]: https://pkg.go.dev/github.com/evcorehq/tcsms/fleet#Log
