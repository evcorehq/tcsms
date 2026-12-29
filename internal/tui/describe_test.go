//go:build !functional && !integration

package tui

import (
	"image/color"
	"testing"

	"github.com/evcorehq/ocppapi/events"
	events16 "github.com/evcorehq/ocppapi/ocpp16/events"
	"github.com/evcorehq/ocppapi/ocpp16/types"
)

// told is an event and the summary it needs.
type told struct {
	event      *events.Event
	name, text string
}

// wantSummaries fails for each event with another summary.
func wantSummaries(t *testing.T, tests []told) {
	t.Helper()

	colors := newTheme(true)

	for _, test := range tests {
		got := colors.summarize(test.event)
		if got.name != test.name || got.text() != test.text {
			t.Errorf(
				"summarize = %q %q, want %q %q",
				got.name, got.text(), test.name, test.text,
			)
		}
	}
}

func TestSummarizeStation(t *testing.T) {
	t.Parallel()

	wantSummaries(t, []told{
		{connected(), "Connected", "ocpp1.6"},
		{
			disconnected(1001, "going away"),
			"Disconnected", "close code 1001   going away",
		},
		{
			booted(),
			"BootNotification", "Evcore AC-22   Accepted",
		},
		{
			reported(1, faulted, groundFault),
			"StatusNotification", "connector 1   Faulted   GroundFailure",
		},
		{
			reported(1, available, noError),
			"StatusNotification", "connector 1   Available",
		},
		{
			of16(&events16.Event{Body: &events16.Event_CallRefused{
				CallRefused: &events16.CallRefused{
					Action: "Heartbeat", UniqueId: "7", Payload: `{"a":1}`,
					ErrorCode:        "FormationViolation",
					ErrorDescription: "a: not allowed",
				},
			}}),
			callRefused,
			"Heartbeat   FormationViolation   a: not allowed",
		},
	})
}

// TestSummarizeProgress checks the words and the color of an upload and of
// an update that go on, end or fail.
func TestSummarizeProgress(t *testing.T) {
	t.Parallel()

	upload := func(status events16.DiagnosticsStatus) *events.Event {
		return of16(
			&events16.Event{Body: &events16.Event_DiagnosticsStatusNotification{
				DiagnosticsStatusNotification: &events16.
					DiagnosticsStatusNotification{Status: status},
			}},
		)
	}
	update := func(status events16.FirmwareStatus) *events.Event {
		return of16(
			&events16.Event{Body: &events16.Event_FirmwareStatusNotification{
				FirmwareStatusNotification: &events16.
					FirmwareStatusNotification{Status: status},
			}},
		)
	}
	colors := newTheme(true)

	tests := []struct {
		told

		ink color.Color
	}{
		{told{
			upload(events16.DiagnosticsStatus_DIAGNOSTICS_STATUS_UPLOADING),
			diagnosticsStatus, "Uploading",
		}, colors.waiting},
		{told{
			upload(events16.DiagnosticsStatus_DIAGNOSTICS_STATUS_UPLOADED),
			diagnosticsStatus, "Uploaded",
		}, colors.available},
		{told{
			upload(events16.
				DiagnosticsStatus_DIAGNOSTICS_STATUS_UPLOAD_FAILED),
			diagnosticsStatus, "UploadFailed",
		}, colors.faulted},
		{told{
			update(events16.FirmwareStatus_FIRMWARE_STATUS_INSTALLED),
			firmwareStatus, "Installed",
		}, colors.available},
		{told{
			update(events16.FirmwareStatus_FIRMWARE_STATUS_DOWNLOAD_FAILED),
			firmwareStatus, "DownloadFailed",
		}, colors.faulted},
		{told{
			update(events16.
				FirmwareStatus_FIRMWARE_STATUS_INSTALLATION_FAILED),
			firmwareStatus, "InstallationFailed",
		}, colors.faulted},
	}

	for _, test := range tests {
		wantSummaries(t, []told{test.told})

		if got := colors.summarize(test.event).ink; got != test.ink {
			t.Errorf("color of %s = %v, want %v", test.text, got, test.ink)
		}
	}
}

// TestSummarizeSecurity checks the words of the messages of the Security
// Whitepaper.
func TestSummarizeSecurity(t *testing.T) {
	t.Parallel()

	info := "old root"
	notification := &events16.SecurityEventNotification{
		Type:     "InvalidCentralSystemCertificate",
		TechInfo: &info,
	}

	wantSummaries(t, []told{
		{
			of16(
				&events16.Event{Body: &events16.Event_SecurityEventNotification{
					SecurityEventNotification: notification,
				}},
			),
			securityEvent,
			"InvalidCentralSystemCertificate   old root",
		},
		{
			of16(&events16.Event{Body: &events16.Event_LogStatusNotification{
				LogStatusNotification: &events16.LogStatusNotification{
					Status: uploadLogUploaded,
				},
			}}),
			logStatus, "Uploaded",
		},
		{
			of16(
				&events16.Event{
					Body: &events16.Event_SignedFirmwareStatusNotification{
						SignedFirmwareStatusNotification: &events16.
							SignedFirmwareStatusNotification{
							Status: signedFirmwareInvalid,
						},
					},
				},
			),
			signedFirmwareStatus,
			"InvalidSignature",
		},
	})
}

func TestSummarizeTransaction(t *testing.T) {
	t.Parallel()

	message := "Hello"

	wantSummaries(t, []told{
		{
			metered(2, 1, "22.0", "38"),
			"MeterValues", "connector 2   22.0 kW   SoC 38%",
		},
		{
			of16(&events16.Event{Body: &events16.Event_MeterValues{
				MeterValues: &events16.MeterValues{ConnectorId: 1},
			}}),
			"MeterValues", "connector 1",
		},
		{
			of16(&events16.Event{Body: &events16.Event_StopTransaction{
				StopTransaction: &events16.StopTransaction{
					TransactionId: 7, MeterStop: 129600,
					Reason: types.Reason_REASON_EV_DISCONNECTED,
				},
			}}),
			"StopTransaction",
			"transaction 7   meterStop 129600 Wh   EVDisconnected",
		},
		{
			of16(&events16.Event{Body: &events16.Event_DataTransfer{
				DataTransfer: &events16.DataTransfer{
					VendorId: "com.example", MessageId: &message,
					Status: types.
						DataTransferStatus_DATA_TRANSFER_STATUS_ACCEPTED,
				},
			}}),
			"DataTransfer", "com.example   Hello   Accepted",
		},
		{&events.Event{}, "Unknown event", ""},
	})
}

func TestMeterParts(t *testing.T) {
	t.Parallel()

	const (
		current = types.Measurand_MEASURAND_CURRENT_IMPORT
		ampere  = types.UnitOfMeasure_UNIT_OF_MEASURE_A
	)

	got := meterParts([]*types.MeterValue{{SampledValue: []*types.SampledValue{
		{
			Value: "16", Measurand: current, Unit: ampere,
			Phase: types.Phase_PHASE_L1,
		},
		{Value: "120400"},
		{Value: "3000", Measurand: types.Measurand_MEASURAND_RPM},
		{
			Value:  "BASE64",
			Format: types.ValueFormat_VALUE_FORMAT_SIGNED_DATA,
		},
		{Value: "1", Measurand: current, Unit: ampere},
	}}})

	want := []string{"120400 Wh", "RPM 3000", "SignedData", "1 A"}
	for index := range want {
		if got[index] != want[index] {
			t.Errorf("part %d = %q, want %q", index, got[index], want[index])
		}
	}
}
