package nascodec

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// TestPhase2D3FFormalIpv4v6ConnectionLayout exercises the combined IPv4v6
// connection layout. Its IPv6 address/prefix one-of is non-terminal and the
// prefix member is a fixed 17-octet value-plan message.
func TestPhase2D3FFormalIpv4v6ConnectionLayout(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	rule, ok := schema.Rule("R-IPV4V6-CONNECTION-INFORMATION-LAYOUT")
	if !ok || rule.ElementLayout == nil {
		t.Fatal("formal IPv4v6 connection layout is missing")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.Ipv4v6ConnectionInformation")
	if err != nil {
		t.Fatal(err)
	}
	prefixMD, err := schema.resolveMessage("ca.protocol.nas.v1.Ipv6AddressAndPrefix")
	if err != nil {
		t.Fatal(err)
	}
	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
	ipv4 := []byte{0x0A, 0x00, 0x00, 0x01}
	ipv4Hex := "0a000001"
	ipv6 := []byte{0x20, 0x01, 0x0d, 0xb8, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1}
	ipv6Hex := "20010db8000000000000000000000001"
	tests := []struct {
		name            string
		ipv4Presence    int32
		ipv4PortPresent bool
		ipv6Presence    int32
		ipv6PortPresent bool
		ipv6Prefix      bool
		prefixLength    uint32
		ipv4Ranges      [][2]uint32
		ipv6Ranges      [][2]uint32
		want            string
	}{
		{
			name:            "IPv4 address and IPv6 address",
			ipv4Presence:    1,
			ipv4PortPresent: false,
			ipv6Presence:    1,
			ipv6PortPresent: false,
			ipv6Prefix:      false,
			want:            "09" + ipv4Hex + ipv6Hex,
		},
		{
			name:            "IPv4 address and IPv6 prefix length zero",
			ipv4Presence:    1,
			ipv4PortPresent: false,
			ipv6Presence:    2,
			ipv6PortPresent: false,
			ipv6Prefix:      true,
			prefixLength:    0,
			want:            "11" + ipv4Hex + ipv6Hex + "00",
		},
		{
			name:            "IPv4 address and IPv6 prefix with both port ranges",
			ipv4Presence:    1,
			ipv4PortPresent: true,
			ipv6Presence:    2,
			ipv6PortPresent: true,
			ipv6Prefix:      true,
			prefixLength:    64,
			ipv4Ranges:      [][2]uint32{{0x0102, 0x0304}},
			ipv6Ranges:      [][2]uint32{{0x0506, 0x0708}},
			want:            "35" + ipv4Hex + "01" + "0102" + "0304" + ipv6Hex + "40" + "01" + "0506" + "0708",
		},
		{
			name:            "IPv4 address absent and IPv6 address present",
			ipv4Presence:    2,
			ipv4PortPresent: false,
			ipv6Presence:    1,
			ipv6PortPresent: false,
			ipv6Prefix:      false,
			want:            "0a" + ipv6Hex,
		},
		{
			name:            "IPv4 address with two port ranges and IPv6 absent",
			ipv4Presence:    1,
			ipv4PortPresent: true,
			ipv6Presence:    0,
			ipv6PortPresent: false,
			ipv6Prefix:      false,
			ipv4Ranges:      [][2]uint32{{0x0102, 0x0304}, {0x0506, 0x0708}},
			want:            "05" + ipv4Hex + "02" + "0102" + "0304" + "0506" + "0708",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			msg := dynamicpb.NewMessage(md)
			p2d2bSetEnum(t, msg, "ipv4_address_presence", tc.ipv4Presence)
			p2d2bSetBool(t, msg, "ipv4_port_range_present", tc.ipv4PortPresent)
			p2d2bSetEnum(t, msg, "ipv6_address_or_prefix_presence", tc.ipv6Presence)
			p2d2bSetBool(t, msg, "ipv6_port_range_present", tc.ipv6PortPresent)
			if tc.ipv4Presence == 1 {
				p2d2bSetBytes(t, msg, "ipv4_address", ipv4)
			}
			if tc.ipv6Presence != 0 {
				if tc.ipv6Prefix {
					prefix := dynamicpb.NewMessage(prefixMD)
					p2d2bSetBytes(t, prefix, "ipv6_address", ipv6)
					p2d2bSetUint(t, prefix, "prefix_length", tc.prefixLength)
					msg.Set(md.Fields().ByName("ipv6_prefix"), protoreflect.ValueOfMessage(prefix))
				} else {
					msg.Set(md.Fields().ByName("ipv6_address"), protoreflect.ValueOfBytes(append([]byte(nil), ipv6...)))
				}
			}
			if tc.ipv4PortPresent {
				p2d2bSetUint(t, msg, "number_of_ipv4_port_ranges", 0x7F)
				list := msg.Mutable(md.Fields().ByName("ipv4_port_ranges")).List()
				for _, r := range tc.ipv4Ranges {
					elem := list.NewElement().Message()
					p2d2bSetUint(t, elem, "port_range_low_limit", r[0])
					p2d2bSetUint(t, elem, "port_range_high_limit", r[1])
					list.Append(protoreflect.ValueOfMessage(elem))
				}
			}
			if tc.ipv6PortPresent {
				p2d2bSetUint(t, msg, "number_of_ipv6_port_ranges", 0x7F)
				list := msg.Mutable(md.Fields().ByName("ipv6_port_ranges")).List()
				for _, r := range tc.ipv6Ranges {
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
			if got := decoded.Get(md.Fields().ByName("ipv4_address_presence")).Enum(); got != protoreflect.EnumNumber(tc.ipv4Presence) {
				t.Errorf("ipv4_address_presence = %v, want %v", got, tc.ipv4Presence)
			}
			if got := decoded.Get(md.Fields().ByName("ipv6_address_or_prefix_presence")).Enum(); got != protoreflect.EnumNumber(tc.ipv6Presence) {
				t.Errorf("ipv6_address_or_prefix_presence = %v, want %v", got, tc.ipv6Presence)
			}
			if tc.ipv4Presence == 1 {
				if got := decoded.Get(md.Fields().ByName("ipv4_address")).Bytes(); !bytes.Equal(got, ipv4) {
					t.Errorf("ipv4_address = %x, want %x", got, ipv4)
				}
			} else if decoded.Has(md.Fields().ByName("ipv4_address")) {
				t.Error("ipv4_address is present although IPv4 address presence is not included")
			}
			if tc.ipv6Presence == 0 {
				if decoded.WhichOneof(md.Oneofs().ByName("ipv6_address_or_prefix")) != nil {
					t.Error("IPv6 address/prefix oneof is selected although IPv6 presence is zero")
				}
			} else {
				selected := decoded.WhichOneof(md.Oneofs().ByName("ipv6_address_or_prefix"))
				wantMember := "ipv6_address"
				if tc.ipv6Prefix {
					wantMember = "ipv6_prefix"
				}
				if selected == nil || string(selected.Name()) != wantMember {
					t.Fatalf("ipv6_address_or_prefix selected %v, want %s", selected, wantMember)
				}
				if tc.ipv6Prefix {
					prefixDec := decoded.Get(md.Fields().ByName("ipv6_prefix")).Message()
					if got := prefixDec.Get(prefixMD.Fields().ByName("ipv6_address")).Bytes(); !bytes.Equal(got, ipv6) {
						t.Errorf("decoded IPv6 prefix address = %x, want %x", got, ipv6)
					}
					if got := prefixDec.Get(prefixMD.Fields().ByName("prefix_length")).Uint(); got != uint64(tc.prefixLength) {
						t.Errorf("decoded IPv6 prefix length = %d, want %d", got, tc.prefixLength)
					}
				} else if got := decoded.Get(md.Fields().ByName("ipv6_address")).Bytes(); !bytes.Equal(got, ipv6) {
					t.Errorf("ipv6_address = %x, want %x", got, ipv6)
				}
			}
			if tc.ipv4PortPresent {
				if got := decoded.Get(md.Fields().ByName("number_of_ipv4_port_ranges")).Uint(); got != uint64(len(tc.ipv4Ranges)) {
					t.Errorf("decoded IPv4 port count = %d, want %d", got, len(tc.ipv4Ranges))
				}
				list := decoded.Get(md.Fields().ByName("ipv4_port_ranges")).List()
				if list.Len() != len(tc.ipv4Ranges) {
					t.Fatalf("decoded IPv4 port ranges = %d, want %d", list.Len(), len(tc.ipv4Ranges))
				}
				for i, r := range tc.ipv4Ranges {
					elem := list.Get(i).Message()
					if got := elem.Get(elem.Descriptor().Fields().ByName("port_range_low_limit")).Uint(); got != uint64(r[0]) {
						t.Errorf("IPv4 range %d low = 0x%x, want 0x%x", i, got, r[0])
					}
				}
			} else if decoded.Get(md.Fields().ByName("ipv4_port_ranges")).List().Len() != 0 {
				t.Error("IPv4 port ranges are present although the IPv4 port range block is absent")
			}
			if tc.ipv6PortPresent {
				if got := decoded.Get(md.Fields().ByName("number_of_ipv6_port_ranges")).Uint(); got != uint64(len(tc.ipv6Ranges)) {
					t.Errorf("decoded IPv6 port count = %d, want %d", got, len(tc.ipv6Ranges))
				}
				list := decoded.Get(md.Fields().ByName("ipv6_port_ranges")).List()
				if list.Len() != len(tc.ipv6Ranges) {
					t.Fatalf("decoded IPv6 port ranges = %d, want %d", list.Len(), len(tc.ipv6Ranges))
				}
				for i, r := range tc.ipv6Ranges {
					elem := list.Get(i).Message()
					if got := elem.Get(elem.Descriptor().Fields().ByName("port_range_high_limit")).Uint(); got != uint64(r[1]) {
						t.Errorf("IPv6 range %d high = 0x%x, want 0x%x", i, got, r[1])
					}
				}
			} else if decoded.Get(md.Fields().ByName("ipv6_port_ranges")).List().Len() != 0 {
				t.Error("IPv6 port ranges are present although the IPv6 port range block is absent")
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
