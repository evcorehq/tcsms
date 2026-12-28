//go:build !unit && !integration

package ocpp16_test

import (
	"context"
	"fmt"

	apidecider "github.com/evcorehq/ocppapi/ocpp16/decider"
	"github.com/evcorehq/tcsms/boot"
	"github.com/evcorehq/tcsms/decider"
	"github.com/evcorehq/tcsms/decider/ocpp16"
	"github.com/evcorehq/tcsms/token"
)

// The engine asks tcsms whether an idTag may charge. A
// program registers the Server on a grpc.Server with
// apidecider.RegisterDeciderServiceServer; here it is called directly.
func ExampleServer_Authorize() {
	ctx := context.Background()

	var tokens token.MemoryStore

	_ = tokens.Put(ctx, token.Token{
		ID:      "04A2B3C4",
		Status:  token.StatusAccepted,
		GroupID: "",
		Account: token.Account{},
	})

	server := ocpp16.NewServer(decider.New(&tokens, new(boot.MemoryStore)), nil)

	for _, idTag := range []string{"04a2b3c4", "FFFFFFFF"} {
		answer, err := server.Authorize(ctx, &apidecider.AuthorizeRequest{
			StationId: "CP001",
			IdTag:     idTag,
		})
		if err != nil {
			fmt.Println(err)

			return
		}

		fmt.Println(idTag, answer.GetIdTagInfo().GetStatus())
	}
	// Output:
	// 04a2b3c4 AUTHORIZATION_STATUS_ACCEPTED
	// FFFFFFFF AUTHORIZATION_STATUS_INVALID
}
