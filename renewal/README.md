# renewal

```go
import "github.com/evcorehq/tcsms/renewal"
```

Package renewal renews the certificates of stations: it answers the Certificate
Signing Requests that they send, and has a Certificate Authority of its own sign
them (OCPP 1.6 Security Whitepaper, and OCPP 2.0.1 and 2.1 Part 2, use cases A02
and A03).

The versions have the same rules, so a [Renewer] serves the stations of every
version. The engine writes CertificateSigned in the one of the station. The text
below uses the words of OCPP 1.6.

A renewal has four steps:

1. An operator sends TriggerMessage with SignChargingStationCertificate (package
   commandapi), or the Charge Point finds that its certificate ends soon. A
   Charge Point of OCPP 1.6 gets that command as ExtendedTriggerMessage with
   SignChargePointCertificate.
2. The Charge Point sends SignCertificate, and the engine asks this CSMS.
   [Renewer.SignCertificate] checks the request and accepts it.
3. [Renewer.Run] signs the request with the [Authority], and sends the
   certificate with CertificateSigned through the engine's Command API.
4. The Charge Point connects again with the new certificate.

The answer of step 2 does not wait for the signature: a real Certificate
Authority can take minutes.

The package reference also explains:

- [Checks](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#hdr-Checks)
- [A Certificate Authority for tests](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#hdr-A_Certificate_Authority_for_tests)

## Reference

| Name | What it is |
| --- | --- |
| [`Authority`](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#Authority) |  |
| [`LoadAuthority`](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#LoadAuthority) | LoadAuthority reads the certificate and the private key of the Authority from two PEM files. |
| [`Commands`](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#Commands) | Commands sends a signed certificate to a station of any OCPP version. |
| [`Renewer`](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#Renewer) | Renewer renews one kind of certificate of the stations. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#New) | New returns a Renewer that has authority sign the requests, and sends the certificates with send: Station. |
| [`NewV2G`](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#NewV2G) | NewV2G returns a Renewer for the V2G certificates of the stations, which they show to an EV (ISO 15118). |
| [`Sender`](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#Sender) | Sender sends a certificate chain to a station with CertificateSigned, and says whether the station accepted it. |
| [`Station`](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#Station) | Station returns the Sender for the certificates of the stations themselves. |
| [`V2G`](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#V2G) | V2G returns the Sender for the V2G certificates of the Charging Stations of OCPP 2.0.1 and 2.1. |
| [`V2G20`](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#V2G20) | V2G20 is V2G for the V2G certificates of ISO 15118-20, which only OCPP 2.1 has. |
| [`Stations`](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#Stations) | Stations gives what the engine knows about a station. |
| [`Validity`](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#Validity) | Validity is how long a certificate of an Authority is valid, unless the certificate of the Authority ends before. |
| [`ErrNotAuthority`](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#ErrNotAuthority) | ErrNotAuthority is returned by LoadAuthority when the certificate is not the one of a Certificate Authority. |
| [`ErrRefused`](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#ErrRefused) | ErrRefused is returned by Renewer.SignCertificate for a Certificate Signing Request that the CSMS does not get signed. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/tcsms/renewal).
This package is part of [`tcsms`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Authority]: https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#Authority
[Renewer.Run]: https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#Renewer.Run
[Renewer.SignCertificate]: https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#Renewer.SignCertificate
[Renewer]: https://pkg.go.dev/github.com/evcorehq/tcsms/renewal#Renewer
