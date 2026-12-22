package nascodec

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// TestPhase2D3EFormalPacketFilterComponentDiscriminatorOctet exercises the
// generic discriminator-octet step and a terminal oneof variant without an
// inner length. The oneof member is selected by the numeric discriminator
// written by the discriminator step, not by a sibling field.
func TestPhase2D3EFormalPacketFilterComponentDiscriminatorOctet(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	rule, ok := schema.Rule("R-PACKET-FILTER-COMPONENT-ELEMENT")
	if !ok || rule.ElementLayout == nil {
		t.Fatal("formal packet filter component layout is missing")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.PacketFilterComponent")
	if err != nil {
		t.Fatal(err)
	}
	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}

	t.Run("match-all component has no value octets", func(t *testing.T) {
		msg := dynamicpb.NewMessage(md)
		fd := md.Fields().ByName("match_all")
		if fd == nil || fd.Message() == nil {
			t.Fatal("formal match_all oneof member is missing")
		}
		msg.Set(fd, protoreflect.ValueOfMessage(dynamicpb.NewMessage(fd.Message())))
		wire, err := schema.encodeLayout(rule, md, msg, ctx)
		if err != nil {
			t.Fatalf("encodeLayout: %v", err)
		}
		want := mustHex(t, "01")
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
		if got := decoded.Get(fd).Message(); got == nil {
			t.Error("decoded match_all member is absent")
		}
		again, err := schema.encodeLayout(rule, md, decoded, ctx)
		if err != nil {
			t.Fatalf("re-encodeLayout: %v", err)
		}
		if !bytes.Equal(again, want) {
			t.Fatalf("decoded re-encode = %x, want %x", again, want)
		}
	})

	t.Run("ipv4 address and mask component", func(t *testing.T) {
		msg := dynamicpb.NewMessage(md)
		fd := md.Fields().ByName("ipv4_remote_address")
		if fd == nil || fd.Message() == nil {
			t.Fatal("formal ipv4_remote_address oneof member is missing")
		}
		member := dynamicpb.NewMessage(fd.Message())
		p2d2bSetBytes(t, member, "ipv4_address", []byte{0x01, 0x02, 0x03, 0x04})
		p2d2bSetBytes(t, member, "ipv4_address_mask", []byte{0xFF, 0xFF, 0xFF, 0x00})
		msg.Set(fd, protoreflect.ValueOfMessage(member))
		wire, err := schema.encodeLayout(rule, md, msg, ctx)
		if err != nil {
			t.Fatalf("encodeLayout: %v", err)
		}
		want := mustHex(t, "1001020304ffffff00")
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
		got := decoded.Get(fd).Message()
		if got == nil {
			t.Fatal("decoded ipv4_remote_address member is absent")
		}
		if b := got.Get(got.Descriptor().Fields().ByName("ipv4_address")).Bytes(); !bytes.Equal(b, []byte{0x01, 0x02, 0x03, 0x04}) {
			t.Errorf("ipv4_address = %x, want 01020304", b)
		}
		if b := got.Get(got.Descriptor().Fields().ByName("ipv4_address_mask")).Bytes(); !bytes.Equal(b, []byte{0xFF, 0xFF, 0xFF, 0x00}) {
			t.Errorf("ipv4_address_mask = %x, want ffffff00", b)
		}
		again, err := schema.encodeLayout(rule, md, decoded, ctx)
		if err != nil {
			t.Fatalf("re-encodeLayout: %v", err)
		}
		if !bytes.Equal(again, want) {
			t.Fatalf("decoded re-encode = %x, want %x", again, want)
		}
	})

	t.Run("unknown discriminator fails closed", func(t *testing.T) {
		decoded := dynamicpb.NewMessage(md)
		_, err := schema.decodeLayout(rule, md, decoded, mustHex(t, "ff"), ctx)
		if !IsCode(err, ErrOneofSelection) {
			t.Fatalf("decodeLayout = %v, want ONEOF_SELECTION", err)
		}
	})
}

// TestPhase2D3EFormalSorContainerConditionalOneofs exercises the generic
// condition-based oneof selection and scalar bit-coordinate members. The SOR
// container has multiple oneofs whose members are selected by sor_data_type.
func TestPhase2D3EFormalSorContainerConditionalOneofs(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	rule, ok := schema.Rule("R-5GMM-SOR-CONTAINER-LAYOUT")
	if !ok || rule.ElementLayout == nil {
		t.Fatal("formal SOR container layout is missing")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.SorTransparentContainer")
	if err != nil {
		t.Fatal(err)
	}
	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
	const macHex = "101112131415161718191a1b1c1d1e1f"

	t.Run("acknowledgement data type", func(t *testing.T) {
		msg := dynamicpb.NewMessage(md)
		p2d2bSetEnum(t, msg, "sor_data_type", 1)
		for _, name := range []string{"msssnpnsils", "mssnpnsi", "mssi"} {
			p2d2bSetBool(t, msg, name, true)
		}
		ack := msg.Mutable(md.Fields().ByName("acknowledgement_data")).Message()
		p2d2bSetBytes(t, ack, "sor_mac_iue", mustHex(t, macHex))
		wire, err := schema.encodeLayout(rule, md, msg, ctx)
		if err != nil {
			t.Fatalf("encodeLayout: %v", err)
		}
		want := mustHex(t, "0f"+macHex)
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
		for _, tc := range []struct {
			oneof  string
			member string
		}{
			{"bit4_flag", "msssnpnsils"},
			{"bit3_flag", "mssnpnsi"},
			{"bit2_flag", "mssi"},
			{"payload", "acknowledgement_data"},
		} {
			od := md.Oneofs().ByName(protoreflect.Name(tc.oneof))
			if od == nil {
				t.Fatalf("formal oneof %s is missing", tc.oneof)
			}
			selected := decoded.WhichOneof(od)
			if selected == nil || string(selected.Name()) != tc.member {
				t.Fatalf("oneof %s selected %v, want %s", tc.oneof, selected, tc.member)
			}
		}
		if decoded.Get(md.Fields().ByName("sor_data_type")).Enum() != 1 {
			t.Errorf("sor_data_type = %d, want 1", decoded.Get(md.Fields().ByName("sor_data_type")).Enum())
		}
		gotAck := decoded.Get(md.Fields().ByName("acknowledgement_data")).Message()
		if got := gotAck.Get(gotAck.Descriptor().Fields().ByName("sor_mac_iue")).Bytes(); !bytes.Equal(got, mustHex(t, macHex)) {
			t.Errorf("sor_mac_iue = %x, want %s", got, macHex)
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

// TestPhase2D3EFormalSuciImsiBytesOneof exercises a terminal unframed-bytes
// oneof member selected by a condition, with no inner length field.
func TestPhase2D3EFormalSuciImsiBytesOneof(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	rule, ok := schema.Rule("R-5GMM-MOBILE-IDENTITY-SUCI-IMSI-LAYOUT")
	if !ok || rule.ElementLayout == nil {
		t.Fatal("formal SUCI IMSI layout is missing")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.SuciImsiContent")
	if err != nil {
		t.Fatal(err)
	}
	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
	msg := dynamicpb.NewMessage(md)
	for name, value := range map[string]uint32{
		"mcc_digit_1": 1, "mcc_digit_2": 2, "mcc_digit_3": 3,
		"mnc_digit_1": 4, "mnc_digit_2": 5, "mnc_digit_3": 6,
		"routing_indicator_digit_1": 7, "routing_indicator_digit_2": 8,
		"routing_indicator_digit_3": 9, "routing_indicator_digit_4": 1,
		"home_network_public_key_identifier": 2,
	} {
		p2d2bSetUint(t, msg, name, value)
	}
	p2d2bSetEnum(t, msg, "protection_scheme_id", 0)
	p2d2bSetBytes(t, msg, "msin_digits", []byte{0xAA, 0xBB, 0xCC})
	wire, err := schema.encodeLayout(rule, md, msg, ctx)
	if err != nil {
		t.Fatalf("encodeLayout: %v", err)
	}
	want := mustHex(t, "21635487190002aabbcc")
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
	od := md.Oneofs().ByName("scheme_output")
	if selected := decoded.WhichOneof(od); selected == nil || string(selected.Name()) != "msin_digits" {
		t.Fatalf("scheme_output selected %v, want msin_digits", selected)
	}
	if got := decoded.Get(md.Fields().ByName("msin_digits")).Bytes(); !bytes.Equal(got, []byte{0xAA, 0xBB, 0xCC}) {
		t.Errorf("msin_digits = %x, want aabbcc", got)
	}
	if got := decoded.Get(md.Fields().ByName("protection_scheme_id")).Enum(); got != 0 {
		t.Errorf("protection_scheme_id = %d, want 0", got)
	}
	again, err := schema.encodeLayout(rule, md, decoded, ctx)
	if err != nil {
		t.Fatalf("re-encodeLayout: %v", err)
	}
	if !bytes.Equal(again, want) {
		t.Fatalf("decoded re-encode = %x, want %x", again, want)
	}
}

// TestPhase2D3EFormalTaiListPartialOneof exercises a terminal condition-selected
// message oneof whose member layout has its own message-valued fields. It also
// validates the newly capable TAI list partial layout path.
func TestPhase2D3EFormalTaiListPartialOneof(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	rule, ok := schema.Rule("R-5GMM-TAI-LIST-PARTIAL-LAYOUT")
	if !ok || rule.ElementLayout == nil {
		t.Fatal("formal TAI list partial layout is missing")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.PartialTrackingAreaIdentityList")
	if err != nil {
		t.Fatal(err)
	}
	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
	msg := dynamicpb.NewMessage(md)
	p2d2bSetEnum(t, msg, "type_of_list", 1)
	p2d2bSetUint(t, msg, "number_of_elements", 1)
	consecutive := msg.Mutable(md.Fields().ByName("consecutive_tac_list")).Message()
	plmn := consecutive.Mutable(consecutive.Descriptor().Fields().ByName("plmn")).Message()
	for name, value := range map[string]uint32{
		"mcc_digit_1": 1, "mcc_digit_2": 2, "mcc_digit_3": 3,
		"mnc_digit_1": 4, "mnc_digit_2": 5, "mnc_digit_3": 6,
	} {
		p2d2bSetUint(t, plmn, name, value)
	}
	firstTAC := consecutive.Mutable(consecutive.Descriptor().Fields().ByName("first_tac")).Message()
	p2d2bSetUint(t, firstTAC, "tac", 0x123456)

	wire, err := schema.encodeLayout(rule, md, msg, ctx)
	if err != nil {
		t.Fatalf("encodeLayout: %v", err)
	}
	want := mustHex(t, "21216354123456")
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
	od := md.Oneofs().ByName("content")
	if selected := decoded.WhichOneof(od); selected == nil || string(selected.Name()) != "consecutive_tac_list" {
		t.Fatalf("content selected %v, want consecutive_tac_list", selected)
	}
	if got := decoded.Get(md.Fields().ByName("type_of_list")).Enum(); got != 1 {
		t.Errorf("type_of_list = %d, want 1", got)
	}
	if got := decoded.Get(md.Fields().ByName("number_of_elements")).Uint(); got != 1 {
		t.Errorf("number_of_elements = %d, want 1", got)
	}
	gotConsecutive := decoded.Get(md.Fields().ByName("consecutive_tac_list")).Message()
	gotPLMN := gotConsecutive.Get(gotConsecutive.Descriptor().Fields().ByName("plmn")).Message()
	if got := gotPLMN.Get(gotPLMN.Descriptor().Fields().ByName("mcc_digit_1")).Uint(); got != 1 {
		t.Errorf("mcc_digit_1 = %d, want 1", got)
	}
	gotTAC := gotConsecutive.Get(gotConsecutive.Descriptor().Fields().ByName("first_tac")).Message()
	if got := gotTAC.Get(gotTAC.Descriptor().Fields().ByName("tac")).Uint(); got != 0x123456 {
		t.Errorf("tac = 0x%x, want 0x123456", got)
	}
	again, err := schema.encodeLayout(rule, md, decoded, ctx)
	if err != nil {
		t.Fatalf("re-encodeLayout: %v", err)
	}
	if !bytes.Equal(again, want) {
		t.Fatalf("decoded re-encode = %x, want %x", again, want)
	}
}

// TestPhase2D3EFormalZeroValuedSiblingDiscriminator exercises discriminator
// value zero on an implicit-presence sibling enum. Proto presence reports the
// field as absent at zero, but the layout must still select the zero branch.
func TestPhase2D3EFormalZeroValuedSiblingDiscriminator(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	rule, ok := schema.Rule("R-LP-WUSPS-ASSISTANCE-INFORMATION-TYPE-LAYOUT")
	if !ok || rule.ElementLayout == nil {
		t.Fatal("formal LP-WUSPS assistance information layout is missing")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.LpWuspsAssistanceInformationType")
	if err != nil {
		t.Fatal(err)
	}
	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}

	tests := []struct {
		name      string
		typeValue int32
		field     string
		value     uint32
		wantHex   string
	}{
		{name: "zero type selects paging subgroup id", typeValue: 0, field: "lp_wusps_paging_subgroup_id", value: 5, wantHex: "05"},
		{name: "one type selects paging probability", typeValue: 1, field: "ue_paging_probability_information", value: 2, wantHex: "22"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			msg := dynamicpb.NewMessage(md)
			p2d2bSetEnum(t, msg, "type_of_information", tc.typeValue)
			if tc.field == "ue_paging_probability_information" {
				p2d2bSetEnum(t, msg, tc.field, int32(tc.value))
			} else {
				p2d2bSetUint(t, msg, tc.field, tc.value)
			}
			wire, err := schema.encodeLayout(rule, md, msg, ctx)
			if err != nil {
				t.Fatalf("encodeLayout: %v", err)
			}
			want := mustHex(t, tc.wantHex)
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
			od := md.Oneofs().ByName("value")
			if selected := decoded.WhichOneof(od); selected == nil || string(selected.Name()) != tc.field {
				t.Fatalf("value selected %v, want %s", selected, tc.field)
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
}

// TestPhase2D3EFormalAncestorDiscriminatorSource exercises a discriminator
// source in an ancestor message. The Non3gppDevice child is encoded with an
// explicitly pushed Non3gppDeviceInformation ancestor scope.
func TestPhase2D3EFormalAncestorDiscriminatorSource(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	rule, ok := schema.Rule("R-NON-3GPP-DEVICE-LAYOUT")
	if !ok || rule.ElementLayout == nil {
		t.Fatal("formal non-3GPP device layout is missing")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.Non3gppDevice")
	if err != nil {
		t.Fatal(err)
	}
	ancestorMD, err := schema.resolveMessage("ca.protocol.nas.v1.Non3gppDeviceInformation")
	if err != nil {
		t.Fatal(err)
	}
	ancestor := dynamicpb.NewMessage(ancestorMD)
	p2d2bSetEnum(t, ancestor, "pdu_session_type", 5)
	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
	ctx.pushScope(ancestor)

	msg := dynamicpb.NewMessage(md)
	p2d2bSetBytes(t, msg, "non_3gpp_device_identifier", []byte{0xAA, 0xBB})
	ethernet := msg.Mutable(md.Fields().ByName("ethernet_connection_information")).Message()
	p2d2bSetBool(t, ethernet, "vlan_tag_id_present", true)
	p2d2bSetBytes(t, ethernet, "mac_address", []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06})
	p2d2bSetUint(t, ethernet, "vlan_tag_id", 0x1234)
	wire, err := schema.encodeLayout(rule, md, msg, ctx)
	if err != nil {
		t.Fatalf("encodeLayout: %v", err)
	}
	want := mustHex(t, "0c02aabb010102030405061234")
	if !bytes.Equal(wire, want) {
		t.Fatalf("layout bytes = %x, want %x", wire, want)
	}

	decodeCtx := &evalContext{schema: schema, direction: directionMSToNetwork}
	decodeCtx.pushScope(ancestor)
	decoded := dynamicpb.NewMessage(md)
	consumed, err := schema.decodeLayout(rule, md, decoded, want, decodeCtx)
	if err != nil {
		t.Fatalf("decodeLayout: %v", err)
	}
	if consumed != len(want) {
		t.Fatalf("decodeLayout consumed %d, want %d", consumed, len(want))
	}
	od := md.Oneofs().ByName("connection_information")
	if selected := decoded.WhichOneof(od); selected == nil || string(selected.Name()) != "ethernet_connection_information" {
		t.Fatalf("connection_information selected %v, want ethernet_connection_information", selected)
	}
	if got := decoded.Get(md.Fields().ByName("non_3gpp_device_identifier")).Bytes(); !bytes.Equal(got, []byte{0xAA, 0xBB}) {
		t.Errorf("identifier = %x, want aabb", got)
	}
	if got := decoded.Get(md.Fields().ByName("length")).Uint(); got != 12 {
		t.Errorf("length = %d, want 12", got)
	}
	if got := decoded.Get(md.Fields().ByName("length_of_non_3gpp_device_identifier")).Uint(); got != 2 {
		t.Errorf("identifier length = %d, want 2", got)
	}
	gotEth := decoded.Get(md.Fields().ByName("ethernet_connection_information")).Message()
	if got := gotEth.Get(gotEth.Descriptor().Fields().ByName("mac_address")).Bytes(); !bytes.Equal(got, []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}) {
		t.Errorf("mac_address = %x, want 010203040506", got)
	}
	again, err := schema.encodeLayout(rule, md, decoded, ctx)
	if err != nil {
		t.Fatalf("re-encodeLayout: %v", err)
	}
	if !bytes.Equal(again, want) {
		t.Fatalf("decoded re-encode = %x, want %x", again, want)
	}
}
