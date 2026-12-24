package nascodec

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
)

// Capability inclusion is a procedure rule, not a wire-layout dependency.
// Preserve the actual optional IE presence; never synthesize UE capabilities.
func TestRegistrationRequestCapabilityScope(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("external NAS descriptor unavailable")
	}
	for _, registration := range []byte{1, 2, 3} {
		for _, suffix := range []string{"", "2e02f0f0", "100103", "1001032e02f0f0"} {
			t.Run(fmt.Sprintf("type_%d/ies_%s", registration, suffix), func(t *testing.T) {
				wire := mustHex(t, "7e0041700007f401b000000091"+suffix)
				wire[3] |= registration
				decoded, err := schema.Decode(wire, DecodeOptions{})
				if err != nil {
					t.Fatal(err)
				}
				got, err := schema.Encode(decoded.Message, EncodeOptions{})
				if err != nil || !bytes.Equal(got, wire) {
					t.Fatalf("Encode = %x, %v; want %x", got, err, wire)
				}
			})
		}
	}
}

func TestRegistrationRequestSecurityCapabilitySpareLength(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("external NAS descriptor unavailable")
	}
	base := mustHex(t, "7e0041710007f401b000000091")
	for size := 2; size <= 8; size++ {
		t.Run(fmt.Sprintf("value_octets_%d", size), func(t *testing.T) {
			wire := append(append([]byte(nil), base...), 0x2e, byte(size))
			wire = append(wire, make([]byte, size)...)
			wire[len(base)+2] = 0xa0
			wire[len(base)+3] = 0x20
			decoded, err := schema.Decode(wire, DecodeOptions{})
			if err != nil {
				t.Fatal(err)
			}
			msg := decoded.Message.ProtoReflect()
			capability := msg.Get(p2f2RequireField(t, msg.Descriptor(), "ue_security_capability")).Message()
			for octet := 5; octet <= 8; octet++ {
				fd := p2f2RequireField(t, capability.Descriptor(), fmt.Sprintf("spare_octet_%d", octet))
				if capability.Has(fd) != (octet <= size) || capability.Get(fd).Uint() != 0 {
					t.Fatalf("spare octet %d: presence=%v, value=%d", octet, capability.Has(fd), capability.Get(fd).Uint())
				}
			}
			got, err := schema.Encode(decoded.Message, EncodeOptions{})
			if err != nil || !bytes.Equal(got, wire) {
				t.Fatalf("Encode = %x, %v; want %x", got, err, wire)
			}
			if size >= 5 {
				bad := append([]byte(nil), wire...)
				bad[len(bad)-1] = 1
				_, err = schema.Decode(bad, DecodeOptions{})
				var detail *Error
				if !errors.As(err, &detail) || detail.Code != ErrValueRange {
					t.Fatalf("nonzero spare octet Decode = %v; want VALUE_RANGE", err)
				}
				p2d2bSetUint(t, capability, fmt.Sprintf("spare_octet_%d", size), 1)
				got, err = schema.Encode(decoded.Message, EncodeOptions{})
				if got != nil || !errors.As(err, &detail) || detail.Code != ErrValueRange {
					t.Fatalf("nonzero spare octet Encode = %x, %v; want VALUE_RANGE", got, err)
				}
			}
		})
	}
}
