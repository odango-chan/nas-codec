package nascodec

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/types/dynamicpb"
)

// TestPhase2D3BFormalBytesLayouts executes the formally reachable layouts that
// the octet-aligned bytes FIELD support unlocks. These are Layout Capable
// results; their enclosing formal messages still need unrelated capabilities to
// become public wire round trips.
func TestPhase2D3BFormalBytesLayouts(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}

	t.Run("EthernetConnectionInformation with VLAN tag", func(t *testing.T) {
		rule, ok := schema.Rule("R-ETHERNET-CONNECTION-INFORMATION-LAYOUT")
		if !ok || rule.ElementLayout == nil {
			t.Fatal("formal Ethernet connection layout is missing")
		}
		md, err := schema.resolveMessage("ca.protocol.nas.v1.EthernetConnectionInformation")
		if err != nil {
			t.Fatal(err)
		}
		msg := dynamicpb.NewMessage(md)
		p2d2bSetBool(t, msg, "vlan_tag_id_present", true)
		p2d2bSetBytes(t, msg, "mac_address", []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06})
		p2d2bSetUint(t, msg, "vlan_tag_id", 0x1234)
		wire, err := schema.encodeLayout(rule, md, msg, ctx)
		if err != nil {
			t.Fatalf("encodeLayout: %v", err)
		}
		want := mustHex(t, "010102030405061234")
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
		if got := decoded.Get(md.Fields().ByName("mac_address")).Bytes(); !bytes.Equal(got, []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}) {
			t.Errorf("mac_address = %x, want 010203040506", got)
		}
		if got := decoded.Get(md.Fields().ByName("vlan_tag_id")).Uint(); got != 0x1234 {
			t.Errorf("vlan_tag_id = 0x%x, want 0x1234", got)
		}
	})

	t.Run("EthernetConnectionInformation without VLAN tag", func(t *testing.T) {
		rule, _ := schema.Rule("R-ETHERNET-CONNECTION-INFORMATION-LAYOUT")
		md, _ := schema.resolveMessage("ca.protocol.nas.v1.EthernetConnectionInformation")
		msg := dynamicpb.NewMessage(md)
		p2d2bSetBool(t, msg, "vlan_tag_id_present", false)
		p2d2bSetBytes(t, msg, "mac_address", []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06})
		wire, err := schema.encodeLayout(rule, md, msg, ctx)
		if err != nil {
			t.Fatalf("encodeLayout: %v", err)
		}
		want := mustHex(t, "00010203040506")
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
		if decoded.Has(md.Fields().ByName("vlan_tag_id")) {
			t.Error("vlan_tag_id is present although vlan_tag_id_present is false")
		}
	})

	t.Run("MbsSecurityKeysSet with MTK", func(t *testing.T) {
		rule, ok := schema.Rule("R-MBS-SECURITY-KEYS-SET-LAYOUT")
		if !ok || rule.ElementLayout == nil {
			t.Fatal("formal MBS security keys layout is missing")
		}
		md, err := schema.resolveMessage("ca.protocol.nas.v1.MbsSecurityKeysSet")
		if err != nil {
			t.Fatal(err)
		}
		msg := dynamicpb.NewMessage(md)
		p2d2bSetBool(t, msg, "mtk_indication", true)
		p2d2bSetBytes(t, msg, "key_domain_id", []byte{0xAA, 0xBB, 0xCC})
		p2d2bSetBytes(t, msg, "msk_id", []byte{0x11, 0x22, 0x33, 0x44})
		p2d2bSetBytes(t, msg, "msk", []byte{0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17, 0x18, 0x19, 0x1A, 0x1B, 0x1C, 0x1D, 0x1E, 0x1F})
		p2d2bSetBytes(t, msg, "mtk_id", []byte{0x55, 0x66})
		p2d2bSetBytes(t, msg, "encrypted_mtk", []byte{0x20, 0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27, 0x28, 0x29, 0x2A, 0x2B, 0x2C, 0x2D, 0x2E, 0x2F})
		wire, err := schema.encodeLayout(rule, md, msg, ctx)
		if err != nil {
			t.Fatalf("encodeLayout: %v", err)
		}
		want := mustHex(t, "01aabbcc11223344101112131415161718191a1b1c1d1e1f5566202122232425262728292a2b2c2d2e2f")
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
		if got := decoded.Get(md.Fields().ByName("msk")).Bytes(); !bytes.Equal(got, msg.Get(md.Fields().ByName("msk")).Bytes()) {
			t.Errorf("decoded msk differs from input")
		}
		if got := decoded.Get(md.Fields().ByName("encrypted_mtk")).Bytes(); !bytes.Equal(got, msg.Get(md.Fields().ByName("encrypted_mtk")).Bytes()) {
			t.Errorf("decoded encrypted_mtk differs from input")
		}
	})

	t.Run("MbsSecurityKeysSet without MTK", func(t *testing.T) {
		rule, _ := schema.Rule("R-MBS-SECURITY-KEYS-SET-LAYOUT")
		md, _ := schema.resolveMessage("ca.protocol.nas.v1.MbsSecurityKeysSet")
		msg := dynamicpb.NewMessage(md)
		p2d2bSetBool(t, msg, "mtk_indication", false)
		p2d2bSetBytes(t, msg, "key_domain_id", []byte{0xAA, 0xBB, 0xCC})
		p2d2bSetBytes(t, msg, "msk_id", []byte{0x11, 0x22, 0x33, 0x44})
		p2d2bSetBytes(t, msg, "msk", []byte{0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17, 0x18, 0x19, 0x1A, 0x1B, 0x1C, 0x1D, 0x1E, 0x1F})
		wire, err := schema.encodeLayout(rule, md, msg, ctx)
		if err != nil {
			t.Fatalf("encodeLayout: %v", err)
		}
		want := mustHex(t, "00aabbcc11223344101112131415161718191a1b1c1d1e1f")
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
		if decoded.Has(md.Fields().ByName("mtk_id")) || decoded.Has(md.Fields().ByName("encrypted_mtk")) {
			t.Error("MTK fields are present although mtk_indication is false")
		}
	})
}
