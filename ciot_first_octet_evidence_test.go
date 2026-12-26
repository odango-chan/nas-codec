package nascodec

import "testing"

// TestCandidateDescriptorCiotFirstOctetEvidence exhausts all 256 possible
// Ciot first octets with a one-octet tail. The reserved DDX=3 octets are left
// out because their classification is still open in #127 / ca-schemas #57.
// This is executable first-octet evidence, not a formal model theorem.
func TestCandidateDescriptorCiotFirstOctetEvidence(t *testing.T) {
	schema := loadCandidateDescriptor(t)
	for first := 0; first < 256; first++ {
		if (first >= 24 && first <= 31) || first == 88 {
			continue // reserved DDX=3: unresolved #127 / ca-schemas #57
		}
		wire := []byte{0x7e, 0x00, 0x4f, 0x01, 0x6f, 0x02, byte(first), 0x00}
		decoded, err := schema.Decode(wire, DecodeOptions{})
		wantSuccess := (first <= 23) || first == 32 || first == 64 || first == 72 || first == 80
		if wantSuccess {
			if err != nil {
				t.Fatalf("first=0x%02x unexpectedly failed: %v", first, err)
			}
			if decoded == nil || decoded.Message == nil {
				t.Fatalf("first=0x%02x decoded nil message", first)
			}
			continue
		}
		if err == nil {
			t.Fatalf("first=0x%02x unexpectedly succeeded", first)
		}
		var wantCode ErrorCode
		switch {
		case first >= 33 && first <= 63:
			wantCode = ErrValueRange
		case first >= 65 && first <= 95:
			wantCode = ErrValueRange
		default:
			wantCode = ErrOneofSelection
		}
		if got := CodeOf(err); got != wantCode {
			t.Fatalf("first=0x%02x code=%q, want %q (%v)", first, got, wantCode, err)
		}
	}
}
