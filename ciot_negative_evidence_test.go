package nascodec

import "testing"

// TestCandidateDescriptorCiotNegativeEvidence records CiotSmallDataContainer
// decode failures that do not depend on the reserved DDX=3 decision. These are
// executable negative vectors, not a refinement proof.
func TestCandidateDescriptorCiotNegativeEvidence(t *testing.T) {
	schema := loadCandidateDescriptor(t)
	cases := []struct {
		name string
		wire string
		code ErrorCode
	}{
		{
			name: "truncated Ciot value",
			wire: "7e004f016f0305a1",
			code: ErrTruncated,
		},
		{
			name: "illegal data type 3",
			wire: "7e004f016f0260a1",
			code: ErrOneofSelection,
		},
		{
			name: "location additional-information length exceeds tail",
			wire: "7e004f016f03400501",
			code: ErrInvalidLength,
		},
		{
			name: "Ciot value below minimum 2 octets",
			wire: "7e004f016f0105",
			code: ErrInvalidLength,
		},
		{
			name: "SMS spare bits nonzero",
			wire: "7e004f016f0321a1b2",
			code: ErrValueRange,
		},
		{
			name: "location spare bits nonzero",
			wire: "7e004f016f0341a1b2",
			code: ErrValueRange,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := schema.Decode(mustHex(t, tc.wire), DecodeOptions{})
			if err == nil {
				t.Fatalf("decode %s unexpectedly succeeded", tc.wire)
			}
			if got := CodeOf(err); got != tc.code {
				t.Fatalf("decode %s code = %q, want %q (%v)", tc.wire, got, tc.code, err)
			}
		})
	}

	// The zero-length location additional-information boundary is valid and is
	// retained as a positive boundary check beside the negative vectors.
	decoded, err := schema.Decode(mustHex(t, "7e004f016f024000"), DecodeOptions{})
	if err != nil {
		t.Fatalf("decode zero-length location additional information: %v", err)
	}
	if decoded == nil || decoded.Message == nil {
		t.Fatal("zero-length location additional information decoded to nil message")
	}
}
