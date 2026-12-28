package nascodec

import (
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// TestCandidateDescriptorCiotLoadMetadataFidelity checks the actual objects
// produced by Load for the pinned ca-schemas PR #52 descriptor. This is
// executable T0 evidence for this instance, not a formal proof that Load is
// faithful for every well-formed DescriptorSet.
func TestCandidateDescriptorCiotLoadMetadataFidelity(t *testing.T) {
	schema := loadCandidateDescriptor(t)

	requireUint32 := func(name string, got *uint32, want uint32) {
		t.Helper()
		if got == nil || *got != want {
			if got == nil {
				t.Fatalf("%s = <nil>, want %d", name, want)
			}
			t.Fatalf("%s = %d, want %d", name, *got, want)
		}
	}
	requireUint64 := func(name string, got *uint64, want uint64) {
		t.Helper()
		if got == nil || *got != want {
			if got == nil {
				t.Fatalf("%s = <nil>, want %d", name, want)
			}
			t.Fatalf("%s = %d, want %d", name, *got, want)
		}
	}
	requireField := func(message, name string) *Field {
		t.Helper()
		d, err := schema.files.FindDescriptorByName(protoreflect.FullName(message))
		if err != nil {
			t.Fatalf("resolve message %s: %v", message, err)
		}
		md, ok := d.(protoreflect.MessageDescriptor)
		if !ok {
			t.Fatalf("%s is not a message descriptor", message)
		}
		if _, cached := schema.fieldsByMessage[md.FullName()]; !cached {
			t.Fatalf("Load did not build the field plan for %s", message)
		}
		if _, cached := schema.fieldByName[md.FullName()]; !cached {
			t.Fatalf("Load did not build the field-name index for %s", message)
		}
		f, ok := schema.fieldByNameOf(md, protoreflect.Name(name))
		if !ok {
			t.Fatalf("loaded field %s.%s is missing", message, name)
		}
		return f
	}
	requireCoordinates := func(f *Field, octet, msb, width uint32) {
		t.Helper()
		requireUint32(string(f.Desc.FullName())+".bit_octet", f.Meta.BitOctet, octet)
		requireUint32(string(f.Desc.FullName())+".bit_msb", f.Meta.BitMSB, msb)
		requireUint32(string(f.Desc.FullName())+".bit_width", f.Meta.BitWidth, width)
	}

	const (
		container = "ca.protocol.nas.v1.CiotSmallDataContainer"
		cp        = "ca.protocol.nas.v1.CiotControlPlaneUserData"
		sms       = "ca.protocol.nas.v1.CiotSmsData"
		location  = "ca.protocol.nas.v1.CiotLocationServicesMessage"
	)

	ie := schema.ieMeta[protoreflect.FullName(container)]
	if ie == nil {
		t.Fatalf("loaded IE metadata for %s is missing", container)
	}
	requireUint32("CiotSmallDataContainer.value_min_octets", ie.ValueMinOctets, 2)
	requireUint32("CiotSmallDataContainer.value_max_octets", ie.ValueMaxOctets, 255)
	if ie.ValueLayoutRuleID != "R-5GMM-CIOT-CONTAINER-LAYOUT" {
		t.Fatalf("container value layout = %q", ie.ValueLayoutRuleID)
	}

	dataType := requireField(container, "data_type")
	requireCoordinates(dataType, 1, 8, 3)
	if dataType.Meta.EncodingOrder == nil || *dataType.Meta.EncodingOrder != 1 {
		t.Fatalf("data_type encoding_order = %v, want 1", dataType.Meta.EncodingOrder)
	}
	for _, name := range []string{"control_plane_user_data", "sms_data", "location_services_message"} {
		f := requireField(container, name)
		if f.Meta.Presence != presenceConditional ||
			f.Meta.ConditionRuleID != "R-5GMM-CIOT-DATA-TYPE-VARIANT" ||
			f.Condition == nil || f.Condition.ID != "R-5GMM-CIOT-DATA-TYPE-VARIANT" {
			t.Fatalf("%s loaded conditional metadata is inconsistent: meta=%+v condition=%v",
				name, f.Meta, f.Condition)
		}
		if f.Meta.DiscriminatorSourceKind != discriminatorSourceSiblingField ||
			f.Meta.DiscriminatorSourceField != "data_type" ||
			f.Meta.DiscriminatorSourceMessage != container {
			t.Fatalf("%s discriminator source = (%d,%q,%q), want sibling data_type in %s",
				name, f.Meta.DiscriminatorSourceKind, f.Meta.DiscriminatorSourceField,
				f.Meta.DiscriminatorSourceMessage, container)
		}
	}

	condition := schema.rules["R-5GMM-CIOT-DATA-TYPE-VARIANT"]
	if condition == nil || condition.Condition == nil || len(condition.Condition.Bindings) != 3 {
		t.Fatalf("loaded data-type condition has %v; want three bindings", condition)
	}
	wantVariants := map[string]string{
		"control_plane_user_data":   "CIOT_DATA_CONTAINER_DATA_TYPE_CONTROL_PLANE_USER_DATA",
		"sms_data":                  "CIOT_DATA_CONTAINER_DATA_TYPE_SMS",
		"location_services_message": "CIOT_DATA_CONTAINER_DATA_TYPE_LOCATION_SERVICES_MESSAGE_CONTAINER",
	}
	for _, binding := range condition.Condition.Bindings {
		wantEnum, ok := wantVariants[binding.Field.Field]
		if !ok {
			t.Fatalf("unexpected condition target %q", binding.Field.Field)
		}
		if binding.Field.Message != container || binding.Scope != conditionScopeBoth ||
			binding.PresenceRelation != 3 || binding.Expr == nil || binding.Expr.Operand == nil {
			t.Fatalf("condition binding for %s lost target/scope/relation/expression: %+v",
				binding.Field.Field, binding)
		}
		if binding.Expr.Operand.Kind != operandKindFieldValue ||
			binding.Expr.Operand.Operator != conditionOpIn ||
			binding.Expr.Operand.Field.Field != "data_type" ||
			len(binding.Expr.Operand.EnumValues) != 1 ||
			binding.Expr.Operand.EnumValues[0] != wantEnum {
			t.Fatalf("condition expression for %s = %+v; want data_type IN %s",
				binding.Field.Field, binding.Expr, wantEnum)
		}
	}

	requireLayout := func(id, message string, want []struct {
		kind  int32
		field string
	}) *Rule {
		t.Helper()
		r := schema.rules[id]
		if r == nil || r.ElementLayout == nil || r.Kind != ruleKindElementLayout ||
			r.ElementLayout.ElementMessage != message {
			t.Fatalf("loaded layout %s does not target %s: %+v", id, message, r)
		}
		if len(r.ElementLayout.Steps) != len(want) {
			t.Fatalf("layout %s has %d steps, want %d", id, len(r.ElementLayout.Steps), len(want))
		}
		for i, step := range r.ElementLayout.Steps {
			if step.Kind != want[i].kind || step.Field != want[i].field {
				t.Fatalf("layout %s step %d = (kind=%d, field=%q), want (%d,%q)",
					id, i, step.Kind, step.Field, want[i].kind, want[i].field)
			}
		}
		return r
	}
	fieldStep, oneofStep, lengthStep, endStep := layoutStepField, layoutStepOneofVariant, layoutStepLengthField, layoutStepEnd
	requireLayout("R-5GMM-CIOT-CONTAINER-LAYOUT", container, []struct {
		kind  int32
		field string
	}{{fieldStep, "data_type"}, {oneofStep, "contents"}, {endStep, ""}})
	if !schema.rules["R-5GMM-CIOT-CONTAINER-LAYOUT"].ElementLayout.Steps[1].SharesDiscriminatorOctet {
		t.Fatal("container contents step lost shares_discriminator_octet")
	}
	requireLayout("R-5GMM-CIOT-CONTROL-PLANE-USER-DATA-LAYOUT", cp, []struct {
		kind  int32
		field string
	}{{fieldStep, "ddx"}, {fieldStep, "pdu_session_identity"}, {fieldStep, "control_plane_user_data"}, {endStep, ""}})
	requireLayout("R-5GMM-CIOT-SMS-DATA-LAYOUT", sms, []struct {
		kind  int32
		field string
	}{{fieldStep, "spare_bits"}, {fieldStep, "sms_message"}, {endStep, ""}})
	locationRule := requireLayout("R-5GMM-CIOT-LOCATION-SERVICES-LAYOUT", location, []struct {
		kind  int32
		field string
	}{{fieldStep, "ddx"}, {fieldStep, "spare_bits"}, {lengthStep, "length_of_additional_information"}, {fieldStep, "additional_information"}, {fieldStep, "location_services_message"}, {endStep, ""}})
	if locationRule.ElementLayout.Steps[2].LengthWidth != lengthIndicatorOne ||
		locationRule.ElementLayout.Steps[2].LengthDerivationRuleID != "R-5GMM-CIOT-ADDITIONAL-INFORMATION-LENGTH" ||
		locationRule.ElementLayout.Steps[3].LengthFromField != "length_of_additional_information" {
		t.Fatalf("location layout lost length metadata: %+v", locationRule.ElementLayout.Steps)
	}

	for message, ruleID := range map[string]string{
		cp:       "R-5GMM-CIOT-CONTROL-PLANE-USER-DATA-LAYOUT",
		sms:      "R-5GMM-CIOT-SMS-DATA-LAYOUT",
		location: "R-5GMM-CIOT-LOCATION-SERVICES-LAYOUT",
	} {
		wm := schema.wireMeta[protoreflect.FullName(message)]
		if wm == nil || wm.LayoutRuleID != ruleID {
			t.Fatalf("%s loaded wire layout = %+v, want %s", message, wm, ruleID)
		}
	}

	ddx := requireField(cp, "ddx")
	requireCoordinates(ddx, 1, 5, 2)
	pduID := requireField(cp, "pdu_session_identity")
	requireCoordinates(pduID, 1, 3, 3)
	payload := requireField(cp, "control_plane_user_data")
	requireUint64("control_plane_user_data.value_min", payload.Meta.ValueMin, 1)
	requireUint64("control_plane_user_data.value_max", payload.Meta.ValueMax, 254)

	spare := requireField(sms, "spare_bits")
	requireCoordinates(spare, 1, 5, 5)
	requireUint64("sms.spare_bits.value_min", spare.Meta.ValueMin, 0)
	requireUint64("sms.spare_bits.value_max", spare.Meta.ValueMax, 0)
	smsPayload := requireField(sms, "sms_message")
	requireUint64("sms.sms_message.value_min", smsPayload.Meta.ValueMin, 1)
	requireUint64("sms.sms_message.value_max", smsPayload.Meta.ValueMax, 254)

	locDDX := requireField(location, "ddx")
	requireCoordinates(locDDX, 1, 5, 2)
	locSpare := requireField(location, "spare_bits")
	requireCoordinates(locSpare, 1, 3, 3)
	locLength := requireField(location, "length_of_additional_information")
	requireCoordinates(locLength, 2, 8, 8)
	if locLength.Meta.ValueSource != "derived" ||
		locLength.Meta.LengthDerivationRuleID != "R-5GMM-CIOT-ADDITIONAL-INFORMATION-LENGTH" {
		t.Fatalf("location length field metadata = %+v", locLength.Meta)
	}
	requireUint64("location.length.value_min", locLength.Meta.ValueMin, 0)
	requireUint64("location.length.value_max", locLength.Meta.ValueMax, 253)
	additional := requireField(location, "additional_information")
	locationPayload := requireField(location, "location_services_message")
	requireUint64("location.additional_information.value_min", additional.Meta.ValueMin, 0)
	requireUint64("location.additional_information.value_max", additional.Meta.ValueMax, 253)
	requireUint64("location.location_services_message.value_min", locationPayload.Meta.ValueMin, 0)
	requireUint64("location.location_services_message.value_max", locationPayload.Meta.ValueMax, 253)

	lengthRule := schema.rules["R-5GMM-CIOT-ADDITIONAL-INFORMATION-LENGTH"]
	if lengthRule == nil || lengthRule.LengthDeriv == nil ||
		lengthRule.LengthDeriv.LengthField.Message != location ||
		lengthRule.LengthDeriv.LengthField.Field != "length_of_additional_information" ||
		lengthRule.LengthDeriv.DefaultMeasure != lengthMeasureNamedFieldOctets ||
		lengthRule.LengthDeriv.MeasuredField == nil ||
		lengthRule.LengthDeriv.MeasuredField.Message != location ||
		lengthRule.LengthDeriv.MeasuredField.Field != "additional_information" {
		t.Fatalf("loaded additional-information length derivation is inconsistent: %+v", lengthRule)
	}

	mt, ok := schema.MessageByFullName("ca.protocol.nas.v1.ControlPlaneServiceRequest")
	if !ok {
		t.Fatal("ControlPlaneServiceRequest is not indexed as a dispatchable NAS message")
	}
	occurrence := mt.FieldByName[protoreflect.Name("ciot_small_data_container")]
	if occurrence == nil {
		t.Fatal("ControlPlaneServiceRequest.ciot_small_data_container occurrence is missing")
	}
	requireUint32("occurrence.iei", occurrence.Meta.IEI, 111)
	requireUint32("occurrence.iei_width_bits", occurrence.Meta.IEIWidthBits, 8)
	if occurrence.Meta.Format != ieFormatTLV ||
		occurrence.Meta.Category != 4 ||
		occurrence.Meta.Presence != presenceOptional ||
		occurrence.Meta.LengthIndicator != lengthIndicatorOne ||
		occurrence.Meta.ConditionRuleID != "R-CPSERVICEREQ-CIOT-SMALL-DATA-CONTAINER" {
		t.Fatalf("loaded occurrence metadata is inconsistent: %+v", occurrence.Meta)
	}
	requireUint32("occurrence.value_min_octets", occurrence.Meta.ValueMinOctets, 2)
	requireUint32("occurrence.value_max_octets", occurrence.Meta.ValueMaxOctets, 255)
}
