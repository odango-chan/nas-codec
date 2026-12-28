package nascodec

import (
	"bytes"
	"errors"
	"fmt"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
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

// A RegistrationRequest can carry two live FiveGsMobileIdentity instances.
// Each SuciIdentity.suci_imsi condition must read the FiveGsMobileIdentity that
// encloses that SuciIdentity, never the sibling additional_guti instance. This
// uses only the committed synthetic base vector plus dynamic ProtoBuf values;
// no external corpus bytes are added to the repository.
func TestRegistrationRequestSUCIMultipleActiveIdentityInstances(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("external NAS descriptor unavailable")
	}

	baseWire := mustHex(t, "7e0041730007f401b000000091")
	base, err := schema.Decode(baseWire, DecodeOptions{})
	if err != nil {
		t.Fatalf("Decode committed RegistrationRequest base vector: %v", err)
	}
	root := base.Message.ProtoReflect()
	identityField := p2f2RequireField(t, root.Descriptor(), "five_gs_mobile_identity")
	gutiField := p2f2RequireField(t, root.Descriptor(), "additional_guti")
	root.Set(identityField, protoreflect.ValueOfMessage(p2f2MobileIdentity(t, schema, "suci")))
	root.Set(gutiField, protoreflect.ValueOfMessage(p2f2MobileIdentity(t, schema, "guti")))

	// Both fields of the same descriptor type are present in one
	// RegistrationRequest. The SUCI branch's condition is the regression.
	wire, err := schema.Encode(base.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("Encode RegistrationRequest with simultaneous SUCI and GUTI identities: %v", err)
	}
	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("Decode RegistrationRequest with simultaneous SUCI and GUTI identities: %v", err)
	}
	encodedAgain, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("re-Encode decoded RegistrationRequest: %v", err)
	}
	if !bytes.Equal(encodedAgain, wire) {
		t.Fatalf("re-Encode = %x, want %x", encodedAgain, wire)
	}
	if !proto.Equal(base.Message, decoded.Message) {
		t.Fatal("ProtoBuf semantic equality differs after Decode/Encode/Decode")
	}
}
