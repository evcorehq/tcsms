//go:build !functional && !integration

package tui

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// The operations that more than one test uses.
const (
	requestStart     = "RequestStartTransaction"
	getConfiguration = "GetConfiguration"
	reserveNow       = "ReserveNow"
	sendLocalList    = "SendLocalList"
	clearProfile     = "ClearChargingProfile"
	resetStation     = "Reset"
	getCertificates  = "GetInstalledCertificateIds"
	integer          = "integer"
)

// operationOf returns the operation with the given name.
//
//nolint:ireturn // the descriptor has no other type
func operationOf(t *testing.T, name string) protoreflect.MethodDescriptor {
	t.Helper()

	for _, operation := range operations() {
		if string(operation.Name()) == name {
			return operation
		}
	}

	t.Fatalf("no operation %s", name)

	return nil
}

// Objects of the payloads.
const (
	profile = `{"stackLevel":0}`
	card    = `{"idToken":"CARD-1","type":"ISO14443"}`
	expiry  = "2027-01-31T08:00:00Z"
)

// payloadCase is what the user enters for an operation, and the payload.
type payloadCase struct {
	operation string
	texts     []string
	want      string
}

// payloadCases returns the cases of [TestPayload].
func payloadCases() []payloadCase {
	return []payloadCase{
		{"ClearCache", nil, `{}`},
		{resetStation, []string{"Soft"}, `{"type":"Soft"}`},
		{
			requestStart,
			[]string{"", "", card, "3", ""},
			`{"idToken":` + card + `,"remoteStartId":3}`,
		},
		{
			requestStart,
			[]string{"1", "", card, "3", profile},
			`{"evseId":1,"idToken":` + card +
				`,"remoteStartId":3,"chargingProfile":` + profile + `}`,
		},
		{
			"RequestStopTransaction",
			[]string{`a"<b`},
			`{"transactionId":"a\"<b"}`,
		},
		{getConfiguration, []string{""}, `{}`},
		{getConfiguration, []string{"A, B"}, `{"key":["A","B"]}`},
		{
			getCertificates,
			[]string{"CSMSRootCertificate"},
			`{"certificateType":["CSMSRootCertificate"]}`,
		},
		{
			reserveNow,
			[]string{"", expiry, "", card},
			`{"id":null,"expiryDateTime":"` + expiry +
				`","idToken":` + card + `}`,
		},
		{
			sendLocalList,
			[]string{`[{"idToken":` + card + `}]`, "7", "Full"},
			`{"localAuthorizationList":[{"idToken":` + card + `}],` +
				`"versionNumber":7,"updateType":"Full"}`,
		},
		{clearProfile, nil, `{}`},
		{
			clearProfile,
			[]string{"", `{"evseId":0}`},
			`{"chargingProfileCriteria":{"evseId":0}}`,
		},
		{
			"SetChargingProfile",
			[]string{"1", profile},
			`{"evseId":1,"chargingProfile":` + profile + `}`,
		},
		{
			"UnlockConnector", nil,
			`{"evseId":null,"connectorId":null}`,
		},
		{
			"ChangeConfiguration",
			[]string{"Key", ""},
			`{"key":"Key","value":""}`,
		},
	}
}

func TestPayload(t *testing.T) {
	t.Parallel()

	for _, test := range payloadCases() {
		all := parameters(operationOf(t, test.operation))
		for index, text := range test.texts {
			all[index].text = text
		}

		got := payload(all)
		if got != test.want || !json.Valid([]byte(got)) {
			t.Errorf(
				"%s: payload = %s, want %s", test.operation, got, test.want,
			)
		}
	}
}

// Hints that more than one field has.
const (
	optionalInteger = "integer, optional"
	oneOf           = "one of"
	object          = "JSON object"
	optionalObject  = "JSON object, optional"
)

func TestHint(t *testing.T) {
	t.Parallel()

	tests := map[string][]string{
		requestStart: {
			optionalInteger, optionalObject, object, integer, optionalObject,
		},
		"RequestStopTransaction": {"text"},
		resetStation:             {oneOf, optionalInteger},
		reserveNow: {
			integer, "dateTime", "text, optional", object, optionalInteger,
			optionalObject,
		},
		sendLocalList: {"JSON array, optional", integer, oneOf},
		"GetLog": {
			object, oneOf, integer, optionalInteger, optionalInteger,
		},
		clearProfile:           {optionalInteger, optionalObject},
		"GetCompositeSchedule": {integer, "one of, optional", integer},
		"SetChargingProfile":   {integer, object},
		getConfiguration:       {"a comma between items, optional"},
		getCertificates:        {oneOf},
		"CertificateSigned": {
			"text", "one of, optional", optionalInteger,
		},
	}

	for name, want := range tests {
		all := parameters(operationOf(t, name))

		got := make([]string, 0, len(all))
		for _, each := range all {
			got = append(got, each.hint())
		}

		if !slices.Equal(got, want) {
			t.Errorf("hints of %s = %q, want %q", name, got, want)
		}
	}
}

// The first option of an optional enumeration leaves the field out.
func TestOptions(t *testing.T) {
	t.Parallel()

	unit := parameters(operationOf(t, "GetCompositeSchedule"))[1].options()
	want := []string{"", "W", "A"}

	if !slices.Equal(unit, want) {
		t.Errorf("options = %q, want %q", unit, want)
	}

	reset := parameters(operationOf(t, resetStation))[0].options()
	if slices.Contains(reset, "") || !slices.Contains(reset, "Soft") {
		t.Errorf("options of a required field = %q, want Soft and no empty one",
			reset)
	}
}

// The window offers the values that OCPP 1.6 has, so the first one is a good
// start.
func TestOptions16(t *testing.T) {
	t.Parallel()

	const (
		csmsRoot         = "CSMSRootCertificate"
		manufacturerRoot = "ManufacturerRootCertificate"
	)

	for name, want := range map[string][]string{
		"InstallCertificate": {manufacturerRoot, csmsRoot},
		getCertificates:      {csmsRoot, manufacturerRoot},
		"CertificateSigned":  {"", "ChargingStationCertificate"},
		resetStation:         {"Immediate", "Soft", "Hard"},
		"GetLog":             {"DiagnosticsLog", "SecurityLog"},
		sendLocalList:        {"Differential", "Full"},
	} {
		found := []string{}

		for _, each := range parameters(operationOf(t, name)) {
			found = append(found, each.options()...)
		}

		if !slices.Equal(found, want) {
			t.Errorf("options of %s = %q, want %q", name, found, want)
		}
	}
}

// The window has the commands of OCPP 1.6 only: SetVariables came with OCPP
// 2.0.1.
func TestOperations(t *testing.T) {
	t.Parallel()

	for _, operation := range operations() {
		if operation.Name() == "SetVariables" {
			t.Error("the window has a command that OCPP 1.6 does not have")
		}
	}

	_ = operationOf(t, getConfiguration)
}

func TestCheck(t *testing.T) {
	t.Parallel()

	start := parameters(operationOf(t, requestStart))
	stop := parameters(operationOf(t, "RequestStopTransaction"))[0]

	until := parameters(operationOf(t, reserveNow))[1]
	list := parameters(operationOf(t, sendLocalList))[0]

	tests := []struct {
		parameter *parameter
		text      string
		want      error
	}{
		{start[0], "", nil},
		{start[0], "-1", nil},
		{start[0], "x", errNotInteger},
		{start[0], "1.5", errNotInteger},
		{start[0], "2147483648", errNotInteger},
		{start[2], "", errNotObject},
		{start[2], card, nil},
		{start[3], "4182", nil},
		{start[3], "", errNotInteger},
		{start[4], "", nil},
		{start[4], "{}", nil},
		{start[4], "null", errNotObject},
		{start[4], "{", errNotObject},
		{stop, "4182", nil},
		{stop, "", nil},
		{until, "2027-01-31T08:00:00+01:00", nil},
		{until, "2027-01-31", errNotTime},
		{until, "", errNotTime},
		{list, "", nil},
		{list, `[{"idToken":{}}]`, nil},
		{list, "{}", errNotArray},
		{list, "null", errNotArray},
	}

	for _, test := range tests {
		got := test.parameter.check(test.text)
		if !errors.Is(got, test.want) {
			t.Errorf(
				"%s: check(%q) = %v, want %v",
				test.parameter.name(), test.text, got, test.want,
			)
		}
	}
}

// TestCommandSection checks that the window names the section of each
// operation.
func TestCommandSection(t *testing.T) {
	t.Parallel()

	for _, operation := range operations() {
		if commandSection(string(operation.Name())) == "" {
			t.Errorf("no section for %s", operation.Name())
		}
	}
}

func TestIndented(t *testing.T) {
	t.Parallel()

	if got := indented(`{"a":1}`); got != "{\n  \"a\": 1\n}" {
		t.Errorf("indented = %q", got)
	}

	if got := indented("no JSON"); got != "no JSON" {
		t.Errorf("indented without JSON = %q", got)
	}
}
