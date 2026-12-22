package nascodec

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// TestPhase2D3AFormalMessageFieldLayouts executes the newly reachable formal
// element layouts directly. These are Layout Capable results, not yet public
// wire round trips: the enclosing formal messages still need capabilities
// outside Phase 2-D.3-A to become wire-reachable.
func TestPhase2D3AFormalMessageFieldLayouts(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}

	t.Run("PagingRestriction masks message field", func(t *testing.T) {
		rule, ok := schema.Rule("R-5GMM-PAGING-RESTRICTION-LAYOUT")
		if !ok || rule.ElementLayout == nil {
			t.Fatal("formal PagingRestriction layout rule is missing")
		}
		md, err := schema.resolveMessage("ca.protocol.nas.v1.PagingRestriction")
		if err != nil {
			t.Fatal(err)
		}
		msg := dynamicpb.NewMessage(md)
		p2d2bSetEnum(t, msg, "paging_restriction_type", 3)
		masks := msg.Mutable(md.Fields().ByName("pdu_session_masks")).Message()
		p2d2bSetBool(t, masks, "psi_1", true)
		p2d2bSetBool(t, masks, "psi_15", true)
		wire, err := schema.encodeLayout(rule, md, msg, ctx)
		if err != nil {
			t.Fatalf("encodeLayout: %v", err)
		}
		want := mustHex(t, "030280")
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
		gotMasks := decoded.Get(md.Fields().ByName("pdu_session_masks")).Message()
		if !gotMasks.Get(gotMasks.Descriptor().Fields().ByName("psi_1")).Bool() ||
			!gotMasks.Get(gotMasks.Descriptor().Fields().ByName("psi_15")).Bool() {
			t.Error("decoded PagingRestriction masks lost the set bits")
		}
	})

	t.Run("PagingRestriction without masks", func(t *testing.T) {
		rule, _ := schema.Rule("R-5GMM-PAGING-RESTRICTION-LAYOUT")
		md, _ := schema.resolveMessage("ca.protocol.nas.v1.PagingRestriction")
		msg := dynamicpb.NewMessage(md)
		p2d2bSetEnum(t, msg, "paging_restriction_type", 1)
		wire, err := schema.encodeLayout(rule, md, msg, ctx)
		if err != nil {
			t.Fatalf("encodeLayout: %v", err)
		}
		if want := mustHex(t, "01"); !bytes.Equal(wire, want) {
			t.Fatalf("layout bytes = %x, want %x", wire, want)
		}
		decoded := dynamicpb.NewMessage(md)
		consumed, err := schema.decodeLayout(rule, md, decoded, mustHex(t, "01"), ctx)
		if err != nil {
			t.Fatalf("decodeLayout: %v", err)
		}
		if consumed != 1 {
			t.Fatalf("decodeLayout consumed %d, want 1", consumed)
		}
		if decoded.Has(md.Fields().ByName("pdu_session_masks")) {
			t.Error("masks are present although the PagingRestriction type excludes them")
		}
	})

	t.Run("SOR location validity nested TAC list", func(t *testing.T) {
		rule, ok := schema.Rule("R-5GMM-SOR-LOCATION-VALIDITY-LAYOUT")
		if !ok || rule.ElementLayout == nil {
			t.Fatal("formal SOR location validity layout rule is missing")
		}
		md, err := schema.resolveMessage("ca.protocol.nas.v1.SorLocationValidityInformation")
		if err != nil {
			t.Fatal(err)
		}
		msg := dynamicpb.NewMessage(md)
		p2d2bSetBool(t, msg, "taci", true)
		tacList := msg.Mutable(md.Fields().ByName("tac_list")).Message()
		tacs := tacList.Mutable(tacList.Descriptor().Fields().ByName("tacs")).List()
		tacMsg := dynamicpb.NewMessage(tacList.Descriptor().Fields().ByName("tacs").Message())
		p2d2bSetUint(t, tacMsg, "tac", 0x010203)
		tacs.Append(protoreflect.ValueOfMessage(tacMsg))
		wire, err := schema.encodeLayout(rule, md, msg, ctx)
		if err != nil {
			t.Fatalf("encodeLayout: %v", err)
		}
		want := mustHex(t, "0101010203")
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
		gotList := decoded.Get(md.Fields().ByName("tac_list")).Message()
		gotTacs := gotList.Get(gotList.Descriptor().Fields().ByName("tacs")).List()
		if gotTacs.Len() != 1 {
			t.Fatalf("decoded tacs = %d, want 1", gotTacs.Len())
		}
		if got := gotTacs.Get(0).Message().Get(gotTacs.Get(0).Message().Descriptor().Fields().ByName("tac")).Uint(); got != 0x010203 {
			t.Errorf("decoded tac = 0x%x, want 0x010203", got)
		}
	})
}

// TestPhase2D3AFormalPayloadContainerEventNotification verifies the public
// Encode/Decode wire path that Phase 2-D.3-A unlocks: the event-notification
// conditional block of PayloadContainer contains a message-typed FIELD step.
func TestPhase2D3AFormalPayloadContainerEventNotification(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}

	_, msg := p2d2bFormalMessage(t, schema, "ca.protocol.nas.v1.DlNasTransport")
	containerType := p2d2bFormalChild(t, msg, "payload_container_type")
	p2d2bSetEnum(t, containerType, "payload_container_type_value", 10)
	container := p2d2bFormalChild(t, msg, "payload_container")
	event := p2d2bFormalChild(t, container, "event_notification")
	indicatorDesc := event.Descriptor().Fields().ByName("indicators")
	indicators := event.Mutable(indicatorDesc).List()
	makeIndicator := func(length uint32, value []byte) protoreflect.Message {
		indicator := dynamicpb.NewMessage(indicatorDesc.Message())
		p2d2bSetUint(t, indicator, "length_of_event_notification_indicator", length)
		p2d2bSetBytes(t, indicator, "indicator_value", value)
		return indicator
	}
	indicators.Append(protoreflect.ValueOfMessage(makeIndicator(1, []byte{0xAA})))
	indicators.Append(protoreflect.ValueOfMessage(makeIndicator(2, []byte{0xBB, 0xCC})))
	// The DlNasTransport back-off timer value is conditionally required for
	// payload container types other than MULTIPLE_PAYLOADS.
	backoff := p2d2bFormalChild(t, msg, "back_off_timer_value")
	p2d2bSetBytes(t, backoff, "value", []byte{0x00})
	ctx := map[string]bool{"payload_container_contains_uplink_payload_not_forwarded": false}

	wire, err := schema.Encode(msg.Interface(), EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	want := mustHex(t, "7e00680a0008020001aa0002bbcc370100")
	if !bytes.Equal(wire, want) {
		t.Fatalf("Encode wire = %x, want %x", wire, want)
	}
	decoded, err := schema.Decode(wire, DecodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	gotContainer := p2d2bFormalChild(t, decoded.Message.ProtoReflect(), "payload_container")
	gotEvent := p2d2bFormalChild(t, gotContainer, "event_notification")
	gotIndicators := gotEvent.Get(indicatorDesc).List()
	if gotIndicators.Len() != 2 {
		t.Fatalf("decoded event notification indicators = %d, want 2", gotIndicators.Len())
	}
	if got := gotIndicators.Get(0).Message().Get(gotIndicators.Get(0).Message().Descriptor().Fields().ByName("indicator_value")).Bytes(); !bytes.Equal(got, []byte{0xAA}) {
		t.Errorf("first indicator value = %x, want aa", got)
	}
	if got := gotIndicators.Get(1).Message().Get(gotIndicators.Get(1).Message().Descriptor().Fields().ByName("indicator_value")).Bytes(); !bytes.Equal(got, []byte{0xBB, 0xCC}) {
		t.Errorf("second indicator value = %x, want bbcc", got)
	}
	again, err := schema.Encode(decoded.Message, EncodeOptions{Context: ctx})
	if err != nil {
		t.Fatalf("re-Encode: %v", err)
	}
	if !bytes.Equal(again, want) {
		t.Fatalf("Decode->Encode wire = %x, want %x", again, want)
	}
}
