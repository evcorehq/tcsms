//go:build !functional && !integration

package commandapi

import (
	"testing"

	"github.com/evcorehq/ocppapi/command"
)

// FuzzReadReq checks readReq on any body, as the API passes it every
// request body. It must never panic, and a body it accepts must leave the
// station id unset, since the path gives it.
func FuzzReadReq(f *testing.F) {
	seeds := []string{
		`{"evseId":1,"remoteStartId":1,"idToken":{"idToken":"A","type":"NFC"}}`,
		`{"remoteStartId":1,"chargingProfile":{"id":1,"stackLevel":0,` +
			`"chargingProfilePurpose":"TxProfile",` +
			`"chargingSchedule":[{"id":1,"chargingRateUnit":"W",` +
			`"chargingSchedulePeriod":[{"startPeriod":0,"limit":1.5}]}]}}`,
		`{"stationId":"CP"}`,
		`{"station_id":"CP"}`,
		`[]`,
		`"x"`,
		`{} {}`,
		`{`,
		``,
		`null`,
		`{"evseId":1e999}`,
		`{"chargingProfile":[{}]}`,
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, body string) {
		//nolint:exhaustruct_v5 // an empty request
		message := &command.RequestStartTransactionRequest{}

		err := readReq([]byte(body), message)
		if err == nil && message.GetStationId() != "" {
			t.Fatalf("readReq(%q) set the station id %q",
				body, message.GetStationId())
		}
	})
}
