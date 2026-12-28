package nascodec

import (
	"bytes"
	"testing"
)

// TestCandidateDescriptorSemanticOnlySuggestedInterfaceIdentifier confirms
// that the candidate Descriptor retains the W-AGF/FN-RG applicability rule as
// semantic-only metadata. The generic Codec must preserve the optional IE
// without inventing sender context or enforcing that procedure condition.
func TestCandidateDescriptorSemanticOnlySuggestedInterfaceIdentifier(t *testing.T) {
	schema := loadCandidateDescriptor(t)
	base := mustHex(t, "2e0101c1ffff")
	withSuggestedIdentifier := mustHex(t, "2e0101c1ffff2909020001020304050607")

	for _, wire := range [][]byte{base, withSuggestedIdentifier} {
		decoded, err := schema.Decode(wire, DecodeOptions{})
		if err != nil {
			t.Fatalf("Decode without caller-owned W-AGF context: %v", err)
		}
		encoded, err := schema.Encode(decoded.Message, EncodeOptions{})
		if err != nil {
			t.Fatalf("Encode semantic-only optional field without caller context: %v", err)
		}
		if !bytes.Equal(encoded, wire) {
			t.Fatalf("Encode = %x; want original wire %x", encoded, wire)
		}
	}
}
