// Package commandapi serves the operator commands of tcsms over HTTP. An
// operator, or a test rig that plays the operator, asks the CSMS to send an
// OCPP operation to a station. The CSMS sends it through the Command API of the
// engine (package github.com/evcorehq/ocppapi/command) and returns the
// station's answer.
//
// There is one route:
//
//	POST /stations/{id}/commands/{action}
//
// id is the identity of the station, percent-encoded. action is the name of
// a message that the CSMS sends. The operator does not say the OCPP version:
// the engine knows it from the connection of the station.
//
// The body is the payload of the request as OCPP 2.1 writes it (Part 2,
// chapter Messages), for a station of every version. The engine puts it in the
// words of the version of the station. The messages that only OCPP 1.6 has,
// such as ChangeConfiguration, have the payload of OCPP 1.6.
//
// The answer is the payload of the response, with one more member, exchange:
// the CALL that the station got and the CALLRESULT that it sent, as they went
// over the wire. Its member omitted has the required fields that the version of
// the station has no place for:
//
//	POST /stations/CP001/commands/RequestStopTransaction
//	{"transactionId": "4182"}
//
//	200 {
//	  "status": "Accepted",
//	  "exchange": {
//	    "ocppVersion": "1.6",
//	    "action": "RemoteStopTransaction",
//	    "request": {"transactionId": 4182},
//	    "response": {"status": "Accepted"}
//	  }
//	}
//
// Commands to one station run one after the other, as the engine sends them.
//
// # The limit of a list
//
// A Charging Station of OCPP 2.0.1 or 2.1 reports how many items one request
// may have with the Variable ItemsPerMessage, and the CSMS "SHALL NOT send
// more" (B05.FR.11, B06.FR.05, N04.FR.09 and N06.FR.04). The handler keeps
// the value when the operator reads it with GetVariables. Then it sends a
// longer SetVariables, GetVariables, SetVariableMonitoring or
// ClearVariableMonitoring as several requests, one after the other, and
// returns the results of all of them as one answer, without exchange. When one
// of them fails, the answer is its error, and the earlier ones have run. The
// values are in memory: after a restart the operator reads them again.
//
// # Errors
//
// A request the API refuses gets a JSON object with one member, error:
//
//	400  the body is no valid payload, the engine finds that it breaks a
//	     rule of the spec, or the OCPP version of the station has no words
//	     for a field or a value; nothing was sent
//	404  no such action in any OCPP version, or no such route
//	405  a method the route does not have
//	409  the OCPP version of the station does not have the command, or the
//	     engine has not accepted the station yet and the spec forbids the
//	     command until then; nothing was sent
//	413  a body over 64 KiB
//	502  the station answered with a CALLERROR, or the engine failed
//	503  the station is not connected, or the engine cannot be
//	     reached; nothing was sent
//	504  the station sent no answer in time; the operation may or may
//	     not have run
//
// The API has no authentication and no TLS. Serve it only on a trusted
// network, such as a test rig or the host of a demo: anyone who reaches it
// can send any command to any station.
package commandapi
