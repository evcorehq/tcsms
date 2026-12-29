package renewal

import (
	"context"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/ocpp21/types"
	"google.golang.org/grpc"
)

// Sender sends a certificate chain to a station with CertificateSigned, and
// says whether the station accepted it. requestID is the one of the request, or
// nil when it has none: only OCPP 2.1 has it.
type Sender func(
	ctx context.Context,
	stationID string,
	chain string,
	requestID *int32,
) (accepted bool, err error)

// Commands sends a signed certificate to a station of any OCPP version. The
// client of the Command API is one.
type Commands interface {
	CertificateSigned(
		ctx context.Context,
		request *command.CertificateSignedRequest,
		options ...grpc.CallOption,
	) (*command.CertificateSignedResponse, error)
}

// The status Accepted and the certificateType of the certificates that a
// [Renewer] gets signed.
//
//nolint:revive // the generated names are long
const (
	certificateAccepted = types.
				CertificateSignedStatusEnumType_CERTIFICATE_SIGNED_STATUS_ENUM_TYPE_ACCEPTED
	stationCertificate = types.
				CertificateSigningUseEnumType_CERTIFICATE_SIGNING_USE_ENUM_TYPE_CHARGING_STATION_CERTIFICATE
	v2gCertificate = types.
			CertificateSigningUseEnumType_CERTIFICATE_SIGNING_USE_ENUM_TYPE_V2_G_CERTIFICATE
	v2g20Certificate = types.
				CertificateSigningUseEnumType_CERTIFICATE_SIGNING_USE_ENUM_TYPE_V2_G20_CERTIFICATE
)

// Station returns the Sender for the certificates of the stations themselves.
// It sets the certificateType to ChargingStationCertificate (A02.FR.14), and
// sends the requestId of the request (A02.FR.25). OCPP 1.6 has only this
// certificate, so its message has no certificateType.
func Station(commands Commands) Sender {
	return senderOf(commands, stationCertificate)
}

// V2G returns the Sender for the V2G certificates of the Charging Stations of
// OCPP 2.0.1 and 2.1. It sets the certificateType to V2GCertificate.
func V2G(commands Commands) Sender {
	return senderOf(commands, v2gCertificate)
}

// V2G20 is [V2G] for the V2G certificates of ISO 15118-20, which only OCPP 2.1
// has. It sets the certificateType to V2G20Certificate.
func V2G20(commands Commands) Sender {
	return senderOf(commands, v2g20Certificate)
}

// senderOf returns the Sender for one certificateType.
func senderOf(
	commands Commands,
	use types.CertificateSigningUseEnumType,
) Sender {
	return func(
		ctx context.Context, stationID, chain string, requestID *int32,
	) (bool, error) {
		answer, err := commands.CertificateSigned(
			ctx, &command.CertificateSignedRequest{
				StationId:        stationID,
				CertificateChain: chain,
				CertificateType:  use,
				RequestId:        requestID,
				CustomData:       nil,
			},
		)

		//nolint:wrapcheck // the Renewer wraps it
		return answer.GetStatus() == certificateAccepted, err
	}
}
