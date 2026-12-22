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
