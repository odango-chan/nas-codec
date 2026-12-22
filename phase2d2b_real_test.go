package nascodec

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// p2d2bFormalMessage builds a formal NAS message with only the header fields
// that identify it. Other header fields default to their zero values.
func p2d2bFormalMessage(t *testing.T, schema *Schema, fullName string) (*MessageType, protoreflect.Message) {
	t.Helper()
	mt, ok := schema.MessageByFullName(protoreflect.FullName(fullName))
	if !ok {
		t.Fatalf("formal descriptor has no %s", fullName)
	}
	msg := dynamicpb.NewMessage(mt.Desc)
	fields := msg.Descriptor().Fields()
	if fd := fields.ByName("extended_protocol_discriminator"); fd != nil {
		msg.Set(fd, protoreflect.ValueOfEnum(protoreflect.EnumNumber(mt.Meta.ExtendedProtocolDiscriminator)))
	}
	if mt.Selector != nil {
		msg.Set(mt.Selector.Desc, protoreflect.ValueOfEnum(protoreflect.EnumNumber(mt.Meta.MessageTypeCode)))
	}
	return mt, msg
}

func p2d2bFormalChild(t *testing.T, msg protoreflect.Message, fieldName string) protoreflect.Message {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
	if fd == nil || fd.Kind() != protoreflect.MessageKind || fd.IsList() {
		t.Fatalf("%s has no singular message field %s", msg.Descriptor().FullName(), fieldName)
	}
	return msg.Mutable(fd).Message()
}

func p2d2bRegistrationRejectContext(tngf bool) map[string]bool {
	return map[string]bool{
		"general_nas_level_mm_congestion_control_active":                      false,
		"message_conveys_eap_failure":                                         false,
		"message_sent_via_satellite_ngran_access":                             false,
		"network_assigns_or_deletes_cag_information_list":                     false,
		"network_rejects_requested_snssais":                                   false,
		"ue_supports_extended_cag_information_list":                           false,
		"ue_supports_extended_rejected_nssai":                                 false,
		"ue_supports_slice_based_n3iwf_selection_over_non_3gpp_access":        false,
		"ue_supports_slice_based_tngf_selection_over_trusted_non_3gpp_access": tngf,
	}
}

func p2d2bModificationCommandContext() map[string]bool {
	keys := []string{
		"atsss_parameters_of_ma_pdu_session_modified",
		"authorized_qos_flow_descriptions_modified",
		"authorized_qos_rules_modified",
		"eps_interworking_supported_for_pdu_session",
		"mapped_eps_bearer_contexts_modified",
		"network_conveys_port_management_information_container",
		"network_decides_to_inform_always_on_pdu_session",
		"network_determines_ecn_marking_for_l4s",
		"network_indicates_max_uplink_control_plane_data_rate",
		"network_performs_psa_relocation_for_ssc_mode_3",
		"network_provides_alternative_snssai_for_ssc_mode_1_or_3_pdu_session",
		"network_provides_n3qai",
		"network_provides_rq_timer_value",
		"network_provides_ul_pdu_set_protocol_description",
		"network_removes_ue_from_mbs_sessions",
		"network_transmits_protocol_data",
		"network_updates_mbs_security_information",
		"network_updates_mbs_service_area",
		"network_wishes_to_renegotiate_ethernet_header_compression",
		"network_wishes_to_renegotiate_ip_header_compression",
		"service_level_aa_reauthentication_completed_successfully_by_external_dn",
		"session_ambr_modified",
		"ue_and_network_support_cp_ciot_5gs_and_ethernet_header_compression",
		"ue_and_network_support_cp_ciot_5gs_and_ip_header_compression",
		"ue_requested_mbs_session_join_or_leave",
	}
	ctx := make(map[string]bool, len(keys))
	for _, key := range keys {
		ctx[key] = false
	}
	// The IE occurrence itself is conditional on both of these keys.
	ctx["network_wishes_to_renegotiate_ip_header_compression"] = true
	ctx["ue_and_network_support_cp_ciot_5gs_and_ip_header_compression"] = true
	return ctx
}

// TestPhase2D2BFormalConditionalBlockWire runs real ca-schemas structures whose
// conditional blocks are executable end to end. Each positive case checks
// independently fixed wire bytes, then Decode, then a byte-identical re-Encode.
func TestPhase2D2BFormalConditionalBlockWire(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}

	t.Run("TNAN information layout", func(t *testing.T) {
		type tnanCase struct {
			name     string
			tngf     bool
			ssid     bool
			wantWire string
		}
		cases := []tnanCase{
			{"both indicators false", false, false, "7e0044014d0100"},
			{"TNGF ID block only", true, false, "7e0044014d040102aabb"},
			{"SSID block only", false, true, "7e0044014d050203ccddee"},
			{"both blocks", true, true, "7e0044014d080302aabb03ccddee"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, msg := p2d2bFormalMessage(t, schema, "ca.protocol.nas.v1.RegistrationReject")
				cause := p2d2bFormalChild(t, msg, "five_gmm_cause")
				p2d2bSetEnum(t, cause, "cause_value", 1)
				tnan := p2d2bFormalChild(t, msg, "tnan_information")
				p2d2bSetBool(t, tnan, "tngf_id_ind", tc.tngf)
				p2d2bSetBool(t, tnan, "ssid_ind", tc.ssid)
				if tc.tngf && tc.ssid {
					p2d2bSetUint(t, tnan, "tngf_id_length", 2)
					p2d2bSetBytes(t, tnan, "tngf_id", []byte{0xAA, 0xBB})
					p2d2bSetUint(t, tnan, "ssid_length", 3)
					p2d2bSetBytes(t, tnan, "ssid", []byte{0xCC, 0xDD, 0xEE})
				} else if tc.tngf {
					p2d2bSetUint(t, tnan, "tngf_id_length", 2)
					p2d2bSetBytes(t, tnan, "tngf_id", []byte{0xAA, 0xBB})
				} else if tc.ssid {
					p2d2bSetUint(t, tnan, "ssid_length", 3)
					p2d2bSetBytes(t, tnan, "ssid", []byte{0xCC, 0xDD, 0xEE})
				}
				ctx := p2d2bRegistrationRejectContext(true)
				wire, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx})
				if err != nil {
					t.Fatalf("Encode: %v", err)
				}
				want := mustHex(t, tc.wantWire)
				if !bytes.Equal(wire, want) {
					t.Fatalf("Encode wire = %x, want %x", wire, want)
				}
				decoded, err := schema.Decode(wire, DecodeOptions{Context: ctx})
				if err != nil {
					t.Fatalf("Decode: %v", err)
				}
				gotTNAN := p2d2bFormalChild(t, decoded.Message.ProtoReflect(), "tnan_information")
				if got := p2d2bHas(t, gotTNAN, "tngf_id"); got != tc.tngf {
					t.Errorf("decoded tngf_id presence = %v, want %v", got, tc.tngf)
				}
				if got := p2d2bHas(t, gotTNAN, "ssid"); got != tc.ssid {
					t.Errorf("decoded ssid presence = %v, want %v", got, tc.ssid)
				}
				again, err := schema.Encode(decoded.Message, EncodeOptions{Context: ctx})
				if err != nil {
					t.Fatalf("re-Encode: %v", err)
				}
				if !bytes.Equal(again, want) {
					t.Fatalf("Decode->Encode wire = %x, want %x", again, want)
				}
			})
		}

	})

	t.Run("IP header compression configuration layout", func(t *testing.T) {
		type iphcCase struct {
			name       string
			withParams bool
			wantWire   string
		}
		cases := []iphcCase{
			{"additional parameters absent", false, "2e0000cb6603001234"},
			{"additional parameters present", true, "2e0000cb660600123401a1b2"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, msg := p2d2bFormalMessage(t, schema, "ca.protocol.nas.v1.PduSessionModificationCommand")
				ie := p2d2bFormalChild(t, msg, "ip_header_compression_configuration")
				p2d2bSetUint(t, ie, "max_cid", 0x1234)
				if tc.withParams {
					if fd := ie.Descriptor().Fields().ByName("additional_context_parameters_type"); fd == nil || fd.Enum() == nil || fd.Enum().Values().ByNumber(1) == nil {
						t.Fatal("formal IHCC enum value 1 is missing")
					}
					p2d2bSetEnum(t, ie, "additional_context_parameters_type", 1)
					p2d2bSetBytes(t, ie, "additional_context_parameters_container", []byte{0xA1, 0xB2})
				}
				ctx := p2d2bModificationCommandContext()
				wire, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx})
				if err != nil {
					t.Fatalf("Encode: %v", err)
				}
				want := mustHex(t, tc.wantWire)
				if !bytes.Equal(wire, want) {
					t.Fatalf("Encode wire = %x, want %x", wire, want)
				}
				decoded, err := schema.Decode(wire, DecodeOptions{Context: ctx})
				if err != nil {
					t.Fatalf("Decode: %v", err)
				}
				gotIE := p2d2bFormalChild(t, decoded.Message.ProtoReflect(), "ip_header_compression_configuration")
				if got := p2d2bHas(t, gotIE, "additional_context_parameters_type"); got != tc.withParams {
					t.Errorf("decoded additional parameters presence = %v, want %v", got, tc.withParams)
				}
				if tc.withParams {
					if got := gotIE.Get(gotIE.Descriptor().Fields().ByName("additional_context_parameters_type")).Enum(); got != 1 {
						t.Errorf("decoded additional_context_parameters_type = %d, want 1", got)
					}
					if got := gotIE.Get(gotIE.Descriptor().Fields().ByName("additional_context_parameters_container")).Bytes(); !bytes.Equal(got, []byte{0xA1, 0xB2}) {
						t.Errorf("decoded additional_context_parameters_container = %x, want a1b2", got)
					}
				}
				again, err := schema.Encode(decoded.Message, EncodeOptions{Context: ctx})
				if err != nil {
					t.Fatalf("re-Encode: %v", err)
				}
				if !bytes.Equal(again, want) {
					t.Fatalf("Decode->Encode wire = %x, want %x", again, want)
				}
			})
		}
	})

	t.Run("PayloadContainer content block", func(t *testing.T) {
		_, msg := p2d2bFormalMessage(t, schema, "ca.protocol.nas.v1.DlNasTransport")
		// Mutable creates the present mandatory payload container type message;
		// its enum value defaults to zero, which selects payload_content.
		_ = p2d2bFormalChild(t, msg, "payload_container_type")
		container := p2d2bFormalChild(t, msg, "payload_container")
		p2d2bSetBytes(t, container, "payload_content", []byte{0xAA, 0xBB})
		backoff := p2d2bFormalChild(t, msg, "back_off_timer_value")
		p2d2bSetBytes(t, backoff, "value", []byte{0x00})
		ctx := map[string]bool{"payload_container_contains_uplink_payload_not_forwarded": false}
		wire, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx})
		if err != nil {
			t.Fatalf("Encode: %v", err)
		}
		want := mustHex(t, "7e0068000002aabb370100")
		if !bytes.Equal(wire, want) {
			t.Fatalf("Encode wire = %x, want %x", wire, want)
		}
		decoded, err := schema.Decode(wire, DecodeOptions{Context: ctx})
		if err != nil {
			t.Fatalf("Decode: %v", err)
		}
		gotContainer := p2d2bFormalChild(t, decoded.Message.ProtoReflect(), "payload_container")
		if !p2d2bHas(t, gotContainer, "payload_content") {
			t.Error("decoded payload_content is absent")
		}
		if got := gotContainer.Get(gotContainer.Descriptor().Fields().ByName("payload_content")).Bytes(); !bytes.Equal(got, []byte{0xAA, 0xBB}) {
			t.Errorf("decoded payload_content = %x, want aabb", got)
		}
		again, err := schema.Encode(decoded.Message, EncodeOptions{Context: ctx})
		if err != nil {
			t.Fatalf("re-Encode: %v", err)
		}
		if !bytes.Equal(again, want) {
			t.Fatalf("Decode->Encode wire = %x, want %x", again, want)
		}
	})
}
