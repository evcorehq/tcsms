//go:build !unit && !integration

package commandapi_test

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/ocpp21/types"
	"github.com/evcorehq/tcsms/commandapi"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// engine stands in for the engine's Command API: it accepts every Reset.
type engine struct {
	command.UnimplementedCommandServiceServer
}

func (engine) Reset(
	context.Context,
	*command.ResetRequest,
) (*command.ResetResponse, error) {
	answer := new(command.ResetResponse)
	answer.Status = types.ResetStatusEnumType_RESET_STATUS_ENUM_TYPE_ACCEPTED

	return answer, nil
}

// The operator asks the CSMS to soft-reset Charge Point CP001.
func ExampleNewHandler() {
	ctx := context.Background()

	listener, _ := new(net.ListenConfig).Listen(ctx, "tcp", "127.0.0.1:0")
	server := grpc.NewServer()
	command.RegisterCommandServiceServer(server, engine{
		UnimplementedCommandServiceServer: command.
			UnimplementedCommandServiceServer{},
	})

	go func() { _ = server.Serve(listener) }()

	defer server.Stop()

	conn, _ := grpc.NewClient(
		listener.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	defer func() { _ = conn.Close() }()

	api := httptest.NewServer(
		commandapi.NewHandler(conn),
	)
	defer api.Close()

	request, _ := http.NewRequestWithContext(
		ctx, http.MethodPost, api.URL+"/stations/CP001/commands/Reset",
		strings.NewReader(`{"type":"Soft"}`),
	)

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		fmt.Println(err)

		return
	}

	defer func() { _ = response.Body.Close() }()

	body, _ := io.ReadAll(response.Body)
	fmt.Print(response.StatusCode, " ", string(body))
	// Output: 200 {"status":"Accepted"}
}
