//go:build !unit && !integration

package commandapi_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/ocpp21/types"
	"github.com/evcorehq/ocppapi/specjson"
	"github.com/evcorehq/tcsms/commandapi"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// The station and the paths of the tests.
const (
	stationID   = "CP 1/A"
	stationPath = "/stations/CP%201%2FA/commands/"
	pathReset   = stationPath + "Reset"
	softReset   = `{"type":"Soft"}`
	accepted    = `{"status":"Accepted"}`
	emptyJSON   = `{}`
	newline     = "\n"
	evseID      = 1
	first       = 0
	// maxBodyBytes is the largest body the API reads, 64 KiB.
	maxBodyBytes = 64 << 10
)

// errNoAnswer reports a fake engine with no answer of the right type.
var errNoAnswer = errors.New("fake engine: no answer of this type")

// fakeEngine is a connection to an engine. It keeps the last command, and
// answers it with answer, in the JSON of the spec, or with err.
type fakeEngine struct {
	grpc.ClientConnInterface

	request proto.Message
	err     error
	answer  string
	method  string
}

func (f *fakeEngine) Invoke(
	_ context.Context,
	method string,
	args, reply any,
	_ ...grpc.CallOption,
) error {
	request, isRequest := args.(proto.Message)
	answer, isAnswer := reply.(proto.Message)

	if !isRequest || !isAnswer {
		return errNoAnswer
	}

	f.method = path.Base(method)
	f.request = request

	if f.err != nil {
		return f.err
	}

	//nolint:wrapcheck // a fake
	return specjson.Unmarshal([]byte(f.answer), answer)
}

// newEngine returns a fake engine that answers with answer.
func newEngine(answer string) *fakeEngine {
	return &fakeEngine{
		ClientConnInterface: nil,
		request:             nil,
		err:                 nil,
		answer:              answer,
		method:              "",
	}
}

// post sends POST target with body to a handler on engine and returns the
// status code and the body of the answer.
func post(
	t *testing.T,
	engine *fakeEngine,
	method, target, body string,
) (int, string) {
	t.Helper()

	return serve(t, commandapi.NewHandler(engine), method, target, body)
}

// serve sends the request method target with body to handler and returns the
// status code and the body of the answer.
func serve(
	t *testing.T,
	handler http.Handler,
	method, target, body string,
) (int, string) {
	t.Helper()

	request := httptest.NewRequestWithContext(
		t.Context(), method, target, strings.NewReader(body),
	)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Errorf("%s %s: Content-Type = %q, want application/json",
			method, target, recorder.Header().Get("Content-Type"))
	}

	return recorder.Code, recorder.Body.String()
}

// The engine gets the request with the station of the path. The answer is the
// response, with the CALL and the CALLRESULT as they went over the wire.
func TestReset(t *testing.T) {
	t.Parallel()

	const answer = `{"exchange":{"action":"Reset","ocppVersion":"1.6",` +
		`"request":{"type":"Soft"},"response":{"status":"Accepted"}},` +
		`"status":"Accepted"}`

	engine := newEngine(answer)

	code, body := post(t, engine, http.MethodPost, pathReset, softReset)
	if code != http.StatusOK || body != answer+newline {
		t.Fatalf("POST Reset = %d %q; want 200 %s", code, body, answer)
	}

	request, isReset := engine.request.(*command.ResetRequest)
	if !isReset || engine.method != "Reset" ||
		request.GetStationId() != stationID ||
		request.GetType() != command.ResetEnumType_RESET_ENUM_TYPE_SOFT {
		t.Errorf("engine got %s %v", engine.method, engine.request)
	}
}

// RequestStartTransaction with a charging profile (OCPP 2.1, Messages, section
// 1.68): nested enumerations, and decimals kept digit for digit.
func TestRequestStartTransaction(t *testing.T) {
	t.Parallel()

	engine := newEngine(`{"status":"Rejected"}`)

	const payload = `{"evseId":1,"idToken":{"idToken":"04A2B3C4",` +
		`"type":"ISO14443"},"remoteStartId":7,"chargingProfile":{"id":7,` +
		`"stackLevel":0,"chargingProfilePurpose":"TxProfile",` +
		`"chargingProfileKind":"Absolute","chargingSchedule":[{"id":1,` +
		`"chargingRateUnit":"A","minChargingRate":6.10,` +
		`"chargingSchedulePeriod":[{"startPeriod":0,"limit":16.25}]}]}}`

	code, body := post(t, engine, http.MethodPost,
		stationPath+"RequestStartTransaction", payload)
	if code != http.StatusOK || body != `{"status":"Rejected"}`+newline {
		t.Fatalf("POST RequestStartTransaction = %d %q", code, body)
	}

	request, isStart := engine.request.(*command.RequestStartTransactionRequest)
	profile := request.GetChargingProfile()
	schedule := profile.GetChargingSchedule()[first]

	if !isStart || request.GetEvseId() != evseID ||
		request.GetIdToken().GetIdToken() != "04A2B3C4" ||
		profile.GetChargingProfilePurpose() != types.
			ChargingProfilePurposeEnumType_CHARGING_PROFILE_PURPOSE_ENUM_TYPE_TX_PROFILE ||
		schedule.GetMinChargingRate() != "6.10" ||
		schedule.GetChargingSchedulePeriod()[first].GetLimit() != "16.25" {
		t.Errorf("engine got %v; want %s", engine.request, payload)
	}
}

// Each command of the Command API has a route, also the ones that one version
// only has.
func TestCommands(t *testing.T) {
	t.Parallel()

	for action, test := range map[string]struct{ request, response string }{
		"GetConfiguration": {
			`{"key":["HeartbeatInterval","Foo"]}`,
			`{"configurationKey":[{"key":"HeartbeatInterval",` +
				`"readonly":false,"value":"60"}],"unknownKey":["Foo"]}`,
		},
		"SetVariables": {
			`{"setVariableData":[{"attributeValue":"5","component":` +
				`{"name":"OCPPCommCtrlr"},"variable":` +
				`{"name":"HeartbeatInterval"}}]}`,
			`{"setVariableResult":[{"attributeStatus":"RebootRequired",` +
				`"component":{"name":"OCPPCommCtrlr"},` +
				`"variable":{"name":"HeartbeatInterval"}}]}`,
		},
		"UsePriorityCharging": {
			`{"transactionId":"T1","activate":true}`,
			`{"status":"NoProfile"}`,
		},
	} {
		engine := newEngine(test.response)

		code, body := post(
			t, engine, http.MethodPost, stationPath+action, test.request,
		)
		if code != http.StatusOK || body != test.response+newline ||
			engine.method != action {
			t.Errorf("%s = %d %q to %s; want 200 %s",
				action, code, body, engine.method, test.response)
		}
	}
}

// refused is a request the API must refuse with wantCode.
type refused struct {
	method, target, body string
	wantCode             int
}

// badReset is a Reset request with body that the API must refuse with 400.
func badReset(body string) refused {
	return refused{http.MethodPost, pathReset, body, http.StatusBadRequest}
}

// refusedRequests returns the requests the API must refuse, by name.
func refusedRequests() map[string]refused {
	tooLarge := `{"type":"Soft","x":"` + strings.Repeat(
		"x",
		maxBodyBytes,
	) + `"}`

	return map[string]refused{
		"unknown action": {
			http.MethodPost, stationPath + "BootNotification", emptyJSON,
			http.StatusNotFound,
		},
		"no such route": {
			http.MethodPost, "/stations", emptyJSON, http.StatusNotFound,
		},
		"method not allowed": {
			http.MethodGet, pathReset, "", http.StatusMethodNotAllowed,
		},
		"body not JSON":   badReset("type=Soft"),
		"body not object": badReset(`["Soft"]`),
		"two values":      badReset(softReset + emptyJSON),
		"unknown member":  badReset(`{"type":"Soft","x":true}`),
		"unknown enum":    badReset(`{"type":"Medium"}`),
		"no request":      badReset(""),
		// The enumerations of the spec are exact strings.
		"enum case":       badReset(`{"type":"soft"}`),
		"enum punct":      badReset(`{"type":"So-ft"}`),
		"enum zero value": badReset(`{"type":"Unspecified"}`),
		"station in body": badReset(`{"stationId":"CP2","type":"Soft"}`),
		"station by proto name": badReset(
			`{"station_id":"CP2","type":"Soft"}`,
		),
		"body too large": {
			http.MethodPost, pathReset, tooLarge,
			http.StatusRequestEntityTooLarge,
		},
	}
}

func TestRefusedRequests(t *testing.T) {
	t.Parallel()

	for name, test := range refusedRequests() {
		engine := newEngine(accepted)

		code, body := post(t, engine, test.method, test.target, test.body)
		if code != test.wantCode {
			t.Errorf("%s: code = %d %q; want %d",
				name, code, body, test.wantCode)
		}

		if engine.request != nil {
			t.Errorf("%s: the engine got %v; want nothing sent",
				name, engine.request)
		}
	}
}

// The errors of the Command API (package command) become HTTP codes.
func TestEngineErrors(t *testing.T) {
	t.Parallel()

	tests := map[codes.Code]int{
		codes.InvalidArgument:    http.StatusBadRequest,
		codes.FailedPrecondition: http.StatusConflict,
		codes.Unavailable:        http.StatusServiceUnavailable,
		codes.DeadlineExceeded:   http.StatusGatewayTimeout,
		codes.Aborted:            http.StatusBadGateway,
		codes.Internal:           http.StatusBadGateway,
	}

	for grpcCode, want := range tests {
		engine := newEngine(emptyJSON)
		engine.err = status.Error(grpcCode, "engine says no")

		code, body := post(t, engine, http.MethodPost, pathReset, softReset)
		if code != want || !strings.Contains(body, `"error":`) {
			t.Errorf(
				"gRPC %v: answer = %d %q; want %d",
				grpcCode,
				code,
				body,
				want,
			)
		}
	}
}
