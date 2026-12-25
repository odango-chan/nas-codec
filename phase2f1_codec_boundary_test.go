package nascodec

import (
	"bytes"
	"testing"
)

// Decode now owns the complete codec operation. Caller-supplied procedure or
// network-state flags must not be required merely to accept a complete wire
// message whose IE framing and boundaries are already known.
func TestPhase2F1DecodeDoesNotRequireBusinessContextForFieldPresence(t *testing.T) {
	schema := loadFixture(t)
	wire := mustHex(t, alphaFullWire)
	contexts := []map[string]bool{
		nil,
		alphaFullContext,
		alphaNoFeatureContext,
	}
	for i, context := range contexts {
		decoded, err := schema.Decode(wire, DecodeOptions{Context: context})
		if err != nil {
			t.Fatalf("Decode with context case %d: %v", i, err)
		}
		if decoded == nil || decoded.Message == nil {
			t.Fatalf("Decode with context case %d returned no message", i)
		}
		encoded, err := schema.Encode(decoded.Message, EncodeOptions{Context: context})
		if err != nil {
			t.Fatalf("Encode with context case %d: %v", i, err)
		}
		if !bytes.Equal(encoded, wire) {
			t.Fatalf("Encode with context case %d = %x, want original %x", i, encoded, wire)
		}
	}
}

// A context decision that selects a conditional wire-layout block remains a
// structural dependency. Decode must fail closed rather than guess its boundary.
func TestPhase2F1ConditionalBlockNeedsContextDuringDecode(t *testing.T) {
	schema := loadPhase2D2BFixture(t)
	wire := mustHex(t, "7d0000c17102a155")
	context := map[string]bool{"p2d2b_single": true}

	if _, err := schema.Decode(wire, DecodeOptions{}); !IsCode(err, ErrMissingContext) {
		t.Fatalf("Decode without structural context = %v, want ErrMissingContext", err)
	}
	decoded, err := schema.Decode(wire, DecodeOptions{Context: context})
	if err != nil {
		t.Fatalf("Decode with structural context: %v", err)
	}
	if _, err := schema.Encode(decoded.Message, EncodeOptions{Context: context}); err != nil {
		t.Fatalf("Encode with structural context: %v", err)
	}
}

// Structural failures keep their original error codes and first-error priority.
func TestPhase2F1StructuralErrorsPreserved(t *testing.T) {
	schema := loadFixture(t)
	cases := []struct {
		name string
		wire []byte
		code ErrorCode
	}{
		{"empty", nil, ErrTruncated},
		{"truncated header", []byte{0x7e, 0x06, 0x01}, ErrTruncated},
		{"unknown epd", []byte{0x01, 0x06, 0x01, 0xe1}, ErrUnknownEPD},
		{"unknown message type", []byte{0x7e, 0x06, 0x01, 0xff}, ErrUnknownMessageType},
		{"invalid minimum length", mustHex(t, "7e0601e121012a"), ErrInvalidLength},
		{"length beyond input", mustHex(t, "7e0601e121052a"), ErrTruncated},
		{"unknown comprehension-required iei", mustHex(t, "7e0601e10f"), ErrUnknownIEI},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := schema.Decode(tc.wire, DecodeOptions{})
			if !IsCode(err, tc.code) {
				t.Fatalf("Decode = %v, want %s", err, tc.code)
			}
		})
	}
}

// The internal message-scope walk remains active inside Encode. It must still
// reject a field-local condition that contradicts the current message tree.
func TestPhase2F1EncodeRetainsMessageLocalConditionChecks(t *testing.T) {
	schema := loadPhase2D3AFixture(t)
	context := map[string]bool{"p2d3a_gate": true}
	wire := mustHex(t, "7c0000c171150102aabb1020010211220200030301330140040002")
	decoded, err := schema.Decode(wire, DecodeOptions{Context: context})
	if err != nil {
		t.Fatalf("Decode valid nested message: %v", err)
	}
	root := p2d2bIE(t, decoded.Message.ProtoReflect(), "root_ie")
	p2d2bSetUint(t, root, "mode", 0)
	_, err = schema.Encode(decoded.Message, EncodeOptions{Context: context})
	p2d2bRequireCode(t, err, ErrConditionViolation, "R-P2D3A-PARENT-GATE", "extra",
		"nascodec.test.p2d3a.v1.P2D3AGatedChild")
}
