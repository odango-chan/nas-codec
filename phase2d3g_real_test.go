package nascodec

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

var p2d3gRequestContextKeys = []string{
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

func p2d3gNon3gppContext() map[string]bool {
	ctx := make(map[string]bool, len(p2d3gRequestContextKeys))
	for _, key := range p2d3gRequestContextKeys {
		ctx[key] = false
	}
	ctx["ue_requests_qos_differentiation_change_for_non_3gpp_devices"] = true
	return ctx
}

type p2d3gDeviceSpec struct {
	identifier []byte
	fill       func(*testing.T, protoreflect.Message)
}

func p2d3gBuildRequest(t *testing.T, schema *Schema, pduType int32, connectionField string, fill func(*testing.T, protoreflect.Message)) *dynamicpb.Message {
	return p2d3gBuildRequestWithDevices(t, schema, pduType, connectionField, []p2d3gDeviceSpec{
		{identifier: []byte{0xAA, 0xBB}, fill: fill},
	})
}

func p2d3gBuildRequestWithDevices(t *testing.T, schema *Schema, pduType int32, connectionField string, devices []p2d3gDeviceSpec) *dynamicpb.Message {
	t.Helper()
	reqMD, err := schema.resolveMessage("ca.protocol.nas.v1.PduSessionModificationRequest")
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
	req := dynamicpb.NewMessage(reqMD)
	p2d2bSetEnum(t, req, "extended_protocol_discriminator", 0x2E)
	p2d2bSetUint(t, req, "pdu_session_identity", 1)
	p2d2bSetUint(t, req, "procedure_transaction_identity", 1)
	p2d2bSetEnum(t, req, "message_type", 0xC9)
	info := dynamicpb.NewMessage(infoMD)
	p2d2bSetEnum(t, info, "pdu_session_type", pduType)
	for _, device := range devices {
		dev := dynamicpb.NewMessage(devMD)
		p2d2bSetBytes(t, dev, "non_3gpp_device_identifier", device.identifier)
		connection := devMD.Fields().ByName(protoreflect.Name(connectionField))
		if connection == nil {
			t.Fatalf("Non3gppDevice has no connection field %q", connectionField)
		}
		conn := dynamicpb.NewMessage(connection.Message())
		device.fill(t, conn)
		dev.Set(connection, protoreflect.ValueOfMessage(conn))
		info.Mutable(infoMD.Fields().ByName("devices")).List().Append(protoreflect.ValueOfMessage(dev))
	}
	req.Set(reqMD.Fields().ByName("non_3gpp_device_information"), protoreflect.ValueOfMessage(info))
	return req
}

func p2d3gDecodeAndRoundTrip(t *testing.T, schema *Schema, want []byte, ctx map[string]bool, pduType int32, connectionField string) protoreflect.Message {
	t.Helper()
	decoded, err := schema.Decode(want, DecodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got := string(decoded.MessageType.Desc.FullName()); got != "ca.protocol.nas.v1.PduSessionModificationRequest" {
		t.Fatalf("decoded message type = %s, want PduSessionModificationRequest", got)
	}
	reqMD, err := schema.resolveMessage("ca.protocol.nas.v1.PduSessionModificationRequest")
	if err != nil {
		t.Fatal(err)
	}
	req := decoded.Message.ProtoReflect()
	infoField := reqMD.Fields().ByName("non_3gpp_device_information")
	if !req.Has(infoField) {
		t.Fatal("decoded request has no non_3gpp_device_information")
	}
	info := req.Get(infoField).Message()
	infoMD := info.Descriptor()
	if got := info.Get(infoMD.Fields().ByName("pdu_session_type")).Enum(); got != protoreflect.EnumNumber(pduType) {
		t.Fatalf("decoded pdu_session_type = %v, want %d", got, pduType)
	}
	devices := info.Get(infoMD.Fields().ByName("devices")).List()
	if devices.Len() != 1 {
		t.Fatalf("decoded devices = %d, want 1", devices.Len())
	}
	dev := devices.Get(0).Message()
	devMD := dev.Descriptor()
	if got := dev.Get(devMD.Fields().ByName("non_3gpp_device_identifier")).Bytes(); !bytes.Equal(got, []byte{0xAA, 0xBB}) {
		t.Fatalf("decoded identifier = %x, want aabb", got)
	}
	selected := dev.WhichOneof(devMD.Oneofs().ByName("connection_information"))
	if selected == nil || string(selected.Name()) != connectionField {
		t.Fatalf("decoded connection oneof = %v, want %s", selected, connectionField)
	}
	again, err := schema.Encode(decoded.Message, EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("re-Encode: %v", err)
	}
	if !bytes.Equal(again, want) {
		t.Fatalf("decoded re-encode = %x, want %x", again, want)
	}
	return dev.Get(selected).Message()
}

func TestPhase2D3GFormalNon3gppConnectionBranchesPublicWire(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	addr := []byte{0x20, 0x01, 0x0d, 0xb8, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1}
	const addrHex = "20010db8000000000000000000000001"
	ipv4 := []byte{0x0A, 0x00, 0x00, 0x01}
	const ipv4Hex = "0a000001"

	tests := []struct {
		name            string
		pduType         int32
		connectionField string
		fill            func(*testing.T, protoreflect.Message)
		verify          func(*testing.T, protoreflect.Message)
		want            string
	}{
		{
			name:            "IPv6 address and port range",
			pduType:         2,
			connectionField: "ipv6_connection_information",
			fill: func(t *testing.T, conn protoreflect.Message) {
				md := conn.Descriptor()
				p2d2bSetBool(t, conn, "ipv6_prefix_present", false)
				p2d2bSetBool(t, conn, "ipv6_port_range_present", true)
				conn.Set(md.Fields().ByName("ipv6_address"), protoreflect.ValueOfBytes(append([]byte(nil), addr...)))
				p2d2bSetUint(t, conn, "number_of_ipv6_port_ranges", 0x7F)
				list := conn.Mutable(md.Fields().ByName("ipv6_port_ranges")).List()
				elem := list.NewElement().Message()
				p2d2bSetUint(t, elem, "port_range_low_limit", 0x0102)
				p2d2bSetUint(t, elem, "port_range_high_limit", 0x0304)
				list.Append(protoreflect.ValueOfMessage(elem))
			},
			verify: func(t *testing.T, conn protoreflect.Message) {
				md := conn.Descriptor()
				if got := conn.Get(md.Fields().ByName("ipv6_prefix_present")).Bool(); got {
					t.Error("decoded ipv6_prefix_present = true, want false")
				}
				if got := conn.Get(md.Fields().ByName("ipv6_port_range_present")).Bool(); !got {
					t.Error("decoded ipv6_port_range_present = false, want true")
				}
				if got := conn.Get(md.Fields().ByName("ipv6_address")).Bytes(); !bytes.Equal(got, addr) {
					t.Errorf("decoded IPv6 address = %x, want %x", got, addr)
				}
				if got := conn.Get(md.Fields().ByName("number_of_ipv6_port_ranges")).Uint(); got != 1 {
					t.Errorf("decoded IPv6 port count = %d, want 1", got)
				}
				list := conn.Get(md.Fields().ByName("ipv6_port_ranges")).List()
				if list.Len() != 1 {
					t.Fatalf("decoded IPv6 port ranges = %d, want 1", list.Len())
				}
				if got := list.Get(0).Message().Get(list.Get(0).Message().Descriptor().Fields().ByName("port_range_low_limit")).Uint(); got != 0x0102 {
					t.Errorf("decoded IPv6 port low = 0x%x, want 0x0102", got)
				}
			},
			want: "2e0101c97c001b" + "02" + "19" + "02aabb" + "02" + addrHex + "01" + "0102" + "0304",
		},
		{
			name:            "IPv6 prefix length zero without port range",
			pduType:         2,
			connectionField: "ipv6_connection_information",
			fill: func(t *testing.T, conn protoreflect.Message) {
				md := conn.Descriptor()
				p2d2bSetBool(t, conn, "ipv6_prefix_present", true)
				p2d2bSetBool(t, conn, "ipv6_port_range_present", false)
				field := md.Fields().ByName("ipv6_prefix")
				prefix := dynamicpb.NewMessage(field.Message())
				p2d2bSetBytes(t, prefix, "ipv6_address", addr)
				p2d2bSetUint(t, prefix, "prefix_length", 0)
				conn.Set(field, protoreflect.ValueOfMessage(prefix))
			},
			verify: func(t *testing.T, conn protoreflect.Message) {
				md := conn.Descriptor()
				if got := conn.Get(md.Fields().ByName("ipv6_prefix_present")).Bool(); !got {
					t.Error("decoded ipv6_prefix_present = false, want true")
				}
				if got := conn.Get(md.Fields().ByName("ipv6_port_range_present")).Bool(); got {
					t.Error("decoded ipv6_port_range_present = true, want false")
				}
				prefix := conn.Get(md.Fields().ByName("ipv6_prefix")).Message()
				if got := prefix.Get(prefix.Descriptor().Fields().ByName("ipv6_address")).Bytes(); !bytes.Equal(got, addr) {
					t.Errorf("decoded IPv6 prefix address = %x, want %x", got, addr)
				}
				if got := prefix.Get(prefix.Descriptor().Fields().ByName("prefix_length")).Uint(); got != 0 {
					t.Errorf("decoded IPv6 prefix length = %d, want 0", got)
				}
				if conn.Has(md.Fields().ByName("number_of_ipv6_port_ranges")) {
					t.Error("decoded IPv6 port count is present without the port range block")
				}
			},
			want: "2e0101c97c0017" + "02" + "15" + "02aabb" + "01" + addrHex + "00",
		},
		{
			name:            "IPv4v6 with IPv4 address and IPv6 address",
			pduType:         3,
			connectionField: "ipv4v6_connection_information",
			fill: func(t *testing.T, conn protoreflect.Message) {
				md := conn.Descriptor()
				p2d2bSetEnum(t, conn, "ipv4_address_presence", 1)
				p2d2bSetBool(t, conn, "ipv4_port_range_present", false)
				p2d2bSetEnum(t, conn, "ipv6_address_or_prefix_presence", 1)
				p2d2bSetBool(t, conn, "ipv6_port_range_present", false)
				p2d2bSetBytes(t, conn, "ipv4_address", ipv4)
				conn.Set(md.Fields().ByName("ipv6_address"), protoreflect.ValueOfBytes(append([]byte(nil), addr...)))
			},
			verify: func(t *testing.T, conn protoreflect.Message) {
				md := conn.Descriptor()
				if got := conn.Get(md.Fields().ByName("ipv4_address")).Bytes(); !bytes.Equal(got, ipv4) {
					t.Errorf("decoded IPv4 address = %x, want %x", got, ipv4)
				}
				if got := conn.Get(md.Fields().ByName("ipv6_address")).Bytes(); !bytes.Equal(got, addr) {
					t.Errorf("decoded IPv6 address = %x, want %x", got, addr)
				}
				if conn.Has(md.Fields().ByName("number_of_ipv4_port_ranges")) || conn.Has(md.Fields().ByName("number_of_ipv6_port_ranges")) {
					t.Error("decoded port range count is present without a port range block")
				}
			},
			want: "2e0101c97c001a" + "03" + "18" + "02aabb" + "09" + ipv4Hex + addrHex,
		},
		{
			name:            "IPv4v6 with IPv4 address, IPv6 prefix and both port ranges",
			pduType:         3,
			connectionField: "ipv4v6_connection_information",
			fill: func(t *testing.T, conn protoreflect.Message) {
				md := conn.Descriptor()
				p2d2bSetEnum(t, conn, "ipv4_address_presence", 1)
				p2d2bSetBool(t, conn, "ipv4_port_range_present", true)
				p2d2bSetEnum(t, conn, "ipv6_address_or_prefix_presence", 2)
				p2d2bSetBool(t, conn, "ipv6_port_range_present", true)
				p2d2bSetBytes(t, conn, "ipv4_address", ipv4)
				field := md.Fields().ByName("ipv6_prefix")
				prefix := dynamicpb.NewMessage(field.Message())
				p2d2bSetBytes(t, prefix, "ipv6_address", addr)
				p2d2bSetUint(t, prefix, "prefix_length", 0)
				conn.Set(field, protoreflect.ValueOfMessage(prefix))
				p2d2bSetUint(t, conn, "number_of_ipv4_port_ranges", 0x7F)
				v4list := conn.Mutable(md.Fields().ByName("ipv4_port_ranges")).List()
				v4elem := v4list.NewElement().Message()
				p2d2bSetUint(t, v4elem, "port_range_low_limit", 0x0102)
				p2d2bSetUint(t, v4elem, "port_range_high_limit", 0x0304)
				v4list.Append(protoreflect.ValueOfMessage(v4elem))
				p2d2bSetUint(t, conn, "number_of_ipv6_port_ranges", 0x7F)
				v6list := conn.Mutable(md.Fields().ByName("ipv6_port_ranges")).List()
				v6elem := v6list.NewElement().Message()
				p2d2bSetUint(t, v6elem, "port_range_low_limit", 0x0506)
				p2d2bSetUint(t, v6elem, "port_range_high_limit", 0x0708)
				v6list.Append(protoreflect.ValueOfMessage(v6elem))
			},
			verify: func(t *testing.T, conn protoreflect.Message) {
				md := conn.Descriptor()
				if got := conn.Get(md.Fields().ByName("ipv4_address")).Bytes(); !bytes.Equal(got, ipv4) {
					t.Errorf("decoded IPv4 address = %x, want %x", got, ipv4)
				}
				if got := conn.Get(md.Fields().ByName("number_of_ipv4_port_ranges")).Uint(); got != 1 {
					t.Errorf("decoded IPv4 port count = %d, want 1", got)
				}
				prefix := conn.Get(md.Fields().ByName("ipv6_prefix")).Message()
				if got := prefix.Get(prefix.Descriptor().Fields().ByName("prefix_length")).Uint(); got != 0 {
					t.Errorf("decoded IPv6 prefix length = %d, want 0", got)
				}
				if got := conn.Get(md.Fields().ByName("number_of_ipv6_port_ranges")).Uint(); got != 1 {
					t.Errorf("decoded IPv6 port count = %d, want 1", got)
				}
				v4list := conn.Get(md.Fields().ByName("ipv4_port_ranges")).List()
				if v4list.Len() != 1 {
					t.Fatalf("decoded IPv4 port ranges = %d, want 1", v4list.Len())
				}
				v6list := conn.Get(md.Fields().ByName("ipv6_port_ranges")).List()
				if v6list.Len() != 1 {
					t.Fatalf("decoded IPv6 port ranges = %d, want 1", v6list.Len())
				}
				if got := v6list.Get(0).Message().Get(v6list.Get(0).Message().Descriptor().Fields().ByName("port_range_high_limit")).Uint(); got != 0x0708 {
					t.Errorf("decoded IPv6 port high = 0x%x, want 0x0708", got)
				}
			},
			want: "2e0101c97c0025" + "03" + "23" + "02aabb" + "35" + ipv4Hex + "01" + "0102" + "0304" + addrHex + "00" + "01" + "0506" + "0708",
		},
		{
			name:            "Ethernet connection without VLAN tag",
			pduType:         5,
			connectionField: "ethernet_connection_information",
			fill: func(t *testing.T, conn protoreflect.Message) {
				p2d2bSetBool(t, conn, "vlan_tag_id_present", false)
				p2d2bSetBytes(t, conn, "mac_address", []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06})
			},
			verify: func(t *testing.T, conn protoreflect.Message) {
				md := conn.Descriptor()
				if got := conn.Get(md.Fields().ByName("vlan_tag_id_present")).Bool(); got {
					t.Error("decoded vlan_tag_id_present = true, want false")
				}
				if got := conn.Get(md.Fields().ByName("mac_address")).Bytes(); !bytes.Equal(got, []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}) {
					t.Errorf("decoded MAC address = %x, want 010203040506", got)
				}
				if conn.Has(md.Fields().ByName("vlan_tag_id")) {
					t.Error("decoded VLAN tag id is present although the VLAN block is absent")
				}
			},
			want: "2e0101c97c000c" + "05" + "0a" + "02aabb" + "00" + "010203040506",
		},
		{
			name:            "Ethernet connection with VLAN tag",
			pduType:         5,
			connectionField: "ethernet_connection_information",
			fill: func(t *testing.T, conn protoreflect.Message) {
				p2d2bSetBool(t, conn, "vlan_tag_id_present", true)
				p2d2bSetBytes(t, conn, "mac_address", []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06})
				p2d2bSetUint(t, conn, "vlan_tag_id", 0x1234)
			},
			verify: func(t *testing.T, conn protoreflect.Message) {
				md := conn.Descriptor()
				if got := conn.Get(md.Fields().ByName("vlan_tag_id_present")).Bool(); !got {
					t.Error("decoded vlan_tag_id_present = false, want true")
				}
				if got := conn.Get(md.Fields().ByName("mac_address")).Bytes(); !bytes.Equal(got, []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}) {
					t.Errorf("decoded MAC address = %x, want 010203040506", got)
				}
				if got := conn.Get(md.Fields().ByName("vlan_tag_id")).Uint(); got != 0x1234 {
					t.Errorf("decoded VLAN tag id = 0x%x, want 0x1234", got)
				}
			},
			want: "2e0101c97c000e" + "05" + "0c" + "02aabb" + "01" + "010203040506" + "1234",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := p2d3gNon3gppContext()
			req := p2d3gBuildRequest(t, schema, tc.pduType, tc.connectionField, tc.fill)
			wire, err := schema.Encode(req, EncodeOptions{Context: ctx})
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			want := mustHex(t, tc.want)
			if !bytes.Equal(wire, want) {
				t.Fatalf("public wire = %x, want %x", wire, want)
			}
			conn := p2d3gDecodeAndRoundTrip(t, schema, want, ctx, tc.pduType, tc.connectionField)
			tc.verify(t, conn)
		})
	}
}

// TestPhase2D3GFormalNon3gppMultiDevicePublicWire verifies the repeated
// Non3gppDevice list in the outer Non3gppDeviceInformation layout. Two
// Ethernet devices are encoded, decoded and re-encoded in one public wire.
func TestPhase2D3GFormalNon3gppMultiDevicePublicWire(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	ctx := p2d3gNon3gppContext()
	fill := func(mac []byte) func(*testing.T, protoreflect.Message) {
		return func(t *testing.T, conn protoreflect.Message) {
			p2d2bSetBool(t, conn, "vlan_tag_id_present", false)
			p2d2bSetBytes(t, conn, "mac_address", mac)
		}
	}
	req := p2d3gBuildRequestWithDevices(t, schema, 5, "ethernet_connection_information", []p2d3gDeviceSpec{
		{identifier: []byte{0xAA, 0xBB}, fill: fill([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06})},
		{identifier: []byte{0xCC, 0xDD}, fill: fill([]byte{0x06, 0x05, 0x04, 0x03, 0x02, 0x01})},
	})
	wire, err := schema.Encode(req, EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	want := mustHex(t, "2e0101c97c0017"+"05"+"0a"+"02aabb"+"00"+"010203040506"+"0a"+"02ccdd"+"00"+"060504030201")
	if !bytes.Equal(wire, want) {
		t.Fatalf("public wire = %x, want %x", wire, want)
	}
	decoded, err := schema.Decode(want, DecodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	reqMD, err := schema.resolveMessage("ca.protocol.nas.v1.PduSessionModificationRequest")
	if err != nil {
		t.Fatal(err)
	}
	msg := decoded.Message.ProtoReflect()
	info := msg.Get(reqMD.Fields().ByName("non_3gpp_device_information")).Message()
	infoMD := info.Descriptor()
	if got := info.Get(infoMD.Fields().ByName("pdu_session_type")).Enum(); got != 5 {
		t.Fatalf("decoded pdu_session_type = %v, want Ethernet", got)
	}
	devices := info.Get(infoMD.Fields().ByName("devices")).List()
	if devices.Len() != 2 {
		t.Fatalf("decoded devices = %d, want 2", devices.Len())
	}
	wantIDs := [][]byte{{0xAA, 0xBB}, {0xCC, 0xDD}}
	wantMACs := [][]byte{
		{0x01, 0x02, 0x03, 0x04, 0x05, 0x06},
		{0x06, 0x05, 0x04, 0x03, 0x02, 0x01},
	}
	for i := 0; i < devices.Len(); i++ {
		dev := devices.Get(i).Message()
		devMD := dev.Descriptor()
		if got := dev.Get(devMD.Fields().ByName("non_3gpp_device_identifier")).Bytes(); !bytes.Equal(got, wantIDs[i]) {
			t.Errorf("device %d identifier = %x, want %x", i, got, wantIDs[i])
		}
		selected := dev.WhichOneof(devMD.Oneofs().ByName("connection_information"))
		if selected == nil || string(selected.Name()) != "ethernet_connection_information" {
			t.Fatalf("device %d connection oneof = %v, want ethernet_connection_information", i, selected)
		}
		conn := dev.Get(selected).Message()
		if got := conn.Get(conn.Descriptor().Fields().ByName("mac_address")).Bytes(); !bytes.Equal(got, wantMACs[i]) {
			t.Errorf("device %d MAC = %x, want %x", i, got, wantMACs[i])
		}
	}
	again, err := schema.Encode(decoded.Message, EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("re-Encode: %v", err)
	}
	if !bytes.Equal(again, want) {
		t.Fatalf("decoded re-encode = %x, want %x", again, want)
	}
}
