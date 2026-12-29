//go:build !unit && !integration

package renewal_test

import (
	"context"
	"errors"
	"testing"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/ocpp21/types"
	"github.com/evcorehq/tcsms/renewal"
	"google.golang.org/grpc"
)

// commands is the Command API with a station that answers status.
type commands struct {
	err    error
	got    *command.CertificateSignedRequest
	status types.CertificateSignedStatusEnumType
}

func (c *commands) CertificateSigned(
	_ context.Context,
	request *command.CertificateSignedRequest,
	_ ...grpc.CallOption,
) (*command.CertificateSignedResponse, error) {
	c.got = request

	if c.err != nil {
		return nil, c.err
	}

	answer := new(command.CertificateSignedResponse)
	answer.Status = c.status

	return answer, nil
}

// The Charging Station gets the chain with the certificateType of its request
// (A02.FR.14) and the requestId of the request
// (A02.FR.25), and its status is the answer.
//
//nolint:revive // the generated names are long
func TestSenders(t *testing.T) {
	t.Parallel()

	const (
		accepted = types.
				CertificateSignedStatusEnumType_CERTIFICATE_SIGNED_STATUS_ENUM_TYPE_ACCEPTED
		rejected = types.
				CertificateSignedStatusEnumType_CERTIFICATE_SIGNED_STATUS_ENUM_TYPE_REJECTED
		forStation = types.
				CertificateSigningUseEnumType_CERTIFICATE_SIGNING_USE_ENUM_TYPE_CHARGING_STATION_CERTIFICATE
		forV2G = types.
			CertificateSigningUseEnumType_CERTIFICATE_SIGNING_USE_ENUM_TYPE_V2_G_CERTIFICATE
		forV2G20 = types.
				CertificateSigningUseEnumType_CERTIFICATE_SIGNING_USE_ENUM_TYPE_V2_G20_CERTIFICATE
		chain = "CHAIN"
	)

	requestID := int32(7)

	for _, test := range []struct {
		build  func(renewal.Commands) renewal.Sender
		err    error
		use    types.CertificateSigningUseEnumType
		status types.CertificateSignedStatusEnumType
		want   bool
	}{
		{renewal.Station, nil, forStation, accepted, true},
		{renewal.Station, nil, forStation, rejected, false},
		{renewal.Station, errEngine, forStation, accepted, false},
		{renewal.V2G, nil, forV2G, accepted, true},
		{renewal.V2G20, nil, forV2G20, accepted, true},
	} {
		api := &commands{err: test.err, got: nil, status: test.status}

		got, err := test.build(api)(
			t.Context(), stationID, chain, &requestID,
		)
		if got != test.want || !errors.Is(err, test.err) {
			t.Errorf("%v: %t, %v; want %t, %v",
				test.status, got, err, test.want, test.err)
		}

		if api.got.GetStationId() != stationID ||
			api.got.GetCertificateChain() != chain ||
			api.got.GetCertificateType() != test.use ||
			api.got.GetRequestId() != requestID {
			t.Errorf("request = %v", api.got)
		}
	}
}
