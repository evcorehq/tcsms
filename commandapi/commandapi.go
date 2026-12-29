package commandapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/specjson"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// maxBodyBytes is the largest request body the API reads. A SendLocalList of
// 64 KiB holds some hundreds of idTags. An operator sends a longer list as
// one Full update and then Differential updates.
const maxBodyBytes = 64 << 10

// The fields that the API gives a meaning.
const (
	// stationIDField is the field of every request that holds the identity of
	// the station. The API sets it from the path.
	stationIDField = "station_id"
	// exchangeField is the field of every response that holds the CALL and
	// the CALLRESULT.
	exchangeField = "exchange"
)

// oneMessage is the number of messages of a command that is not split.
const oneMessage = 1

// errStationInBody reports a body that names the station: the station id
// is in the path.
var errStationInBody = errors.New(
	"stationId: the station id is in the path",
)

// The messages of the errors the API writes itself.
const (
	msgNoAction   = "no such action"
	msgNoRoute    = "no such route"
	msgNotAllowed = "method not allowed"
	msgEngine     = "engine failed"
)

// errorBody is the body of every refused request.
type errorBody struct {
	Error string `json:"error"`
}

// operations holds the messages that the CSMS sends: the methods of the Command
// API.
//
//nolint:gochecknoglobals // a read-only table of generated descriptors
var operations = command.File_ocppapi_command_v1_command_proto.
	Services().ByName("CommandService").Methods()

// handler serves the route of the API on one engine.
type handler struct {
	engine grpc.ClientConnInterface
	limits *limits
	turns  *turns
}

// NewHandler returns an http.Handler that serves the operator commands through
// engine, a connection to the APIs of the engine (package engineapi). It is
// safe for concurrent use.
func NewHandler(engine grpc.ClientConnInterface) http.Handler {
	routes := handler{
		engine: engine,
		limits: new(limits),
		turns:  new(turns),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /stations/{id}/commands/{action}", routes.send)
	mux.HandleFunc(
		"/stations/{id}/commands/{action}",
		func(writer http.ResponseWriter, _ *http.Request) {
			writer.Header().Set("Allow", http.MethodPost)
			writeError(writer, http.StatusMethodNotAllowed, msgNotAllowed)
		},
	)
	mux.HandleFunc("/", func(writer http.ResponseWriter, _ *http.Request) {
		writeError(writer, http.StatusNotFound, msgNoRoute)
	})

	return mux
}

func (h handler) send(writer http.ResponseWriter, request *http.Request) {
	stationID := request.PathValue("id")

	operation := operations.ByName(
		protoreflect.Name(request.PathValue("action")),
	)
	if operation == nil {
		writeError(writer, http.StatusNotFound, msgNoAction)

		return
	}

	message, err := newMessage(operation.Input())
	if err != nil {
		writeError(writer, http.StatusBadGateway, msgEngine)

		return
	}

	err = readRequest(writer, request, message)
	if err != nil {
		writeReadError(writer, err)

		return
	}

	field := operation.Input().Fields().ByName(stationIDField)
	message.ProtoReflect().Set(field, protoreflect.ValueOfString(stationID))

	done, err := h.turns.wait(request.Context(), stationID)
	if err != nil {
		writeCallError(writer, status.FromContextError(err).Err())

		return
	}
	defer done()

	h.call(
		request.Context(), writer, stationID, operation,
		h.limits.split(stationID, string(operation.Name()), message),
	)
}

// newMessage returns an empty message of the generated type of descriptor.
//
//nolint:ireturn // the type depends on the operation
func newMessage(
	descriptor protoreflect.MessageDescriptor,
) (proto.Message, error) {
	found, err := protoregistry.GlobalTypes.FindMessageByName(
		descriptor.FullName(),
	)
	if err != nil {
		return nil, fmt.Errorf("find %s: %w", descriptor.FullName(), err)
	}

	return found.New().Interface(), nil
}

// call sends each of the messages with the RPC of operation, one after the
// other, and writes the answer of the station: the answers together, when there
// are several. It stops at the first error.
func (h handler) call(
	ctx context.Context,
	writer http.ResponseWriter,
	stationID string,
	operation protoreflect.MethodDescriptor,
	messages []proto.Message,
) {
	answer, err := h.invoke(ctx, operation, messages)
	if err != nil {
		writeCallError(writer, err)

		return
	}

	body, err := specjson.Marshal(answer)
	if err != nil {
		writeError(writer, http.StatusBadGateway, msgEngine)

		return
	}

	h.limits.learn(stationID, string(operation.Name()), body)
	writeJSON(writer, http.StatusOK, body)
}

// invoke sends each of the messages to the engine, and returns the answers as
// one. The exchange is one CALL with its CALLRESULT, so the answer to several
// messages has none.
//
//nolint:ireturn // the type depends on the operation
func (h handler) invoke(
	ctx context.Context,
	operation protoreflect.MethodDescriptor,
	messages []proto.Message,
) (proto.Message, error) {
	answer, err := newMessage(operation.Output())
	if err != nil {
		return nil, err
	}

	method := fmt.Sprintf(
		"/%s/%s", operation.Parent().FullName(), operation.Name(),
	)

	for _, message := range messages {
		part := answer.ProtoReflect().New().Interface()

		err = h.engine.Invoke(ctx, method, message, part)
		if err != nil {
			return nil, err //nolint:wrapcheck // the caller reads the code
		}

		proto.Merge(answer, part)
	}

	if len(messages) > oneMessage {
		answer.ProtoReflect().Clear(
			operation.Output().Fields().ByName(exchangeField),
		)
	}

	return answer, nil
}

// readRequest reads the payload of the request body into message.
func readRequest(
	writer http.ResponseWriter,
	request *http.Request,
	message proto.Message,
) error {
	body, err := io.ReadAll(
		http.MaxBytesReader(writer, request.Body, maxBodyBytes),
	)
	if err != nil {
		return fmt.Errorf("body: %w", err)
	}

	return readReq(body, message)
}

// readReq decodes body, a payload as the spec writes it, into message.
func readReq(body []byte, message proto.Message) error {
	err := specjson.Unmarshal(body, message)
	if err != nil {
		return fmt.Errorf("body: %w", err)
	}

	// The path gives the station, so a body that sets it is refused.
	reflected := message.ProtoReflect()
	if reflected.Has(
		reflected.Descriptor().Fields().ByName(stationIDField),
	) {
		return errStationInBody
	}

	return nil
}

// writeReadError answers a body that readRequest refused: 413 when it is
// too large, 400 otherwise.
func writeReadError(writer http.ResponseWriter, err error) {
	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
		writeError(writer, http.StatusRequestEntityTooLarge, err.Error())

		return
	}

	writeError(writer, http.StatusBadRequest, err.Error())
}

// writeCallError answers an error of the Command API by its gRPC code, as
// the Command API documents them.
func writeCallError(writer http.ResponseWriter, err error) {
	answer, _ := status.FromError(err)

	//nolint:exhaustive // every other code is "engine failed"
	switch answer.Code() {
	case codes.InvalidArgument:
		writeError(writer, http.StatusBadRequest, answer.Message())
	case codes.FailedPrecondition:
		writeError(writer, http.StatusConflict, answer.Message())
	case codes.Unavailable:
		writeError(writer, http.StatusServiceUnavailable, answer.Message())
	case codes.DeadlineExceeded:
		writeError(writer, http.StatusGatewayTimeout, answer.Message())
	case codes.Aborted:
		writeError(writer, http.StatusBadGateway, answer.Message())
	default:
		writeError(writer, http.StatusBadGateway, msgEngine)
	}
}

func writeError(writer http.ResponseWriter, code int, message string) {
	// A struct of one string always encodes.
	//nolint:errchkjson // see above
	body, _ := json.Marshal(errorBody{Error: message})
	writeJSON(writer, code, body)
}

// writeJSON writes body, which is JSON, as the answer with the status code.
func writeJSON(writer http.ResponseWriter, code int, body []byte) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(code)
	// The client may be gone; the API has nobody to report that to.
	//nolint:gosec // G705: the content type is JSON, which runs no script
	_, _ = writer.Write(append(body, '\n'))
}
