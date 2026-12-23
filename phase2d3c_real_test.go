package nascodec

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

func TestPhase2D3CFormalSnssaiTimeValidityWindow(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	rule, ok := schema.Rule("R-SNSSAI-TIME-VALIDITY-WINDOW-LAYOUT")
	if !ok || rule.ElementLayout == nil {
		t.Fatal("formal SNSSAI time validity window layout is missing")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.SnssaiTimeValidityWindow")
	if err != nil {
		t.Fatal(err)
	}
	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
	start := uint64(0x0102030405060708)
	stop := uint64(0x1112131415161718)
	endTime := uint64(0x2122232425262728)

	tests := []struct {
		name          string
		length        uint32
		recurrence    bool
		recurrenceEnd *uint64
		want          string
	}{
		{name: "start and stop only", length: 16, want: "1001020304050607081112131415161718"},
		{name: "recurrence pattern only", length: 17, recurrence: true, want: "110102030405060708111213141516171800"},
		{name: "recurrence with end time", length: 25, recurrence: true, recurrenceEnd: &endTime, want: "1901020304050607081112131415161718002122232425262728"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			msg := dynamicpb.NewMessage(md)
			p2d2bSetUint(t, msg, "length_of_time_window", tc.length)
			msg.Set(md.Fields().ByName("start_time"), protoreflect.ValueOfUint64(start))
			msg.Set(md.Fields().ByName("stop_time"), protoreflect.ValueOfUint64(stop))
			if tc.recurrence {
				recurrence := msg.Mutable(md.Fields().ByName("recurrence")).Message()
				p2d2bSetEnum(t, recurrence, "recurrence_pattern", 0)
				if tc.recurrenceEnd != nil {
					recurrence.Set(recurrence.Descriptor().Fields().ByName("recurrence_end_time"), protoreflect.ValueOfUint64(*tc.recurrenceEnd))
				}
			}
			wire, err := schema.encodeLayout(rule, md, msg, ctx)
			if err != nil {
				t.Fatalf("encodeLayout: %v", err)
			}
			want := mustHex(t, tc.want)
			if !bytes.Equal(wire, want) {
				t.Fatalf("layout bytes = %x, want %x", wire, want)
			}
			decoded := dynamicpb.NewMessage(md)
			consumed, err := schema.decodeLayout(rule, md, decoded, want, ctx)
			if err != nil {
				t.Fatalf("decodeLayout: %v", err)
			}
			if consumed != len(want) {
				t.Fatalf("decodeLayout consumed %d, want %d", consumed, len(want))
			}
			if got := decoded.Get(md.Fields().ByName("length_of_time_window")).Uint(); got != uint64(tc.length) {
				t.Errorf("decoded length = %d, want %d", got, tc.length)
			}
			if got := decoded.Has(md.Fields().ByName("recurrence")); got != tc.recurrence {
				t.Errorf("recurrence presence = %v, want %v", got, tc.recurrence)
			}
			if tc.recurrenceEnd != nil {
				recurrence := decoded.Get(md.Fields().ByName("recurrence")).Message()
				if got := recurrence.Get(recurrence.Descriptor().Fields().ByName("recurrence_end_time")).Uint(); got != *tc.recurrenceEnd {
					t.Errorf("recurrence end time = 0x%x, want 0x%x", got, *tc.recurrenceEnd)
				}
			}
		})
	}
}

// TestPhase2D3CFormalPayloadContainerMultiplePayloads exercises the public
// wire path that the multi-step following-octets length support unlocks:
// PayloadContainer multiple_payloads with a length-delimited entry and an
// optional IE inside that entry.
func TestPhase2D3CFormalPayloadContainerMultiplePayloads(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}

	_, msg := p2d2bFormalMessage(t, schema, "ca.protocol.nas.v1.DlNasTransport")
	containerType := p2d2bFormalChild(t, msg, "payload_container_type")
	p2d2bSetEnum(t, containerType, "payload_container_type_value", 15)
	container := p2d2bFormalChild(t, msg, "payload_container")
	multiple := p2d2bFormalChild(t, container, "multiple_payloads")
	entryField := multiple.Descriptor().Fields().ByName("entries")
	entries := multiple.Mutable(entryField).List()
	entryDesc := entryField.Message()
	entry := dynamicpb.NewMessage(entryDesc)
	p2d2bSetEnum(t, entry, "payload_container_type", 1)
	optionalField := entry.Descriptor().Fields().ByName("optional_ies")
	optional := dynamicpb.NewMessage(optionalField.Message())
	p2d2bSetEnum(t, optional, "type_of_optional_ie", 18)
	p2d2bSetBytes(t, optional, "ie_value", []byte{0x05})
	entry.Mutable(optionalField).List().Append(protoreflect.ValueOfMessage(optional))
	p2d2bSetBytes(t, entry, "payload_container_entry_contents", []byte{0xAA, 0xBB})
	entries.Append(protoreflect.ValueOfMessage(entry))
	ctx := map[string]bool{"payload_container_contains_uplink_payload_not_forwarded": false}

	wire, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	want := mustHex(t, "7e00680f000901000611120105aabb")
	if !bytes.Equal(wire, want) {
		t.Fatalf("Encode wire = %x, want %x", wire, want)
	}
	decoded, err := schema.Decode(wire, DecodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	gotContainer := p2d2bFormalChild(t, decoded.Message.ProtoReflect(), "payload_container")
	gotMultiple := p2d2bFormalChild(t, gotContainer, "multiple_payloads")
	gotEntries := gotMultiple.Get(gotMultiple.Descriptor().Fields().ByName("entries")).List()
	if gotEntries.Len() != 1 {
		t.Fatalf("decoded entries = %d, want 1", gotEntries.Len())
	}
	gotEntry := gotEntries.Get(0).Message()
	if got := gotEntry.Get(gotEntry.Descriptor().Fields().ByName("payload_container_entry_contents")).Bytes(); !bytes.Equal(got, []byte{0xAA, 0xBB}) {
		t.Errorf("entry contents = %x, want aabb", got)
	}
	gotOptional := gotEntry.Get(gotEntry.Descriptor().Fields().ByName("optional_ies")).List()
	if gotOptional.Len() != 1 {
		t.Fatalf("decoded optional IEs = %d, want 1", gotOptional.Len())
	}
	if got := gotOptional.Get(0).Message().Get(gotOptional.Get(0).Message().Descriptor().Fields().ByName("ie_value")).Bytes(); !bytes.Equal(got, []byte{0x05}) {
		t.Errorf("optional IE value = %x, want 05", got)
	}
	again, err := schema.Encode(decoded.Message, EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("re-Encode: %v", err)
	}
	if !bytes.Equal(again, want) {
		t.Fatalf("Decode->Encode wire = %x, want %x", again, want)
	}
}

// TestPhase2D3CFormalPayloadContainerMultiplePayloadsZeroOptionalIE is the
// zero-count regression for the count delimiter: number_of_optional_ies is an
// implicit-presence proto3 scalar, so a legal encoded value of 0 must be
// readable even though proto presence reports the field as absent.
func TestPhase2D3CFormalPayloadContainerMultiplePayloadsZeroOptionalIE(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}

	_, msg := p2d2bFormalMessage(t, schema, "ca.protocol.nas.v1.DlNasTransport")
	containerType := p2d2bFormalChild(t, msg, "payload_container_type")
	p2d2bSetEnum(t, containerType, "payload_container_type_value", 15)
	container := p2d2bFormalChild(t, msg, "payload_container")
	multiple := p2d2bFormalChild(t, container, "multiple_payloads")
	entries := multiple.Mutable(multiple.Descriptor().Fields().ByName("entries")).List()
	entry := dynamicpb.NewMessage(multiple.Descriptor().Fields().ByName("entries").Message())
	p2d2bSetEnum(t, entry, "payload_container_type", 1)
	p2d2bSetBytes(t, entry, "payload_container_entry_contents", []byte{0xAA, 0xBB})
	entries.Append(protoreflect.ValueOfMessage(entry))
	ctx := map[string]bool{"payload_container_contains_uplink_payload_not_forwarded": false}

	wire, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	want := mustHex(t, "7e00680f000601000301aabb")
	if !bytes.Equal(wire, want) {
		t.Fatalf("Encode wire = %x, want %x", wire, want)
	}
	decoded, err := schema.Decode(wire, DecodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	gotContainer := p2d2bFormalChild(t, decoded.Message.ProtoReflect(), "payload_container")
	gotMultiple := p2d2bFormalChild(t, gotContainer, "multiple_payloads")
	gotEntries := gotMultiple.Get(gotMultiple.Descriptor().Fields().ByName("entries")).List()
	if gotEntries.Len() != 1 {
		t.Fatalf("decoded entries = %d, want 1", gotEntries.Len())
	}
	gotEntry := gotEntries.Get(0).Message()
	if optional := gotEntry.Get(gotEntry.Descriptor().Fields().ByName("optional_ies")).List(); optional.Len() != 0 {
		t.Fatalf("decoded optional IEs = %d, want 0", optional.Len())
	}
	if got := gotEntry.Get(gotEntry.Descriptor().Fields().ByName("payload_container_entry_contents")).Bytes(); !bytes.Equal(got, []byte{0xAA, 0xBB}) {
		t.Errorf("entry contents = %x, want aabb", got)
	}
	again, err := schema.Encode(decoded.Message, EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("re-Encode: %v", err)
	}
	if !bytes.Equal(again, want) {
		t.Fatalf("Decode->Encode wire = %x, want %x", again, want)
	}
}

func TestPhase2D3CFormalExtCagAdditionalInfo(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	rule, ok := schema.Rule("R-5GMM-EXT-CAG-ADDITIONAL-INFO-ELEMENT")
	if !ok || rule.ElementLayout == nil {
		t.Fatal("formal ext-CAG additional-info layout is missing")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.ExtendedCagIdWithAdditionalInfo")
	if err != nil {
		t.Fatal(err)
	}
	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
	period := []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0A, 0x0B, 0x0C, 0x0D, 0x0E, 0x0F}

	for _, withTime := range []bool{false, true} {
		name := "without time validity"
		if withTime {
			name = "with time validity"
		}
		t.Run(name, func(t *testing.T) {
			msg := dynamicpb.NewMessage(md)
			p2d2bSetUint(t, msg, "length_of_contents", 0x7FFF)
			cagID := msg.Mutable(md.Fields().ByName("cag_id")).Message()
			p2d2bSetBytes(t, cagID, "cag_id", []byte{0x01, 0x02, 0x03, 0x04})
			p2d2bSetEnum(t, msg, "svii", 0)
			p2d2bSetBool(t, msg, "tvii", withTime)
			if withTime {
				info := msg.Mutable(md.Fields().ByName("time_validity_information")).Message()
				periods := info.Mutable(info.Descriptor().Fields().ByName("time_periods")).List()
				item := dynamicpb.NewMessage(info.Descriptor().Fields().ByName("time_periods").Message())
				p2d2bSetBytes(t, item, "time_period", period)
				periods.Append(protoreflect.ValueOfMessage(item))
			}
			wire, err := schema.encodeLayout(rule, md, msg, ctx)
			if err != nil {
				t.Fatalf("encodeLayout: %v", err)
			}
			var wantHex string
			if withTime {
				wantHex = "0016010203040101" + "000102030405060708090a0b0c0d0e0f"
			} else {
				wantHex = "00050102030400"
			}
			want := mustHex(t, wantHex)
			if !bytes.Equal(wire, want) {
				t.Fatalf("layout bytes = %x, want %x", wire, want)
			}
			decoded := dynamicpb.NewMessage(md)
			consumed, err := schema.decodeLayout(rule, md, decoded, want, ctx)
			if err != nil {
				t.Fatalf("decodeLayout: %v", err)
			}
			if consumed != len(want) {
				t.Fatalf("decodeLayout consumed %d, want %d", consumed, len(want))
			}
			if got := decoded.Get(md.Fields().ByName("length_of_contents")).Uint(); got != uint64(len(want)-2) {
				t.Errorf("decoded length = %d, want %d", got, len(want)-2)
			}
			if got := decoded.Get(md.Fields().ByName("cag_id")).Message().Get(decoded.Get(md.Fields().ByName("cag_id")).Message().Descriptor().Fields().ByName("cag_id")).Bytes(); !bytes.Equal(got, []byte{0x01, 0x02, 0x03, 0x04}) {
				t.Errorf("cag_id = %x, want 01020304", got)
			}
			if got := decoded.Has(md.Fields().ByName("time_validity_information")); got != withTime {
				t.Errorf("time_validity_information presence = %v, want %v", got, withTime)
			}
			if withTime {
				info := decoded.Get(md.Fields().ByName("time_validity_information")).Message()
				periods := info.Get(info.Descriptor().Fields().ByName("time_periods")).List()
				if periods.Len() != 1 {
					t.Fatalf("decoded time periods = %d, want 1", periods.Len())
				}
				if got := periods.Get(0).Message().Get(periods.Get(0).Message().Descriptor().Fields().ByName("time_period")).Bytes(); !bytes.Equal(got, period) {
					t.Errorf("time_period = %x, want %x", got, period)
				}
				if got := info.Get(info.Descriptor().Fields().ByName("number_of_time_periods")).Uint(); got != 1 {
					t.Errorf("number_of_time_periods = %d, want 1", got)
				}
			}
		})
	}
}

// TestPhase2D3CFormalSequentialPortRangeCount exercises a count-derived scalar
// field that has no absolute bit_octet: the count occupies the next octet at
// the current cursor. The caller's count value is ignored on Encode and the
// wire value is validated against the repeated list after the element is read.
func TestPhase2D3CFormalSequentialPortRangeCount(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	rule, ok := schema.Rule("R-IPV4-CONNECTION-INFORMATION-LAYOUT")
	if !ok || rule.ElementLayout == nil {
		t.Fatal("formal IPv4 connection information layout is missing")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.Ipv4ConnectionInformation")
	if err != nil {
		t.Fatal(err)
	}
	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
	tests := []struct {
		name           string
		addressPresent bool
		portPresent    bool
		address        []byte
		ranges         [][2]uint32
		want           string
	}{
		{
			name:           "address and one port range",
			addressPresent: true,
			portPresent:    true,
			address:        []byte{0x0A, 0x00, 0x00, 0x01},
			ranges:         [][2]uint32{{0x0102, 0x0304}},
			want:           "030a0000010101020304",
		},
		{
			name:           "address only",
			addressPresent: true,
			portPresent:    false,
			address:        []byte{0xC0, 0x00, 0x02, 0x01},
			want:           "01c0000201",
		},
		{
			name:           "port range only",
			addressPresent: false,
			portPresent:    true,
			ranges:         [][2]uint32{{0x0102, 0x0304}},
			want:           "020101020304",
		},
		{
			name:           "two port ranges",
			addressPresent: true,
			portPresent:    true,
			address:        []byte{0x0A, 0x00, 0x00, 0x01},
			ranges:         [][2]uint32{{0x0102, 0x0304}, {0x0506, 0x0708}},
			want:           "030a000001020102030405060708",
		},
		{
			name:           "port range block with zero ranges",
			addressPresent: false,
			portPresent:    true,
			ranges:         nil,
			want:           "0200",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			msg := dynamicpb.NewMessage(md)
			p2d2bSetBool(t, msg, "ipv4_address_present", tc.addressPresent)
			p2d2bSetBool(t, msg, "ipv4_port_range_present", tc.portPresent)
			if tc.address != nil {
				p2d2bSetBytes(t, msg, "ipv4_address", tc.address)
			}
			if tc.portPresent {
				// Deliberately conflicting caller value: the encoder must derive
				// the count from the repeated list.
				p2d2bSetUint(t, msg, "number_of_ipv4_port_ranges", 0x7F)
				list := msg.Mutable(md.Fields().ByName("ipv4_port_ranges")).List()
				for _, r := range tc.ranges {
					elem := list.NewElement().Message()
					p2d2bSetUint(t, elem, "port_range_low_limit", r[0])
					p2d2bSetUint(t, elem, "port_range_high_limit", r[1])
					list.Append(protoreflect.ValueOfMessage(elem))
				}
			}
			wire, err := schema.encodeLayout(rule, md, msg, ctx)
			if err != nil {
				t.Fatalf("encodeLayout: %v", err)
			}
			want := mustHex(t, tc.want)
			if !bytes.Equal(wire, want) {
				t.Fatalf("layout bytes = %x, want %x", wire, want)
			}

			decoded := dynamicpb.NewMessage(md)
			consumed, err := schema.decodeLayout(rule, md, decoded, want, ctx)
			if err != nil {
				t.Fatalf("decodeLayout: %v", err)
			}
			if consumed != len(want) {
				t.Fatalf("decodeLayout consumed %d, want %d", consumed, len(want))
			}
			if got := decoded.Get(md.Fields().ByName("ipv4_address_present")).Bool(); got != tc.addressPresent {
				t.Errorf("ipv4_address_present = %v, want %v", got, tc.addressPresent)
			}
			if got := decoded.Get(md.Fields().ByName("ipv4_port_range_present")).Bool(); got != tc.portPresent {
				t.Errorf("ipv4_port_range_present = %v, want %v", got, tc.portPresent)
			}
			if tc.address != nil {
				if got := decoded.Get(md.Fields().ByName("ipv4_address")).Bytes(); !bytes.Equal(got, tc.address) {
					t.Errorf("ipv4_address = %x, want %x", got, tc.address)
				}
			}
			if tc.portPresent {
				if got := decoded.Get(md.Fields().ByName("number_of_ipv4_port_ranges")).Uint(); got != uint64(len(tc.ranges)) {
					t.Errorf("port range count = %d, want %d", got, len(tc.ranges))
				}
				if !decoded.Has(md.Fields().ByName("number_of_ipv4_port_ranges")) {
					t.Error("decoded port range count is not present")
				}
				list := decoded.Get(md.Fields().ByName("ipv4_port_ranges")).List()
				if list.Len() != len(tc.ranges) {
					t.Fatalf("decoded port ranges = %d, want %d", list.Len(), len(tc.ranges))
				}
				for i, r := range tc.ranges {
					elem := list.Get(i).Message()
					if got := elem.Get(elem.Descriptor().Fields().ByName("port_range_low_limit")).Uint(); got != uint64(r[0]) {
						t.Errorf("range %d low = 0x%x, want 0x%x", i, got, r[0])
					}
					if got := elem.Get(elem.Descriptor().Fields().ByName("port_range_high_limit")).Uint(); got != uint64(r[1]) {
						t.Errorf("range %d high = 0x%x, want 0x%x", i, got, r[1])
					}
				}
			} else {
				if decoded.Has(md.Fields().ByName("number_of_ipv4_port_ranges")) {
					t.Error("port range count is present although the port range block is absent")
				}
				if decoded.Get(md.Fields().ByName("ipv4_port_ranges")).List().Len() != 0 {
					t.Error("port range list is non-empty although the port range block is absent")
				}
			}
			again, err := schema.encodeLayout(rule, md, decoded, ctx)
			if err != nil {
				t.Fatalf("re-encodeLayout: %v", err)
			}
			if !bytes.Equal(again, want) {
				t.Fatalf("decoded re-encode = %x, want %x", again, want)
			}
		})
	}
	t.Run("count mismatch fails", func(t *testing.T) {
		_, err := schema.decodeLayout(rule, md, dynamicpb.NewMessage(md), mustHex(t, "020201020304"), ctx)
		if err == nil {
			t.Fatal("decode accepted a count larger than the available port ranges")
		}
		if !IsCode(err, ErrTruncated) {
			t.Errorf("count mismatch error = %v, want TRUNCATED", err)
		}
	})
	t.Run("count rule must name the sequential field", func(t *testing.T) {
		countRule, ok := schema.Rule("R-COUNT-NON-3GPP-IPV4-PORT-RANGES")
		if !ok || countRule.Count == nil {
			t.Fatal("formal IPv4 port range count rule is missing")
		}
		err := validateSequentialCountRuleField(countRule, LayoutStep{Field: "ipv4_address"}, md)
		if !IsCode(err, ErrInvalidDescriptor) {
			t.Errorf("mismatched sequential count rule = %v, want INVALID_DESCRIPTOR", err)
		}
	})
}

// TestPhase2D3CFormalNon3gppDeviceIPv4PublicWire exercises the full public
// PduSessionModificationRequest path for Non-3GPP device information with an
// IPv4 connection and a derived port-range count. The expected wire is fixed
// from the schema layout and is not generated by the encoder under test.
func TestPhase2D3CFormalNon3gppDeviceIPv4PublicWire(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.PduSessionModificationRequest")
	if err != nil {
		t.Fatal(err)
	}
	infoMD, err := schema.resolveMessage("ca.protocol.nas.v1.Non3gppDeviceInformation")
	if err != nil {
		t.Fatal(err)
	}
	devMD, err := schema.resolveMessage("ca.protocol.nas.v1.Non3gppDevice")
	if err != nil {
		t.Fatal(err)
	}
	connMD, err := schema.resolveMessage("ca.protocol.nas.v1.Ipv4ConnectionInformation")
	if err != nil {
		t.Fatal(err)
	}
	rangeMD, err := schema.resolveMessage("ca.protocol.nas.v1.PortRange")
	if err != nil {
		t.Fatal(err)
	}
	ctx := map[string]bool{}
	for _, key := range []string{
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
	} {
		ctx[key] = false
	}
	ctx["ue_requests_qos_differentiation_change_for_non_3gpp_devices"] = true

	msg := dynamicpb.NewMessage(md)
	p2d2bSetEnum(t, msg, "extended_protocol_discriminator", 0x2E)
	p2d2bSetUint(t, msg, "pdu_session_identity", 1)
	p2d2bSetUint(t, msg, "procedure_transaction_identity", 1)
	p2d2bSetEnum(t, msg, "message_type", 0xC9)
	info := dynamicpb.NewMessage(infoMD)
	p2d2bSetEnum(t, info, "pdu_session_type", 1)
	dev := dynamicpb.NewMessage(devMD)
	p2d2bSetBytes(t, dev, "non_3gpp_device_identifier", []byte{0xAA, 0xBB})
	conn := dynamicpb.NewMessage(connMD)
	p2d2bSetBool(t, conn, "ipv4_address_present", true)
	p2d2bSetBool(t, conn, "ipv4_port_range_present", true)
	p2d2bSetBytes(t, conn, "ipv4_address", []byte{0xC0, 0x00, 0x02, 0x01})
	portRange := dynamicpb.NewMessage(rangeMD)
	p2d2bSetUint(t, portRange, "port_range_low_limit", 0x0102)
	p2d2bSetUint(t, portRange, "port_range_high_limit", 0x0304)
	conn.Mutable(connMD.Fields().ByName("ipv4_port_ranges")).List().Append(protoreflect.ValueOfMessage(portRange))
	dev.Set(devMD.Fields().ByName("ipv4_connection_information"), protoreflect.ValueOfMessage(conn))
	info.Mutable(infoMD.Fields().ByName("devices")).List().Append(protoreflect.ValueOfMessage(dev))
	msg.Set(md.Fields().ByName("non_3gpp_device_information"), protoreflect.ValueOfMessage(info))

	if _, err := schema.Encode(msg, EncodeOptions{Context: ctx}); !IsCode(err, ErrMissingMandatory) {
		t.Fatalf("Encode with omitted derived count = %v, want MISSING_MANDATORY", err)
	}
	p2d2bSetUint(t, conn, "number_of_ipv4_port_ranges", 0x7F)
	wire, err := schema.Encode(msg, EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	want := mustHex(t, "2e0101c97c000f010d02aabb03c00002010101020304")
	if !bytes.Equal(wire, want) {
		t.Fatalf("public wire = %x, want %x", wire, want)
	}

	decoded, err := schema.Decode(want, DecodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got := string(decoded.MessageType.Desc.FullName()); got != "ca.protocol.nas.v1.PduSessionModificationRequest" {
		t.Fatalf("decoded message type = %s", got)
	}
	decodedMsg := decoded.Message.ProtoReflect()
	infoField := md.Fields().ByName("non_3gpp_device_information")
	if !decodedMsg.Has(infoField) {
		t.Fatal("decoded message has no non_3gpp_device_information")
	}
	infoDec := decodedMsg.Get(infoField).Message()
	if got := infoDec.Get(infoMD.Fields().ByName("pdu_session_type")).Enum(); got != 1 {
		t.Errorf("decoded pdu_session_type = %d, want IPv4", got)
	}
	devices := infoDec.Get(infoMD.Fields().ByName("devices")).List()
	if devices.Len() != 1 {
		t.Fatalf("decoded devices = %d, want 1", devices.Len())
	}
	devDec := devices.Get(0).Message()
	if got := devDec.Get(devMD.Fields().ByName("non_3gpp_device_identifier")).Bytes(); !bytes.Equal(got, []byte{0xAA, 0xBB}) {
		t.Errorf("decoded identifier = %x, want aabb", got)
	}
	connection := devDec.WhichOneof(devMD.Oneofs().ByName("connection_information"))
	if connection == nil || string(connection.Name()) != "ipv4_connection_information" {
		t.Fatalf("decoded connection oneof = %v, want ipv4_connection_information", connection)
	}
	connDec := devDec.Get(connection).Message()
	if got := connDec.Get(connMD.Fields().ByName("number_of_ipv4_port_ranges")).Uint(); got != 1 {
		t.Errorf("decoded port range count = %d, want 1", got)
	}
	ranges := connDec.Get(connMD.Fields().ByName("ipv4_port_ranges")).List()
	if ranges.Len() != 1 {
		t.Fatalf("decoded port ranges = %d, want 1", ranges.Len())
	}
	if got := ranges.Get(0).Message().Get(rangeMD.Fields().ByName("port_range_low_limit")).Uint(); got != 0x0102 {
		t.Errorf("decoded port range low = 0x%x, want 0x0102", got)
	}
	if got := ranges.Get(0).Message().Get(rangeMD.Fields().ByName("port_range_high_limit")).Uint(); got != 0x0304 {
		t.Errorf("decoded port range high = 0x%x, want 0x0304", got)
	}

	again, err := schema.Encode(decoded.Message, EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("re-Encode: %v", err)
	}
	if !bytes.Equal(again, want) {
		t.Fatalf("decoded re-encode = %x, want %x", again, want)
	}
	bad := mustHex(t, "2e0101c97c000f010d02aabb03c000020001020304")
	if _, err := schema.Decode(bad, DecodeOptions{Context: ctx}); !IsCode(err, ErrTruncated) {
		t.Fatalf("Decode with understated derived count = %v, want TRUNCATED", err)
	}
}
