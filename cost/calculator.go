package cost

import (
	"context"
	"math/big"

	"github.com/evcorehq/ocppapi/data"
	"google.golang.org/grpc"
)

// Transactions gives the events of a transaction that the engine has. The
// client of its Data API is one.
type Transactions interface {
	GetTransaction(
		ctx context.Context,
		request *data.GetTransactionRequest,
		options ...grpc.CallOption,
	) (*data.GetTransactionResponse, error)
}

// The numbers of readings that matter: with none, or with one only, there is no
// difference.
const (
	none = 0
	one  = 1
	two  = 2
)

// total returns the cost of a transaction, as a decimal such as "1.25". last
// holds the readings of its last event, and earlier returns those of the
// events before it. It returns false when the cost is not known.
func (t Tariff) total(
	last []*big.Rat,
	earlier func() []*big.Rat,
) (string, bool) {
	if t.isFree() {
		return t.of(new(big.Rat)), true
	}

	if len(last) == none {
		return "", false
	}

	all := append(earlier(), last...)
	if len(all) < two {
		return "", false
	}

	energy := new(big.Rat).Sub(all[len(all)-one], all[none])
	if energy.Sign() < none {
		return "", false
	}

	return t.of(energy), true
}

// transactionOf returns the transaction that the engine has, or nil when it
// does not give one.
func transactionOf(
	ctx context.Context,
	transactions Transactions,
	stationID, transactionID string,
) *data.Transaction {
	answer, err := transactions.GetTransaction(
		ctx, &data.GetTransactionRequest{
			StationId: stationID, TransactionId: transactionID,
		},
	)
	if err != nil {
		return nil
	}

	return answer.GetTransaction()
}
