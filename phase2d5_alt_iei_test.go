package nascodec

import (
	"bytes"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

func TestPhase2D5SyntheticAlternateIEI(t *testing.T) {
	schema := loadFixture(t)
	altWire := mustHex(t, "7e0601e1270105")
	primaryWire := mustHex(t, "7e0601e1260105")
	decoded, err := schema.Decode(altWire, DecodeOptions{Context: alphaNoFeatureContext})
	if err != nil {
		t.Fatalf("Decode alternate IEI: %v", err)
	}
	if got := messageField(subMessageField(decoded.Message.ProtoReflect(), "alpha_alt"), "code").Uint(); got != 5 {
		t.Fatalf("alpha_alt.code = %d, want 5", got)
	}
	again, err := schema.Encode(decoded.Message, EncodeOptions{Context: alphaNoFeatureContext})
	if err != nil {
		t.Fatalf("canonical re-Encode: %v", err)
	}
	if !bytes.Equal(again, primaryWire) {
		t.Fatalf("canonical re-Encode = %x, want %x", again, primaryWire)
	}

	duplicate := mustHex(t, "7e0601e1260105270105")
	repeatedAlias, err := schema.Decode(duplicate, DecodeOptions{Context: alphaNoFeatureContext})
	if err != nil {
		t.Fatalf("Decode primary plus alternate IEI: %v", err)
	}
	if got := messageField(subMessageField(repeatedAlias.Message.ProtoReflect(), "alpha_alt"), "code").Uint(); got != 5 {
		t.Fatalf("primary plus alternate alpha_alt.code = %d, want first primary value 5", got)
	}
	repeatedAliasEncoded, err := schema.Encode(repeatedAlias.Message, EncodeOptions{Context: alphaNoFeatureContext})
	if err != nil {
		t.Fatalf("canonical re-Encode primary plus alternate IEI: %v", err)
	}
	if !bytes.Equal(repeatedAliasEncoded, primaryWire) {
		t.Fatalf("canonical re-Encode primary plus alternate IEI = %x, want %x", repeatedAliasEncoded, primaryWire)
	}

	duplicateAlternates := mustHex(t, "7e0601e1270105270105")
	repeatedAlt, err := schema.Decode(duplicateAlternates, DecodeOptions{Context: alphaNoFeatureContext})
	if err != nil {
		t.Fatalf("Decode repeated alternate IEI: %v", err)
	}
	if got := messageField(subMessageField(repeatedAlt.Message.ProtoReflect(), "alpha_alt"), "code").Uint(); got != 5 {
		t.Fatalf("repeated alternate alpha_alt.code = %d, want first value 5", got)
	}
	repeatedAltEncoded, err := schema.Encode(repeatedAlt.Message, EncodeOptions{Context: alphaNoFeatureContext})
	if err != nil {
		t.Fatalf("canonical re-Encode repeated alternate IEI: %v", err)
	}
	if !bytes.Equal(repeatedAltEncoded, primaryWire) {
		t.Fatalf("canonical re-Encode repeated alternate IEI = %x, want %x", repeatedAltEncoded, primaryWire)
	}

	malformed := mustHex(t, "7e0601e1270205")
	_, err = schema.Decode(malformed, DecodeOptions{Context: alphaNoFeatureContext})
	if !IsCode(err, ErrTruncated) {
		t.Fatalf("malformed alternate value = %v, want TRUNCATED", err)
	}

	otherMessage := mustHex(t, "7e0601e2270105")
	otherDecoded, err := schema.Decode(otherMessage, DecodeOptions{})
	if err != nil {
		t.Fatalf("unknown non-comprehension IEI outside its declared message should be skipped: %v", err)
	}
	if got := string(otherDecoded.MessageType.Desc.FullName()); got != "nascodec.test.v1.BetaMessage" {
		t.Fatalf("alternate codepoint outside its declared message decoded as %s, want BetaMessage", got)
	}
	otherEncoded, err := schema.Encode(otherDecoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("canonical re-Encode after skipping out-of-message alternate IEI: %v", err)
	}
	if bytes.Contains(otherEncoded, []byte{0x27, 0x01, 0x05}) {
		t.Fatalf("out-of-message alternate IEI was retained in canonical encoding: %x", otherEncoded)
	}
}

func TestPhase2D5SyntheticAlternateIEILoadChecks(t *testing.T) {
	base := loadFixture(t)
	raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "alpha_alt", func(meta protoreflect.Message) {
		alts := meta.Mutable(dynamicField(t, meta, "alternate_iei")).List()
		setDynamicUint32(t, alts.Get(0).Message(), "iei", 0x21)
	})
	_, err := Load(raw)
	if !IsCode(err, ErrInvalidDescriptor) {
		t.Fatalf("Load with an alternate/primary IEI collision = %v, want INVALID_DESCRIPTOR", err)
	}
	raw = mutateFixtureFieldOption(t, base, "AlphaMessage", "alpha_alt", func(meta protoreflect.Message) {
		setDynamicEnum(t, meta, "wire_role", "NAS_WIRE_ROLE_HEADER")
	})
	_, err = Load(raw)
	if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "alternate_iei") {
		t.Fatalf("Load with alternate_iei on a non-optional field = %v, want INVALID_DESCRIPTOR", err)
	}
	raw = mutateFixtureFieldOption(t, base, "AlphaMessage", "alpha_alt", func(meta protoreflect.Message) {
		setDynamicBool(t, meta, "decoder_only", true)
	})
	_, err = Load(raw)
	if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "alternate_iei") {
		t.Fatalf("Load with alternate_iei on a decoder-only field = %v, want INVALID_DESCRIPTOR", err)
	}
	raw = mutateFixtureFieldOption(t, base, "AlphaAltValue", "code", func(meta protoreflect.Message) {
		alts := meta.Mutable(dynamicField(t, meta, "alternate_iei")).List()
		alt := alts.NewElement()
		setDynamicUint32(t, alt.Message(), "iei", 0x27)
		setDynamicUint32(t, alt.Message(), "iei_width_bits", 8)
		setDynamicString(t, alt.Message(), "condition_rule_id", "R-ALPHA-ALT-CONDITION")
		alts.Append(alt)
	})
	_, err = Load(raw)
	if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "alternate_iei") {
		t.Fatalf("Load with alternate_iei on a nested field = %v, want INVALID_DESCRIPTOR", err)
	}
}

func TestPhase2D5AlternateRuleMetadataValidation(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	mt, ok := schema.MessageByFullName("ca.protocol.nas.v1.RegistrationReject")
	if !ok {
		t.Fatal("formal descriptor has no RegistrationReject")
	}
	var field *Field
	var alt AlternateIEI
	for _, f := range mt.ieFields {
		for _, a := range f.Meta.AlternateIEIs {
			if a.ConditionRuleID == "R-REGREJ-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B" {
				field, alt = f, a
			}
		}
	}
	if field == nil {
		t.Fatal("RegistrationReject roaming alternate IEI is missing")
	}
	rule := schema.Rules()[alt.ConditionRuleID]
	if rule == nil || rule.AlternateIEI == nil {
		t.Fatal("alternate-iei rule payload is missing")
	}
	if err := validateAlternateIEIPayload(mt.Meta, field, alt, 8, rule.AlternateIEI); err != nil {
		t.Fatalf("valid alternate-iei payload rejected: %v", err)
	}
	for _, tc := range []struct {
		name   string
		mutate func(*AlternateIEIRule)
	}{
		{"message code", func(r *AlternateIEIRule) { r.MessageTypeCode = 0x45 }},
		{"message name", func(r *AlternateIEIRule) { r.MessageName = "OTHER MESSAGE" }},
		{"primary IEI", func(r *AlternateIEIRule) { r.PrimaryIEI = 0x1E }},
		{"alternate IEI", func(r *AlternateIEIRule) { r.AlternateIEI = 0x3C }},
		{"IEI width", func(r *AlternateIEIRule) { r.IEIWidthBits = 4 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := *rule.AlternateIEI
			tc.mutate(&bad)
			if err := validateAlternateIEIPayload(mt.Meta, field, alt, 8, &bad); !IsCode(err, ErrInvalidDescriptor) {
				t.Fatalf("mismatched rule payload = %v, want INVALID_DESCRIPTOR", err)
			}
		})
	}
}

func p2d5TAIList(t *testing.T, schema *Schema) protoreflect.Message {
	t.Helper()
	md, err := schema.resolveMessage("ca.protocol.nas.v1.FiveGsTrackingAreaIdentityList")
	if err != nil {
		t.Fatal(err)
	}
	list := dynamicpb.NewMessage(md)
	partials := md.Fields().ByName("partial_tracking_area_identity_lists")
	partial := dynamicpb.NewMessage(partials.Message())
	// The schema field notes define number_of_elements code 0 as one element
	// (codes 0..15 encode 1..16). The engine does not enforce the TAI count
	// relation, so the fixture sets the header code directly.
	p2d2bSetEnum(t, partial, "type_of_list", 0)
	p2d2bSetUint(t, partial, "number_of_elements", 0)
	bodyField := partial.Descriptor().Fields().ByName("non_consecutive_tac_list")
	body := dynamicpb.NewMessage(bodyField.Message())
	plmnField := body.Descriptor().Fields().ByName("plmn")
	body.Set(plmnField, protoreflect.ValueOfMessage(dynamicpb.NewMessage(plmnField.Message())))
	tacsField := body.Descriptor().Fields().ByName("tacs")
	tac := dynamicpb.NewMessage(tacsField.Message())
	p2d2bSetUint(t, tac, "tac", 0x010203)
	body.Mutable(tacsField).List().Append(protoreflect.ValueOfMessage(tac))
	partial.Set(bodyField, protoreflect.ValueOfMessage(body))
	list.Mutable(partials).List().Append(protoreflect.ValueOfMessage(partial))
	return list
}

func p2d5SetForbiddenTAIs(t *testing.T, schema *Schema, msg protoreflect.Message) {
	t.Helper()
	for _, name := range []protoreflect.Name{
		"forbidden_tais_for_the_list_of_five_gs_forbidden_tracking_areas_for_roaming",
		"forbidden_tais_for_the_list_of_five_gs_forbidden_tracking_areas_for_regional_provision_of_service",
	} {
		fd := msg.Descriptor().Fields().ByName(name)
		if fd == nil {
			t.Fatalf("%s has no field %s", msg.Descriptor().FullName(), name)
		}
		msg.Set(fd, protoreflect.ValueOfMessage(p2d5TAIList(t, schema)))
	}
}

func p2d5RegistrationReject(t *testing.T, schema *Schema) (protoreflect.Message, map[string]bool) {
	t.Helper()
	ctx := map[string]bool{
		"general_nas_level_mm_congestion_control_active":                      true,
		"message_conveys_eap_failure":                                         true,
		"message_sent_via_satellite_ngran_access":                             false,
		"ue_supports_extended_cag_information_list":                           false,
		"ue_supports_extended_rejected_nssai":                                 false,
		"ue_supports_slice_based_n3iwf_selection_over_non_3gpp_access":        false,
		"ue_supports_slice_based_tngf_selection_over_trusted_non_3gpp_access": false,
	}
	decoded, err := schema.Decode(mustHex(t, "7e0044005f010016010078000400010203"), DecodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("decode RegistrationReject base: %v", err)
	}
	msg := decoded.Message.ProtoReflect()
	p2d5SetForbiddenTAIs(t, schema, msg)
	ctx["message_sent_via_satellite_ngran_access"] = true
	return msg, ctx
}

func TestPhase2D5RegistrationRejectAlternateIEI(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	msg, ctx := p2d5RegistrationReject(t, schema)
	primary, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Encode primary: %v", err)
	}
	wantPrimary := mustHex(t, "7e0044005f0100160100780004000102031d07000000000102031e0700000000010203")
	if !bytes.Equal(primary, wantPrimary) {
		t.Fatalf("primary wire = %x, want %x", primary, wantPrimary)
	}
	roamingAlt := mustHex(t, "3b0700000000010203")

	for _, tc := range []struct {
		name string
		wire []byte
	}{
		{"roaming", mustHex(t, "7e0044005f0100160100780004000102033b07000000000102031e0700000000010203")},
		{"regional", mustHex(t, "7e0044005f0100160100780004000102031d07000000000102033c0700000000010203")},
		{"both", mustHex(t, "7e0044005f0100160100780004000102033b07000000000102033c0700000000010203")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			decoded, err := schema.Decode(tc.wire, DecodeOptions{Context: ctx})
			if err != nil {
				t.Fatalf("Decode alternate RegistrationReject: %v", err)
			}
			again, err := schema.Encode(decoded.Message, EncodeOptions{Context: ctx})
			if err != nil {
				t.Fatalf("canonical re-Encode: %v", err)
			}
			if !bytes.Equal(again, wantPrimary) {
				t.Fatalf("canonical re-Encode = %x, want %x", again, wantPrimary)
			}
		})
	}

	duplicate := append(append([]byte(nil), wantPrimary...), roamingAlt...)
	duplicateDecoded, err := schema.Decode(duplicate, DecodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Decode repeated roaming alternate IEI: %v", err)
	}
	duplicateCanonical, err := schema.Encode(duplicateDecoded.Message, EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("canonical re-Encode repeated roaming alternate IEI: %v", err)
	}
	if !bytes.Equal(duplicateCanonical, wantPrimary) {
		t.Fatalf("repeated roaming alternate IEI canonical wire = %x, want first occurrence %x", duplicateCanonical, wantPrimary)
	}

	malformed := append(mustHex(t, "7e0044005f010016010078000400010203"), mustHex(t, "3b0800000000010203")...)
	_, err = schema.Decode(malformed, DecodeOptions{Context: ctx})
	if !IsCode(err, ErrTruncated) {
		t.Fatalf("malformed alternate TAI list = %v, want TRUNCATED", err)
	}

	// 0x7F is an alternate codepoint only for mapped-EPS parameters in the
	// PduSessionModification messages, not for RegistrationReject.
	wrongMessage := append([]byte(nil), mustHex(t, "7e0044005f010016010078000400010203")...)
	wrongMessage[4] = 0x7F
	_, err = schema.Decode(wrongMessage, DecodeOptions{Context: map[string]bool{
		"general_nas_level_mm_congestion_control_active": true,
		"message_conveys_eap_failure":                    true,
		"message_sent_via_satellite_ngran_access":        false,
	}})
	if !IsCode(err, ErrUnknownIEI) {
		t.Fatalf("mapped-EPS alternate codepoint in RegistrationReject = %v, want UNKNOWN_IEI", err)
	}

	rule := schema.Rules()["R-REGREJ-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B"]
	if rule == nil {
		t.Fatal("RegistrationReject roaming alternate rule is missing")
	}
	originalReadiness := rule.Readiness
	rule.Readiness = readinessIncomplete
	defer func() { rule.Readiness = originalReadiness }()
	_, err = schema.Decode(mustHex(t, "7e0044005f0100160100780004000102033b07000000000102031e0700000000010203"), DecodeOptions{Context: ctx})
	p2d2bRequireCode(t, err, ErrIncompleteRule, "R-REGREJ-FORBIDDEN-TAIS-ROAMING-LEGACY-IEI-3B", "forbidden_tais_for_the_list_of_five_gs_forbidden_tracking_areas_for_roaming", "ca.protocol.nas.v1.RegistrationReject")
}

func p2d5MappedEPSContexts(t *testing.T, schema *Schema) protoreflect.Message {
	t.Helper()
	listMD, err := schema.resolveMessage("ca.protocol.nas.v1.MappedEpsBearerContexts")
	if err != nil {
		t.Fatal(err)
	}
	ctxMD, err := schema.resolveMessage("ca.protocol.nas.v1.MappedEpsBearerContext")
	if err != nil {
		t.Fatal(err)
	}
	list := dynamicpb.NewMessage(listMD)
	contexts := listMD.Fields().ByName("contexts")
	one := dynamicpb.NewMessage(ctxMD)
	p2d2bSetUint(t, one, "eps_bearer_identity", 1)
	p2d2bSetEnum(t, one, "operation_code", 1)
	p2d2bSetBool(t, one, "e_bit", false)
	list.Mutable(contexts).List().Append(protoreflect.ValueOfMessage(one))
	return list
}

func p2d5RequestContext() map[string]bool {
	keys := []string{
		"capability_not_previously_provided_in_ue_requested_modification",
		"pdn_connection_established_in_s1_mode_and_moved_to_n1",
		"pdu_session_type_is_ip_or_ethernet",
		"ue_conveys_port_management_information_container",
		"ue_indicates_5gsm_capability",
		"ue_modifies_established_pdu_session_for_c2_communication",
		"ue_negotiates_ethernet_header_compression_after_s1_to_n1_change",
		"ue_negotiates_ip_header_compression_after_s1_to_n1_change",
		"ue_requests_always_on_pdu_session",
		"ue_requests_deletion_of_mapped_eps_bearer_contexts",
		"ue_requests_mbs_session_join_or_leave",
		"ue_requests_qos_differentiation_change_for_non_3gpp_devices",
		"ue_requests_specific_qos_flow_descriptions",
		"ue_requests_specific_qos_handling",
		"ue_requests_specific_qos_handling_for_pin_pdu_session",
		"ue_sends_ursp_rule_enforcement_reports",
		"ue_single_registration_with_n26_support",
		"ue_transmits_protocol_data",
		"ue_wishes_to_renegotiate_ethernet_header_compression",
		"ue_wishes_to_renegotiate_ip_header_compression",
	}
	ctx := make(map[string]bool, len(keys))
	for _, key := range keys {
		ctx[key] = false
	}
	ctx["ue_requests_deletion_of_mapped_eps_bearer_contexts"] = true
	return ctx
}

func TestPhase2D5MappedEPSAlternateIEI(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	requestMD, err := schema.resolveMessage("ca.protocol.nas.v1.PduSessionModificationRequest")
	if err != nil {
		t.Fatal(err)
	}
	request := dynamicpb.NewMessage(requestMD)
	p2d2bSetEnum(t, request, "extended_protocol_discriminator", 0x2E)
	p2d2bSetUint(t, request, "pdu_session_identity", 1)
	p2d2bSetUint(t, request, "procedure_transaction_identity", 1)
	p2d2bSetEnum(t, request, "message_type", 0xC9)
	request.Set(requestMD.Fields().ByName("mapped_eps_bearer_contexts"), protoreflect.ValueOfMessage(p2d5MappedEPSContexts(t, schema)))
	ctx := p2d5RequestContext()
	primary, err := schema.Encode(request.Interface(), EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Encode mapped ESP request: %v", err)
	}
	wantPrimary := mustHex(t, "2e0101c975000410000140")
	if !bytes.Equal(primary, wantPrimary) {
		t.Fatalf("primary request wire = %x, want %x", primary, wantPrimary)
	}
	altWire := mustHex(t, "2e0101c97f000410000140")
	decoded, err := schema.Decode(altWire, DecodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Decode alternate mapped ESP request: %v", err)
	}
	again, err := schema.Encode(decoded.Message, EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("canonical re-Encode: %v", err)
	}
	if !bytes.Equal(again, wantPrimary) {
		t.Fatalf("canonical re-Encode = %x, want %x", again, wantPrimary)
	}
	duplicate := mustHex(t, "2e0101c9750004100001407f000410000140")
	duplicateDecoded, err := schema.Decode(duplicate, DecodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Decode repeated mapped EPS alternate IEI: %v", err)
	}
	duplicateCanonical, err := schema.Encode(duplicateDecoded.Message, EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("canonical re-Encode repeated mapped EPS alternate IEI: %v", err)
	}
	if !bytes.Equal(duplicateCanonical, wantPrimary) {
		t.Fatalf("repeated mapped EPS alternate IEI canonical wire = %x, want first occurrence %x", duplicateCanonical, wantPrimary)
	}

	_, command := p2d2bFormalMessage(t, schema, "ca.protocol.nas.v1.PduSessionModificationCommand")
	command.Set(command.Descriptor().Fields().ByName("mapped_eps_bearer_contexts"), protoreflect.ValueOfMessage(p2d5MappedEPSContexts(t, schema)))
	commandCtx := p2d2bModificationCommandContext()
	commandCtx["network_wishes_to_renegotiate_ip_header_compression"] = false
	commandCtx["ue_and_network_support_cp_ciot_5gs_and_ip_header_compression"] = false
	commandCtx["eps_interworking_supported_for_pdu_session"] = true
	commandCtx["mapped_eps_bearer_contexts_modified"] = true
	primaryCommand, err := schema.Encode(command.Interface(), EncodeOptions{Context: commandCtx})
	if err != nil {
		t.Fatalf("Encode mapped ESP command: %v", err)
	}
	wantPrimaryCommand := mustHex(t, "2e0000cb75000410000140")
	if !bytes.Equal(primaryCommand, wantPrimaryCommand) {
		t.Fatalf("primary command wire = %x, want %x", primaryCommand, wantPrimaryCommand)
	}
	decodedCommand, err := schema.Decode(mustHex(t, "2e0000cb7f000410000140"), DecodeOptions{Context: commandCtx})
	if err != nil {
		t.Fatalf("Decode alternate mapped ESP command: %v", err)
	}
	againCommand, err := schema.Encode(decodedCommand.Message, EncodeOptions{Context: commandCtx})
	if err != nil {
		t.Fatalf("canonical command re-Encode: %v", err)
	}
	if !bytes.Equal(againCommand, wantPrimaryCommand) {
		t.Fatalf("canonical command re-Encode = %x, want %x", againCommand, wantPrimaryCommand)
	}
}

func p2d5ServiceReject(t *testing.T, schema *Schema) (protoreflect.Message, map[string]bool) {
	t.Helper()
	ctx := map[string]bool{
		"congestion_control_for_control_plane_user_data_active": false,
		"general_nas_level_mm_congestion_control_active":        true,
		"message_conveys_eap_failure":                           true,
		"message_sent_via_satellite_ngran_access":               false,
		"network_needs_to_indicate_active_pdu_sessions":         true,
		"ue_supports_extended_cag_information_list":             false,
	}
	decoded, err := schema.Decode(mustHex(t, "7e004d00500200015f010078000400010203"), DecodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("decode ServiceReject base: %v", err)
	}
	msg := decoded.Message.ProtoReflect()
	p2d5SetForbiddenTAIs(t, schema, msg)
	ctx["message_sent_via_satellite_ngran_access"] = true
	return msg, ctx
}

func TestPhase2D5ServiceRejectAlternateIEI(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	msg, ctx := p2d5ServiceReject(t, schema)
	primary, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Encode primary: %v", err)
	}
	wantPrimary := mustHex(t, "7e004d00500200015f0100780004000102031d07000000000102031e0700000000010203")
	if !bytes.Equal(primary, wantPrimary) {
		t.Fatalf("primary wire = %x, want %x", primary, wantPrimary)
	}
	for _, tc := range []struct {
		name string
		wire []byte
	}{
		{"roaming", mustHex(t, "7e004d00500200015f0100780004000102033b07000000000102031e0700000000010203")},
		{"regional", mustHex(t, "7e004d00500200015f0100780004000102031d07000000000102033c0700000000010203")},
		{"both", mustHex(t, "7e004d00500200015f0100780004000102033b07000000000102033c0700000000010203")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			decoded, err := schema.Decode(tc.wire, DecodeOptions{Context: ctx})
			if err != nil {
				t.Fatalf("Decode alternate ServiceReject: %v", err)
			}
			again, err := schema.Encode(decoded.Message, EncodeOptions{Context: ctx})
			if err != nil {
				t.Fatalf("canonical re-Encode: %v", err)
			}
			if !bytes.Equal(again, wantPrimary) {
				t.Fatalf("canonical re-Encode = %x, want %x", again, wantPrimary)
			}
		})
	}
}

func p2d5ContextForMessage(schema *Schema, message string) map[string]bool {
	ctx := map[string]bool{}
	for _, rule := range schema.Rules() {
		if rule.Condition == nil {
			continue
		}
		for _, binding := range rule.Condition.Bindings {
			if binding.Field.Message != message {
				continue
			}
			p2d5CollectContextKeys(binding.Expr, ctx)
		}
	}
	return ctx
}

func p2d5CollectContextKeys(expr *ConditionExpr, out map[string]bool) {
	if expr == nil {
		return
	}
	if expr.Operand != nil && expr.Operand.ContextKey != "" {
		out[expr.Operand.ContextKey] = false
	}
	for _, child := range expr.AllOf {
		p2d5CollectContextKeys(child, out)
	}
	for _, child := range expr.AnyOf {
		p2d5CollectContextKeys(child, out)
	}
	p2d5CollectContextKeys(expr.Not, out)
}

func p2d5DeregistrationRequest(t *testing.T, schema *Schema) (protoreflect.Message, map[string]bool) {
	t.Helper()
	_, msg := p2d2bFormalMessage(t, schema, "ca.protocol.nas.v1.DeregistrationRequestUeTerminated")
	deregMD, err := schema.resolveMessage("ca.protocol.nas.v1.DeRegistrationType")
	if err != nil {
		t.Fatal(err)
	}
	deregType := dynamicpb.NewMessage(deregMD)
	p2d2bSetEnum(t, deregType, "access_type", 1)
	msg.Set(msg.Descriptor().Fields().ByName("de_registration_type"), protoreflect.ValueOfMessage(deregType))
	p2d5SetForbiddenTAIs(t, schema, msg)
	ctx := p2d5ContextForMessage(schema, "ca.protocol.nas.v1.DeregistrationRequestUeTerminated")
	ctx["message_sent_via_satellite_ngran_access"] = true
	return msg, ctx
}

func TestPhase2D5DeregistrationRequestAlternateIEI(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	msg, ctx := p2d5DeregistrationRequest(t, schema)
	primary, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Encode primary: %v", err)
	}
	wantPrimary := mustHex(t, "7e0047011d07000000000102031e0700000000010203")
	if !bytes.Equal(primary, wantPrimary) {
		t.Fatalf("primary wire = %x, want %x", primary, wantPrimary)
	}
	for _, tc := range []struct {
		name string
		wire []byte
	}{
		{"roaming", mustHex(t, "7e0047013b07000000000102031e0700000000010203")},
		{"regional", mustHex(t, "7e0047011d07000000000102033c0700000000010203")},
		{"both", mustHex(t, "7e0047013b07000000000102033c0700000000010203")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			decoded, err := schema.Decode(tc.wire, DecodeOptions{Context: ctx})
			if err != nil {
				t.Fatalf("Decode alternate DeregistrationRequest: %v", err)
			}
			again, err := schema.Encode(decoded.Message, EncodeOptions{Context: ctx})
			if err != nil {
				t.Fatalf("canonical re-Encode: %v", err)
			}
			if !bytes.Equal(again, wantPrimary) {
				t.Fatalf("canonical re-Encode = %x, want %x", again, wantPrimary)
			}
		})
	}
}
