package nascodec

import (
	"bytes"
	"errors"
	"os"
	"testing"
)

// loadCandidateDescriptor loads the exact ca-schemas PR #52 descriptor snapshot.
// It is deliberately separate from NAS_CODEC_FULL_DESCRIPTOR (historical) and
// NAS_MAIN_BASE_DESCRIPTOR (main-base), because the condition-rule candidate
// must be tested against the schema snapshot from which its rules were audited.
func loadCandidateDescriptor(t *testing.T) *Schema {
	t.Helper()
	path := os.Getenv("NAS_CODEC_CANDIDATE_DESCRIPTOR")
	if path == "" {
		t.Skip("NAS_CODEC_CANDIDATE_DESCRIPTOR is not set; PR #52 schema snapshot is external")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read candidate NAS descriptor: %v", err)
	}
	schema, err := Load(raw)
	if err != nil {
		t.Fatalf("Load candidate NAS descriptor: %v", err)
	}
	return schema
}

// TestCandidateDescriptorRegistrationCapabilityEncodeScope checks the two
// executable, encode-only, sufficient-only capability rules in ca-schemas
// PR #52 head be93b0e. Decode must preserve optional IE presence without
// enforcing a UE sender obligation; Encode must require both capability IEs
// for non-periodic registration updates, while periodic updates are exempt.
// The exception does not prohibit carrying either IE.
func TestCandidateDescriptorRegistrationCapabilityEncodeScope(t *testing.T) {
	schema := loadCandidateDescriptor(t)
	cases := []struct {
		name   string
		suffix string
		want   string
	}{
		{name: "neither"},
		{name: "gmm_only", suffix: "100103", want: "R-REGREQ-UE-SECURITY-CAPABILITY"},
		{name: "security_only", suffix: "2e02f0f0", want: "R-REGREQ-FIVE-GMM-CAPABILITY"},
		{name: "both", suffix: "1001032e02f0f0"},
	}
	for _, registrationType := range []byte{1, 2, 3} {
		for _, tc := range cases {
			t.Run(string(rune('0'+registrationType))+"/"+tc.name, func(t *testing.T) {
				wire := mustHex(t, "7e0041700007f401b000000091"+tc.suffix)
				wire[3] |= registrationType

				decoded, err := schema.Decode(wire, DecodeOptions{})
				if err != nil {
					t.Fatalf("Decode must not enforce encode-only capability obligations: %v", err)
				}

				encoded, err := schema.Encode(decoded.Message, EncodeOptions{})
				if registrationType == 3 || tc.name == "both" {
					if err != nil {
						t.Fatalf("Encode = %x, %v; want success", encoded, err)
					}
					if !bytes.Equal(encoded, wire) {
						t.Fatalf("Encode = %x; want original wire %x", encoded, wire)
					}
					return
				}

				if !IsCode(err, ErrMissingMandatory) {
					t.Fatalf("Encode error = %v; want MISSING_MANDATORY for %s", err, tc.want)
				}
				var detail *Error
				if !errors.As(err, &detail) {
					t.Fatalf("Encode error is not a structured Codec error: %v", err)
				}
				wantRule := tc.want
				if wantRule == "" {
					wantRule = "R-REGREQ-FIVE-GMM-CAPABILITY"
				}
				if detail.RuleID != wantRule {
					t.Fatalf("missing rule = %q; want %q (error %v)", detail.RuleID, wantRule, err)
				}
			})
		}
	}
}
