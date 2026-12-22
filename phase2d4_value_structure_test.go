package nascodec

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

func p2d4ValueRoundTrip(t *testing.T, schema *Schema, md protoreflect.MessageDescriptor, msg protoreflect.Message, wantHex string, verify func(*testing.T, protoreflect.Message)) {
	t.Helper()
	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
	wire, err := schema.encodeMessageValue(md, msg, ctx)
	if err != nil {
		t.Fatalf("encodeMessageValue: %v", err)
	}
	want := mustHex(t, wantHex)
	if !bytes.Equal(wire, want) {
		t.Fatalf("value bytes = %x, want %x", wire, want)
	}
	decoded := dynamicpb.NewMessage(md)
	if err := schema.decodeMessageValue(md, decoded, want, ctx); err != nil {
		t.Fatalf("decodeMessageValue: %v", err)
	}
	if verify != nil {
		verify(t, decoded)
	}
	again, err := schema.encodeMessageValue(md, decoded, ctx)
	if err != nil {
		t.Fatalf("re-encodeMessageValue: %v", err)
	}
	if !bytes.Equal(again, want) {
		t.Fatalf("decoded re-encode = %x, want %x", again, want)
	}
}

func TestPhase2D4ServiceLevelValueMessages(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	t.Run("device id string", func(t *testing.T) {
		md, err := schema.resolveMessage("ca.protocol.nas.v1.ServiceLevelDeviceId")
		if err != nil {
			t.Fatal(err)
		}
		msg := dynamicpb.NewMessage(md)
		msg.Set(md.Fields().ByName("device_id"), protoreflect.ValueOfString("ABC"))
		p2d4ValueRoundTrip(t, schema, md, msg, "414243", func(t *testing.T, decoded protoreflect.Message) {
			if got := decoded.Get(decoded.Descriptor().Fields().ByName("device_id")).String(); got != "ABC" {
				t.Errorf("device_id = %q, want ABC", got)
			}
		})
	})
	t.Run("empty device id is rejected below minimum", func(t *testing.T) {
		md, err := schema.resolveMessage("ca.protocol.nas.v1.ServiceLevelDeviceId")
		if err != nil {
			t.Fatal(err)
		}
		ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
		_, err = schema.encodeMessageValue(md, dynamicpb.NewMessage(md), ctx)
		p2d2bRequireCode(t, err, ErrInvalidLength, "", "", "ca.protocol.nas.v1.ServiceLevelDeviceId")
	})

	serverMD, err := schema.resolveMessage("ca.protocol.nas.v1.ServiceLevelAaServerAddress")
	if err != nil {
		t.Fatal(err)
	}
	ipv6 := []byte{0x20, 0x01, 0x0d, 0xb8, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1}
	ipv6Hex := "20010db8000000000000000000000001"
	runServer := func(name, wantHex string, build func(*testing.T, protoreflect.Message), verify func(*testing.T, protoreflect.Message)) {
		t.Run(name, func(t *testing.T) {
			msg := dynamicpb.NewMessage(serverMD)
			build(t, msg)
			p2d4ValueRoundTrip(t, schema, serverMD, msg, wantHex, verify)
		})
	}
	runServer("IPv4 server address", "010a000001", func(t *testing.T, msg protoreflect.Message) {
		p2d2bSetEnum(t, msg, "address_type", 1)
		msg.Set(serverMD.Fields().ByName("ipv4_address"), protoreflect.ValueOfBytes([]byte{0x0A, 0x00, 0x00, 0x01}))
	}, func(t *testing.T, decoded protoreflect.Message) {
		if got := decoded.Get(decoded.Descriptor().Fields().ByName("ipv4_address")).Bytes(); !bytes.Equal(got, []byte{0x0A, 0x00, 0x00, 0x01}) {
			t.Errorf("ipv4_address = %x, want 0a000001", got)
		}
	})
	runServer("IPv6 server address", "02"+ipv6Hex, func(t *testing.T, msg protoreflect.Message) {
		p2d2bSetEnum(t, msg, "address_type", 2)
		msg.Set(serverMD.Fields().ByName("ipv6_address"), protoreflect.ValueOfBytes(append([]byte(nil), ipv6...)))
	}, func(t *testing.T, decoded protoreflect.Message) {
		if got := decoded.Get(decoded.Descriptor().Fields().ByName("ipv6_address")).Bytes(); !bytes.Equal(got, ipv6) {
			t.Errorf("ipv6_address = %x, want %x", got, ipv6)
		}
	})
	runServer("IPv4v6 server address", "03"+"0a000001"+ipv6Hex, func(t *testing.T, msg protoreflect.Message) {
		p2d2bSetEnum(t, msg, "address_type", 3)
		field := serverMD.Fields().ByName("ipv4v6_address")
		child := dynamicpb.NewMessage(field.Message())
		p2d2bSetBytes(t, child, "ipv4_address", []byte{0x0A, 0x00, 0x00, 0x01})
		p2d2bSetBytes(t, child, "ipv6_address", ipv6)
		msg.Set(field, protoreflect.ValueOfMessage(child))
	}, func(t *testing.T, decoded protoreflect.Message) {
		child := decoded.Get(decoded.Descriptor().Fields().ByName("ipv4v6_address")).Message()
		if got := child.Get(child.Descriptor().Fields().ByName("ipv4_address")).Bytes(); !bytes.Equal(got, []byte{0x0A, 0x00, 0x00, 0x01}) {
			t.Errorf("ipv4v6 ipv4_address = %x, want 0a000001", got)
		}
		if got := child.Get(child.Descriptor().Fields().ByName("ipv6_address")).Bytes(); !bytes.Equal(got, ipv6) {
			t.Errorf("ipv4v6 ipv6_address = %x, want %x", got, ipv6)
		}
	})
	runServer("FQDN server address", "046578616d706c652e636f6d", func(t *testing.T, msg protoreflect.Message) {
		p2d2bSetEnum(t, msg, "address_type", 4)
		msg.Set(serverMD.Fields().ByName("fqdn"), protoreflect.ValueOfBytes([]byte("example.com")))
	}, func(t *testing.T, decoded protoreflect.Message) {
		if got := decoded.Get(decoded.Descriptor().Fields().ByName("fqdn")).Bytes(); string(got) != "example.com" {
			t.Errorf("fqdn = %q, want example.com", got)
		}
	})

	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
	t.Run("missing server address member is rejected", func(t *testing.T) {
		msg := dynamicpb.NewMessage(serverMD)
		p2d2bSetEnum(t, msg, "address_type", 1)
		_, err := schema.encodeMessageValue(serverMD, msg, ctx)
		p2d2bRequireCode(t, err, ErrMissingMandatory, "", "", "ca.protocol.nas.v1.ServiceLevelAaServerAddress")
	})
	t.Run("server address discriminator mismatch is rejected", func(t *testing.T) {
		msg := dynamicpb.NewMessage(serverMD)
		p2d2bSetEnum(t, msg, "address_type", 1)
		msg.Set(serverMD.Fields().ByName("ipv6_address"), protoreflect.ValueOfBytes(append([]byte(nil), ipv6...)))
		_, err := schema.encodeMessageValue(serverMD, msg, ctx)
		p2d2bRequireCode(t, err, ErrOneofSelection, "", "ipv6_address", "ca.protocol.nas.v1.ServiceLevelAaServerAddress")
	})
	t.Run("empty server address value is rejected below minimum", func(t *testing.T) {
		msg := dynamicpb.NewMessage(serverMD)
		p2d2bSetEnum(t, msg, "address_type", 1)
		msg.Set(serverMD.Fields().ByName("ipv4_address"), protoreflect.ValueOfBytes(nil))
		_, err := schema.encodeMessageValue(serverMD, msg, ctx)
		p2d2bRequireCode(t, err, ErrInvalidLength, "", "", "ca.protocol.nas.v1.ServiceLevelAaServerAddress")
	})
}

func TestPhase2D4RemoteUeValueMessageFields(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}

	t.Run("TCP port range message field", func(t *testing.T) {
		md, err := schema.resolveMessage("ca.protocol.nas.v1.RemoteUeIpv4TcpPortRangeInformation")
		if err != nil {
			t.Fatal(err)
		}
		msg := dynamicpb.NewMessage(md)
		p2d2bSetBytes(t, msg, "ipv4_address", []byte{0x0A, 0x00, 0x00, 0x01})
		field := md.Fields().ByName("tcp_port_range")
		child := dynamicpb.NewMessage(field.Message())
		p2d2bSetUint(t, child, "lowest_port", 0x0102)
		p2d2bSetUint(t, child, "highest_port", 0x0304)
		msg.Set(field, protoreflect.ValueOfMessage(child))
		p2d4ValueRoundTrip(t, schema, md, msg, "0a00000101020304", func(t *testing.T, decoded protoreflect.Message) {
			got := decoded.Get(field).Message()
			if v := got.Get(got.Descriptor().Fields().ByName("lowest_port")).Uint(); v != 0x0102 {
				t.Errorf("lowest_port = 0x%x, want 0x0102", v)
			}
			if v := got.Get(got.Descriptor().Fields().ByName("highest_port")).Uint(); v != 0x0304 {
				t.Errorf("highest_port = 0x%x, want 0x0304", v)
			}
		})
	})

	t.Run("UDP and TCP port range message fields", func(t *testing.T) {
		md, err := schema.resolveMessage("ca.protocol.nas.v1.RemoteUeIpv4UdpTcpPortRangeInformation")
		if err != nil {
			t.Fatal(err)
		}
		msg := dynamicpb.NewMessage(md)
		p2d2bSetBytes(t, msg, "ipv4_address", []byte{0x0A, 0x00, 0x00, 0x02})
		udpField := md.Fields().ByName("udp_port_range")
		udp := dynamicpb.NewMessage(udpField.Message())
		p2d2bSetUint(t, udp, "lowest_port", 0x0506)
		p2d2bSetUint(t, udp, "highest_port", 0x0708)
		msg.Set(udpField, protoreflect.ValueOfMessage(udp))
		tcpField := md.Fields().ByName("tcp_port_range")
		tcp := dynamicpb.NewMessage(tcpField.Message())
		p2d2bSetUint(t, tcp, "lowest_port", 0x090A)
		p2d2bSetUint(t, tcp, "highest_port", 0x0B0C)
		msg.Set(tcpField, protoreflect.ValueOfMessage(tcp))
		p2d4ValueRoundTrip(t, schema, md, msg, "0a00000205060708090a0b0c", func(t *testing.T, decoded protoreflect.Message) {
			gotUDP := decoded.Get(udpField).Message()
			if v := gotUDP.Get(gotUDP.Descriptor().Fields().ByName("highest_port")).Uint(); v != 0x0708 {
				t.Errorf("udp highest_port = 0x%x, want 0x0708", v)
			}
			gotTCP := decoded.Get(tcpField).Message()
			if v := gotTCP.Get(gotTCP.Descriptor().Fields().ByName("lowest_port")).Uint(); v != 0x090A {
				t.Errorf("tcp lowest_port = 0x%x, want 0x090A", v)
			}
		})
	})
}

func TestPhase2D4MobileIdentityValueOneof(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.FiveGsMobileIdentity")
	if err != nil {
		t.Fatal(err)
	}
	t.Run("5G-GUTI identity", func(t *testing.T) {
		msg := dynamicpb.NewMessage(md)
		p2d2bSetEnum(t, msg, "type_of_identity", 2)
		p2d2bSetUint(t, msg, "guti_or_stmsi_fixed_bits", 30)
		field := md.Fields().ByName("five_g_guti")
		child := dynamicpb.NewMessage(field.Message())
		p2d2bSetUint(t, child, "five_g_tmsi", 0x01020304)
		msg.Set(field, protoreflect.ValueOfMessage(child))
		p2d4ValueRoundTrip(t, schema, md, msg, "f2"+"00000000000001020304", func(t *testing.T, decoded protoreflect.Message) {
			if got := decoded.WhichOneof(decoded.Descriptor().Oneofs().ByName("identity")); got == nil || got.Name() != "five_g_guti" {
				t.Fatalf("identity oneof = %v, want five_g_guti", got)
			}
			gotChild := decoded.Get(field).Message()
			if v := gotChild.Get(gotChild.Descriptor().Fields().ByName("five_g_tmsi")).Uint(); v != 0x01020304 {
				t.Errorf("five_g_tmsi = 0x%x, want 0x01020304", v)
			}
		})
	})
	t.Run("5G-S-TMSI identity", func(t *testing.T) {
		msg := dynamicpb.NewMessage(md)
		p2d2bSetEnum(t, msg, "type_of_identity", 4)
		p2d2bSetUint(t, msg, "guti_or_stmsi_fixed_bits", 30)
		field := md.Fields().ByName("five_g_s_tmsi")
		child := dynamicpb.NewMessage(field.Message())
		p2d2bSetUint(t, child, "five_g_tmsi", 0x01020304)
		msg.Set(field, protoreflect.ValueOfMessage(child))
		p2d4ValueRoundTrip(t, schema, md, msg, "f4"+"000001020304", func(t *testing.T, decoded protoreflect.Message) {
			if got := decoded.WhichOneof(decoded.Descriptor().Oneofs().ByName("identity")); got == nil || got.Name() != "five_g_s_tmsi" {
				t.Fatalf("identity oneof = %v, want five_g_s_tmsi", got)
			}
		})
	})
	t.Run("missing identity member is rejected", func(t *testing.T) {
		msg := dynamicpb.NewMessage(md)
		p2d2bSetEnum(t, msg, "type_of_identity", 2)
		p2d2bSetUint(t, msg, "guti_or_stmsi_fixed_bits", 30)
		ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
		_, err := schema.encodeMessageValue(md, msg, ctx)
		p2d2bRequireCode(t, err, ErrMissingMandatory, "", "", "ca.protocol.nas.v1.FiveGsMobileIdentity")
	})
	t.Run("identity member inconsistent with type is rejected", func(t *testing.T) {
		msg := dynamicpb.NewMessage(md)
		p2d2bSetEnum(t, msg, "type_of_identity", 4)
		p2d2bSetUint(t, msg, "guti_or_stmsi_fixed_bits", 30)
		field := md.Fields().ByName("five_g_guti")
		msg.Set(field, protoreflect.ValueOfMessage(dynamicpb.NewMessage(field.Message())))
		ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
		_, err := schema.encodeMessageValue(md, msg, ctx)
		p2d2bRequireCode(t, err, ErrConditionViolation, "R-5GMM-MOBILE-IDENTITY-VARIANT", "five_g_guti", "ca.protocol.nas.v1.FiveGsMobileIdentity")
	})
}

func TestPhase2D4PublicServiceLevelValues(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	_, msg := p2d2aFormalSLAMessage(t, schema, 0x10, 0x20)
	containerFD := msg.Descriptor().Fields().ByName("service_level_aa_container")
	container := msg.Get(containerFD).Message()
	params := container.Get(container.Descriptor().Fields().ByName("parameters")).List()
	for i := 0; i < params.Len(); i++ {
		param := params.Get(i).Message()
		param.Set(param.Descriptor().Fields().ByName("length"), protoreflect.ValueOfUint32(0x7F))
	}
	wire, err := schema.Encode(msg.Interface(), EncodeOptions{})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	want := mustHex(t, "2e0000d8000c10034142432005010a000001")
	if !bytes.Equal(wire, want) {
		t.Fatalf("public wire = %x, want %x", wire, want)
	}
	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	decodedContainer := decoded.Message.ProtoReflect().Get(containerFD).Message()
	decodedParams := decodedContainer.Get(decodedContainer.Descriptor().Fields().ByName("parameters")).List()
	if decodedParams.Len() != 2 {
		t.Fatalf("decoded parameters = %d, want 2", decodedParams.Len())
	}
	first := decodedParams.Get(0).Message()
	if got := first.Get(first.Descriptor().Fields().ByName("parameter_type")).Enum(); got != 0x10 {
		t.Errorf("first parameter_type = 0x%x, want 0x10", got)
	}
	if got := first.Get(first.Descriptor().Fields().ByName("length")).Uint(); got != 3 {
		t.Errorf("first parameter length = %d, want 3", got)
	}
	firstDevice := first.Get(first.Descriptor().Fields().ByName("service_level_device_id")).Message()
	if got := firstDevice.Get(firstDevice.Descriptor().Fields().ByName("device_id")).String(); got != "ABC" {
		t.Errorf("first device_id = %q, want ABC", got)
	}
	second := decodedParams.Get(1).Message()
	if got := second.Get(second.Descriptor().Fields().ByName("parameter_type")).Enum(); got != 0x20 {
		t.Errorf("second parameter_type = 0x%x, want 0x20", got)
	}
	if got := second.Get(second.Descriptor().Fields().ByName("length")).Uint(); got != 5 {
		t.Errorf("second parameter length = %d, want 5", got)
	}
	secondServer := second.Get(second.Descriptor().Fields().ByName("service_level_aa_server_address")).Message()
	if got := secondServer.Get(secondServer.Descriptor().Fields().ByName("address_type")).Enum(); got != 1 {
		t.Errorf("second address_type = %v, want IPv4", got)
	}
	if got := secondServer.Get(secondServer.Descriptor().Fields().ByName("ipv4_address")).Bytes(); !bytes.Equal(got, []byte{0x0A, 0x00, 0x00, 0x01}) {
		t.Errorf("second ipv4_address = %x, want 0a000001", got)
	}
	again, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("re-Encode: %v", err)
	}
	if !bytes.Equal(again, want) {
		t.Fatalf("decoded re-encode = %x, want %x", again, want)
	}
}

func TestPhase2D4RemoteUeProtocolLayout(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	rule, ok := schema.Rule("R-REMOTE-UE-PROTOCOL-AND-ADDRESS-INFORMATION-LAYOUT")
	if !ok || rule.ElementLayout == nil {
		t.Fatal("formal remote UE protocol layout rule is missing")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.RemoteUeProtocolAndAddressInformation")
	if err != nil {
		t.Fatal(err)
	}
	msg := dynamicpb.NewMessage(md)
	p2d2bSetEnum(t, msg, "protocol_used", 1)
	p2d2bSetBool(t, msg, "udp_port_range_for_ipv4_indicator", false)
	p2d2bSetBool(t, msg, "tcp_port_range_for_ipv4_indicator", true)
	field := md.Fields().ByName("ipv4_tcp_port_range_information")
	child := dynamicpb.NewMessage(field.Message())
	p2d2bSetBytes(t, child, "ipv4_address", []byte{0x0A, 0x00, 0x00, 0x01})
	portField := child.Descriptor().Fields().ByName("tcp_port_range")
	port := dynamicpb.NewMessage(portField.Message())
	p2d2bSetUint(t, port, "lowest_port", 0x0102)
	p2d2bSetUint(t, port, "highest_port", 0x0304)
	child.Set(portField, protoreflect.ValueOfMessage(port))
	msg.Set(field, protoreflect.ValueOfMessage(child))

	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
	wire, err := schema.encodeLayout(rule, md, msg, ctx)
	if err != nil {
		t.Fatalf("encodeLayout: %v", err)
	}
	want := mustHex(t, "090a00000101020304")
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
	if got := decoded.Get(decoded.Descriptor().Fields().ByName("protocol_used")).Enum(); got != 1 {
		t.Errorf("protocol_used = %v, want IPv4", got)
	}
	if got := decoded.Get(decoded.Descriptor().Fields().ByName("tcp_port_range_for_ipv4_indicator")).Bool(); !got {
		t.Error("tcp_port_range_for_ipv4_indicator = false, want true")
	}
	gotChild := decoded.Get(field).Message()
	if got := gotChild.Get(gotChild.Descriptor().Fields().ByName("ipv4_address")).Bytes(); !bytes.Equal(got, []byte{0x0A, 0x00, 0x00, 0x01}) {
		t.Errorf("child ipv4_address = %x, want 0a000001", got)
	}
	gotPort := gotChild.Get(gotChild.Descriptor().Fields().ByName("tcp_port_range")).Message()
	if got := gotPort.Get(gotPort.Descriptor().Fields().ByName("lowest_port")).Uint(); got != 0x0102 {
		t.Errorf("child tcp lowest_port = 0x%x, want 0x0102", got)
	}
	again, err := schema.encodeLayout(rule, md, decoded, ctx)
	if err != nil {
		t.Fatalf("re-encodeLayout: %v", err)
	}
	if !bytes.Equal(again, want) {
		t.Fatalf("decoded re-encode = %x, want %x", again, want)
	}
}
