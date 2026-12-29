package tui

import (
	"github.com/evcorehq/ocppapi/ocpp16/types"
	types21 "github.com/evcorehq/ocppapi/ocpp21/types"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// specName returns the name that the OCPP spec gives an enumeration value of
// ocppapi. It is empty for UNSPECIFIED, which is no spec value, and "?" for a
// value that this version of ocppapi does not know.
func specName(value protoreflect.Enum) string {
	if value.Number() == 0 {
		return ""
	}

	name := value.Descriptor().Values().ByNumber(value.Number())
	if name == nil {
		return "?"
	}

	return specValueName(name)
}

// specValueName returns the spec name of an enumeration value: "SuspendedEV"
// for CHARGE_POINT_STATUS_SUSPENDED_EV. The proto has it as an option. The
// percent sign stands for the unit Percent.
func specValueName(name protoreflect.EnumValueDescriptor) string {
	option := types.E_SpecValue
	if !proto.HasExtension(name.Options(), option) {
		option = types21.E_SpecValue
	}

	text, isText := proto.GetExtension(name.Options(), option).(string)
	if isText && text == "Percent" {
		return "%"
	}

	return text
}
