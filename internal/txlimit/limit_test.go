//go:build !functional && !integration

package txlimit_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/ocppapi/ocpp21/types"
	"github.com/evcorehq/ocppapi/specjson"
	"github.com/evcorehq/tcsms/internal/txlimit"
)

func TestCheck(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]error{
		`{"maxCost":10.5}`:              nil,
		`{"maxEnergy":10.5}`:            nil,
		`{"maxTime":0}`:                 nil,
		`{"maxSoC":100}`:                nil,
		`{}`:                            txlimit.ErrInvalid,
		`{"maxCost":-1}`:                txlimit.ErrInvalid,
		`{"maxEnergy":-1}`:              txlimit.ErrInvalid,
		`{"maxTime":-1}`:                txlimit.ErrInvalid,
		`{"maxSoC":-1}`:                 txlimit.ErrInvalid,
		`{"maxSoC":101}`:                txlimit.ErrInvalid,
		`{"maxCost":10.5,"maxSoC":101}`: txlimit.ErrInvalid,
	} {
		err := txlimit.Check(limitOf(t, text))
		if !errors.Is(err, want) {
			t.Errorf("Check(%s) = %v; want %v", text, err, want)
		}
	}
}

// A caller of the Go package can give no limit, or a text that is no number.
func TestCheck_NoNumber(t *testing.T) {
	t.Parallel()

	noNumber, text := new(types.TransactionLimitType), "ten"
	noNumber.MaxEnergy = &text

	for _, limit := range []*types.TransactionLimitType{nil, noNumber} {
		err := txlimit.Check(limit)
		if !errors.Is(err, txlimit.ErrInvalid) {
			t.Errorf("Check(%v) = %v; want ErrInvalid", limit, err)
		}
	}
}

// limitOf returns the limit that text, the JSON of the spec, gives.
func limitOf(t *testing.T, text string) *types.TransactionLimitType {
	t.Helper()

	limit := new(types.TransactionLimitType)

	err := specjson.Unmarshal([]byte(text), limit)
	if err != nil {
		t.Fatal(err)
	}

	return limit
}
