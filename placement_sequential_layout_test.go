package nascodec

import (
	"bytes"
	"os"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

func TestPlacementSequentialLayoutTrailers(t *testing.T) {
	path := os.Getenv("NAS_PLACEMENT_DESCRIPTOR")
	if path == "" {
		t.Skip("NAS_PLACEMENT_DESCRIPTOR is not set")
	}
	t.Setenv("NAS_CODEC_FULL_DESCRIPTOR", path)
	t.Setenv("CA_NAS_DESCRIPTOR", path)
	schema := loadExternalFullDescriptor(t)

	tests := []struct {
		name   string
		layout string
		wire   string
	}{
		{
			name:   "NSSRG values after variable S-NSSAI",
			layout: "R-5GMM-NSSRG-VALUES-FOR-SNSSAI-ELEMENT",
			wire:   "0401010a0b",
		},
		{
			name:   "NSAG priority with absent optional TAI list",
			layout: "R-5GMM-NSAG-ENTRY-ELEMENT",
			wire:   "050102010105",
		},
		{
			name:   "On-demand NSSAI without optional timer",
			layout: "R-ON-DEMAND-NSSAI-INFORMATION-LAYOUT",
			wire:   "020101",
		},
		{
			name:   "On-demand NSSAI with optional timer",
			layout: "R-ON-DEMAND-NSSAI-INFORMATION-LAYOUT",
			wire:   "050101000000",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rule := schema.rules[tc.layout]
			if rule == nil || rule.ElementLayout == nil {
				t.Fatalf("formal layout %q is missing", tc.layout)
			}
			md, err := schema.resolveMessage(rule.ElementLayout.ElementMessage)
			if err != nil {
				t.Fatal(err)
			}
			wire := mustHex(t, tc.wire)
			msg := dynamicpb.NewMessage(md)
			ctx := &evalContext{schema: schema, context: map[string]bool{}}
			consumed, err := schema.decodeLayout(rule, md, msg, wire, ctx)
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if consumed != len(wire) {
				t.Fatalf("decode consumed %d/%d octets", consumed, len(wire))
			}
			got, err := schema.encodeLayout(rule, md, msg, ctx)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			if !bytes.Equal(got, wire) {
				t.Fatalf("round trip got % X, want % X", got, wire)
			}
		})
	}
}

func TestPlacementProtocolDescriptionPayloadInformationListRoundTrip(t *testing.T) {
	path := os.Getenv("NAS_PLACEMENT_DESCRIPTOR")
	if path == "" {
		t.Skip("NAS_PLACEMENT_DESCRIPTOR is not set")
	}
	t.Setenv("NAS_CODEC_FULL_DESCRIPTOR", path)
	t.Setenv("CA_NAS_DESCRIPTOR", path)
	schema := loadExternalFullDescriptor(t)
	rule := schema.rules["R-PROTOCOL-DESCRIPTION-ENTRY-LAYOUT"]
	if rule == nil || rule.ElementLayout == nil {
		t.Fatal("formal Protocol Description Entry layout is missing")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.ProtocolDescriptionEntry")
	if err != nil {
		t.Fatal(err)
	}
	plan, ok := schema.placementPlan(md, "R-PROTOCOL-DESCRIPTION-PAYLOAD-INFORMATION-LIST-PLACEMENT")
	if !ok {
		t.Fatal("formal RTP payload information Placement plan is missing")
	}
	if !schema.placementCoveredBySequentialLayout(plan) {
		t.Fatal("RTP payload information Placement is not recognized as covered by its conditional Element Layout")
	}

	build := func(headerExtension bool) protoreflect.Message {
		source := dynamicpb.NewMessage(md)
		flagsField := md.Fields().ByName("flags")
		flags := dynamicpb.NewMessage(flagsField.Message())
		flags.Set(flags.Descriptor().Fields().ByName("rtp_payload_information_list_presence_indicator"), protoreflect.ValueOfBool(true))
		flags.Set(flags.Descriptor().Fields().ByName("rtp_header_extension_information_presence_indicator"), protoreflect.ValueOfBool(headerExtension))
		flags.Set(flags.Descriptor().Fields().ByName("transport_protocol"), protoreflect.ValueOfEnum(1))
		source.Set(flagsField, protoreflect.ValueOfMessage(flags))

		if headerExtension {
			extensionField := md.Fields().ByName("rtp_header_extension_information")
			extension := dynamicpb.NewMessage(extensionField.Message())
			extension.Set(extension.Descriptor().Fields().ByName("rtp_header_extension_type"), protoreflect.ValueOfEnum(1))
			extension.Set(extension.Descriptor().Fields().ByName("rtp_header_extension_id"), protoreflect.ValueOfUint32(2))
			source.Set(extensionField, protoreflect.ValueOfMessage(extension))
		}

		listField := md.Fields().ByName("rtp_payload_information_list")
		list := dynamicpb.NewMessage(listField.Message())
		entryField := list.Descriptor().Fields().ByName("rtp_payload_information")
		entry := dynamicpb.NewMessage(entryField.Message())
		entry.Set(entry.Descriptor().Fields().ByName("rtp_payload_format"), protoreflect.ValueOfEnum(1))
		typeField := entry.Descriptor().Fields().ByName("rtp_payload_types")
		payloadType := dynamicpb.NewMessage(typeField.Message())
		payloadType.Set(payloadType.Descriptor().Fields().ByName("rtp_payload_type"), protoreflect.ValueOfUint32(96))
		entry.Mutable(typeField).List().Append(protoreflect.ValueOfMessage(payloadType))
		list.Mutable(entryField).List().Append(protoreflect.ValueOfMessage(entry))
		source.Set(listField, protoreflect.ValueOfMessage(list))
		source.Set(md.Fields().ByName("qos_rule_identifier"), protoreflect.ValueOfUint32(1))
		return source
	}

	for _, tc := range []struct {
		name      string
		extension bool
		wire      string
	}{
		{name: "payload list follows flags when header extension is absent", wire: "000701210003010160"},
		{name: "payload list follows header extension when present", extension: true, wire: "0009013101020003010160"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := build(tc.extension)
			ctx := &evalContext{schema: schema, context: map[string]bool{}}
			want := mustHex(t, tc.wire)
			encoded, err := schema.encodeLayout(rule, md, source, ctx)
			if err != nil {
				t.Fatalf("encode Protocol Description Entry: %v", err)
			}
			if !bytes.Equal(encoded, want) {
				t.Fatalf("encoded entry = % X, want % X", encoded, want)
			}
			decoded := dynamicpb.NewMessage(md)
			consumed, err := schema.decodeLayout(rule, md, decoded, want, ctx)
			if err != nil {
				t.Fatalf("decode Protocol Description Entry: %v", err)
			}
			if consumed != len(want) {
				t.Fatalf("decoded %d/%d octets", consumed, len(want))
			}
			reencoded, err := schema.encodeLayout(rule, md, decoded, ctx)
			if err != nil {
				t.Fatalf("re-encode Protocol Description Entry: %v", err)
			}
			if !bytes.Equal(reencoded, want) {
				t.Fatalf("re-encoded entry = % X, want % X", reencoded, want)
			}
		})
	}
}

func TestPlacementPduAddressFixedWidthLinkLocalTrailer(t *testing.T) {
	path := os.Getenv("NAS_PLACEMENT_DESCRIPTOR")
	if path == "" {
		t.Skip("NAS_PLACEMENT_DESCRIPTOR is not set")
	}
	t.Setenv("NAS_CODEC_FULL_DESCRIPTOR", path)
	t.Setenv("CA_NAS_DESCRIPTOR", path)
	schema := loadExternalFullDescriptor(t)
	md, err := schema.resolveMessage("ca.protocol.nas.v1.PduAddress")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := schema.placementPlan(md, "R-PDU-ADDRESS-SMF-LINK-LOCAL-PLACEMENT"); !ok {
		t.Fatal("formal PDU address link-local Placement plan is missing")
	}

	linkLocal := []byte{0xfe, 0x80, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1}
	newMessage := func() protoreflect.Message {
		msg := dynamicpb.NewMessage(md)
		msg.Set(md.Fields().ByName("si6lla"), protoreflect.ValueOfBool(true))
		msg.Set(md.Fields().ByName("pdu_session_type_value"), protoreflect.ValueOfEnum(2))
		variantField := md.Fields().ByName("pdu_address_ipv6")
		variant := dynamicpb.NewMessage(variantField.Message())
		variant.Set(variant.Descriptor().Fields().ByName("interface_identifier"),
			protoreflect.ValueOfBytes([]byte{0, 1, 2, 3, 4, 5, 6, 7}))
		msg.Set(variantField, protoreflect.ValueOfMessage(variant))
		return msg
	}
	ctx := &evalContext{schema: schema, direction: directionNetworkToMS, context: map[string]bool{}}
	encodedMessage := newMessage()
	encodedMessage.Set(md.Fields().ByName("smf_ipv6_link_local_address"), protoreflect.ValueOfBytes(linkLocal))
	encoder := &layoutEncoder{}
	if err := schema.encodePlacementAfterAnchor(md, "", "pdu_address_information", encodedMessage, ctx, encoder); err != nil {
		t.Fatalf("encode fixed-width PDU address trailer: %v", err)
	}
	if !bytes.Equal(encoder.data, linkLocal) {
		t.Fatalf("encoded link-local trailer = % X, want % X", encoder.data, linkLocal)
	}

	decodedMessage := newMessage()
	decoder := &layoutDecoder{data: linkLocal, limit: len(linkLocal)}
	if err := schema.decodePlacementAfterLayoutAnchor(md, "", "pdu_address_information", decodedMessage, decoder, ctx); err != nil {
		t.Fatalf("decode fixed-width PDU address trailer: %v", err)
	}
	if decoder.cursor != len(linkLocal) {
		t.Fatalf("decoded %d/%d link-local octets", decoder.cursor, len(linkLocal))
	}
	if got := decodedMessage.Get(md.Fields().ByName("smf_ipv6_link_local_address")).Bytes(); !bytes.Equal(got, linkLocal) {
		t.Fatalf("decoded link-local address = % X, want % X", got, linkLocal)
	}
}
