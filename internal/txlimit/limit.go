// Package txlimit checks the limit of a transaction (OCPP 2.1,
// TransactionLimitType) that comes from outside tcsms.
package txlimit

import (
	"errors"
	"math/big"

	"github.com/evcorehq/ocppapi/ocpp21/types"
	"google.golang.org/protobuf/proto"
)

// ErrInvalid is returned by [Check].
var ErrInvalid = errors.New(
	"limit: needs one or more of maxCost, maxEnergy, maxTime and maxSoC, " +
		"none below zero, and maxSoC at most 100",
)

// The smallest value of each part, and the largest maxSoC, in percent.
const (
	zero   = 0
	maxSoC = 100
)

// Check returns [ErrInvalid] when limit has no part, or a part out of
// its range (TransactionLimitType).
func Check(limit *types.TransactionLimitType) error {
	if limit == nil || proto.Equal(limit, new(types.TransactionLimitType)) ||
		isNegative(limit.MaxCost) || isNegative(limit.MaxEnergy) ||
		limit.GetMaxTime() < zero || limit.GetMaxSoC() < zero ||
		limit.GetMaxSoC() > maxSoC {
		return ErrInvalid
	}

	return nil
}

// isNegative reports whether a decimal that is set is below zero, or is no
// decimal.
func isNegative(decimal *string) bool {
	if decimal == nil {
		return false
	}

	number, isNumber := new(big.Rat).SetString(*decimal)

	return !isNumber || number.Sign() < zero
}
