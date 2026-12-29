package tui

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/translate"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// Errors of a field of a command.
var (
	errNotInteger = errors.New("not an integer of 32 bits")
	errNotObject  = errors.New("not a JSON object")
	errNotArray   = errors.New("not a JSON array")
	errNotTime    = errors.New("not a dateTime such as 2027-01-31T08:00:00Z")
)

// operations returns the commands that a Charge Point of OCPP 1.6 can get, by
// name. They come from the Command API itself, so a new command shows up with
// the next version of ocppapi.
func operations() []protoreflect.MethodDescriptor {
	methods := command.File_ocppapi_command_v1_command_proto.
		Services().Get(0).Methods()
	found := make([]protoreflect.MethodDescriptor, 0, methods.Len())

	for index := range methods.Len() {
		if method := methods.Get(index); isOf16(method) {
			found = append(found, method)
		}
	}

	slices.SortFunc(found, func(a, b protoreflect.MethodDescriptor) int {
		return strings.Compare(string(a.Name()), string(b.Name()))
	})

	return found
}

// isOf16 tells that OCPP 1.6 has a message for the command.
func isOf16(operation protoreflect.MethodDescriptor) bool {
	_, err := translate.New(
		translate.OCPP16, dynamicpb.NewMessage(operation.Input()),
	)

	// An empty request can miss a field, which is no matter here.
	_, isIncomplete := errors.AsType[*translate.FieldError](err)

	return err == nil || isIncomplete
}

// parameter is a field of a request, with the text that the user
// entered.
type parameter struct {
	field protoreflect.FieldDescriptor
	text  string
}

// parameters returns the fields of the request of an operation. The station
// is not one of them, because it is no field of the spec. Nor is customData,
// because OCPP 1.6 does not have it.
func parameters(operation protoreflect.MethodDescriptor) []*parameter {
	fields := operation.Input().Fields()
	found := make([]*parameter, 0, fields.Len())

	for index := range fields.Len() {
		field := fields.Get(index)
		if field.Name() != "station_id" && field.Name() != "custom_data" {
			found = append(found, &parameter{field: field, text: ""})
		}
	}

	return found
}

// name returns the name of the field in the spec.
func (p *parameter) name() string {
	return p.field.JSONName()
}

// isOptional tells that the payload may leave the field out.
func (p *parameter) isOptional() bool {
	return (p.field.HasPresence() || p.field.IsList() ||
		p.isOptionalEnum()) && !p.isRequired()
}

// isOptionalEnum tells that the payload may leave an enumeration out (OCPP 2.1
// Part 2, Messages, sections 1.7 and 1.26). Its zero value in the proto stands
// for a field that is not there, so the Command API does not tell.
func (p *parameter) isOptionalEnum() bool {
	switch p.field.FullName() {
	case commandAPI + "CertificateSignedRequest.certificate_type",
		commandAPI + "GetCompositeScheduleRequest.charging_rate_unit":
		return true
	default:
		return false
	}
}

// commandAPI starts the full names of the Command API.
const commandAPI = "ocppapi.command.v1."

// isRequired tells that a dateTime, an object or a list is required. A message
// in a proto can always be absent, so the Command API does not tell. OCPP 1.6
// asks for the one certificateType of GetInstalledCertificateIds (Security
// Whitepaper, section 5.7).
func (p *parameter) isRequired() bool {
	switch p.field.FullName() {
	case commandAPI + "DeleteCertificateRequest.certificate_hash_data",
		commandAPI + "GetInstalledCertificateIdsRequest.certificate_type",
		commandAPI + "GetLogRequest.log",
		commandAPI + "RequestStartTransactionRequest.id_token",
		commandAPI + "ReserveNowRequest.expiry_date_time",
		commandAPI + "ReserveNowRequest.id_token",
		commandAPI + "SetChargingProfileRequest.charging_profile",
		commandAPI + "UpdateFirmwareRequest.firmware":
		return true
	default:
		return false
	}
}

// isTime tells that the field is a dateTime.
func (p *parameter) isTime() bool {
	return p.field.Kind() == protoreflect.MessageKind &&
		p.field.Message().FullName() == "google.protobuf.Timestamp"
}

// isArray tells that the field is a list of objects.
func (p *parameter) isArray() bool {
	return p.field.Kind() == protoreflect.MessageKind && p.field.IsList()
}

// hint returns what the field takes.
func (p *parameter) hint() string {
	hint := p.kindHint()

	switch {
	case p.isTime():
		hint = "dateTime"
	case p.isArray():
		hint = "JSON array"
	case p.field.IsList() && p.field.Kind() != protoreflect.EnumKind:
		hint = "a comma between items"
	default:
	}

	if p.isOptional() {
		hint += ", optional"
	}

	return hint
}

// kindHint returns what one value of the kind of the field is.
func (p *parameter) kindHint() string {
	//nolint:exhaustive // the Command API has only these kinds
	switch p.field.Kind() {
	case protoreflect.Int32Kind:
		return "integer"
	case protoreflect.MessageKind:
		return "JSON object"
	case protoreflect.EnumKind:
		return "one of"
	default:
		return "text"
	}
}

// options returns the spec names of the values of an enumeration that OCPP 1.6
// has, or nothing for a field of another kind. An optional enumeration starts
// with the empty name, which leaves the field out.
func (p *parameter) options() []string {
	if p.field.Kind() != protoreflect.EnumKind {
		return nil
	}

	values := p.field.Enum().Values()
	names := make([]string, 0, values.Len())

	if p.isOptional() {
		names = append(names, "")
	}

	for index := 1; index < values.Len(); index++ {
		if value := values.Get(index); p.takes(value) {
			names = append(names, specValueName(value))
		}
	}

	return names
}

// takes tells that OCPP 1.6 has the value for the field. The rules of the
// Command API know it: they refuse a request with another value, and name the
// field.
func (p *parameter) takes(value protoreflect.EnumValueDescriptor) bool {
	request := dynamicpb.NewMessage(p.field.ContainingMessage())

	// The rules report the first problem, so the required objects are there.
	fields := request.Descriptor().Fields()
	for index := range fields.Len() {
		if field := fields.Get(index); field.Message() != nil &&
			!field.IsList() {
			request.Mutable(field)
		}
	}

	number := protoreflect.ValueOfEnum(value.Number())
	if p.field.IsList() {
		request.Mutable(p.field).List().Append(number)
	} else {
		request.Set(p.field, number)
	}

	_, err := translate.New(translate.OCPP16, request)
	refused, isField := errors.AsType[*translate.FieldError](err)

	return !isField || !strings.HasPrefix(refused.Field, p.name())
}

// check tells why text cannot be a value of the field. The API checks the
// rules of the spec.
func (p *parameter) check(text string) error {
	if text == "" && p.isOptional() {
		return nil
	}

	switch {
	case p.field.Kind() == protoreflect.Int32Kind:
		return checkInteger(text)
	case p.isTime():
		return checkTime(text)
	case p.isArray():
		return checkArray(text)
	case p.field.Kind() == protoreflect.MessageKind:
		return checkObject(text)
	default:
		return nil
	}
}

func checkInteger(text string) error {
	_, err := strconv.ParseInt(text, 10, 32)
	if err != nil {
		return errNotInteger
	}

	return nil
}

func checkObject(text string) error {
	var object map[string]any

	err := json.Unmarshal([]byte(text), &object)
	if err != nil || object == nil {
		return errNotObject
	}

	return nil
}

func checkArray(text string) error {
	var array []map[string]any

	err := json.Unmarshal([]byte(text), &array)
	if err != nil || array == nil {
		return errNotArray
	}

	return nil
}

func checkTime(text string) error {
	_, err := time.Parse(time.RFC3339, text)
	if err != nil {
		return errNotTime
	}

	return nil
}

// json returns the value as JSON. A number that the user did not enter yet
// is null.
func (p *parameter) json() string {
	switch {
	case p.text == "" && p.field.Kind() == protoreflect.Int32Kind:
		return "null"
	case p.isTime():
		return quoted(p.text)
	case p.field.Kind() == protoreflect.Int32Kind,
		p.field.Kind() == protoreflect.MessageKind:
		return p.text
	case p.field.IsList():
		items := strings.Split(p.text, ",")
		for index, item := range items {
			items[index] = quoted(strings.TrimSpace(item))
		}

		return "[" + strings.Join(items, ",") + "]"
	default:
		return quoted(p.text)
	}
}

// quoted returns text as a JSON string.
func quoted(text string) string {
	var line bytes.Buffer

	encoder := json.NewEncoder(&line)
	encoder.SetEscapeHTML(false)

	//nolint:errchkjson // a string always encodes, a buffer always writes
	_ = encoder.Encode(text)

	return strings.TrimSpace(line.String())
}

// indented returns a JSON text with one member in each line, or the text
// itself when it is no JSON.
func indented(text string) string {
	var lines bytes.Buffer

	err := json.Indent(&lines, []byte(text), "", "  ")
	if err != nil {
		return text
	}

	return lines.String()
}

// payload returns the payload of the request as the spec writes it. It leaves
// out the optional fields without a value.
func payload(all []*parameter) string {
	members := make([]string, 0, len(all))

	for _, each := range all {
		if each.text != "" || !each.isOptional() {
			members = append(members, quoted(each.name())+":"+each.json())
		}
	}

	return "{" + strings.Join(members, ",") + "}"
}
