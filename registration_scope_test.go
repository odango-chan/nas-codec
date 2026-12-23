package nascodec

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
)

// The formal descriptor binds these two requirements to Encode only.
// Receiving an incomplete request does not authorize inventing UE capabilities.
func TestRegistrationRequestCapabilityScope(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("external NAS descriptor unavailable")
	}
	for _, registration := range []byte{1, 2, 3} {
		for _, fields := range []struct {
			suffix  string
			missing string
			rule    string
		}{
			{"", "five_gmm_capability", "R-REGREQ-FIVE-GMM-CAPABILITY"},
			{"2e02f0f0", "five_gmm_capability", "R-REGREQ-FIVE-GMM-CAPABILITY"},
			{"100103", "ue_security_capability", "R-REGREQ-UE-SECURITY-CAPABILITY"},
			{"1001032e02f0f0", "", ""},
		} {
			t.Run(fmt.Sprintf("type_%d/ies_%s", registration, fields.suffix), func(t *testing.T) {
				wire := mustHex(t, "7e0041700007f401b000000091"+fields.suffix)
				wire[3] |= registration
				decoded, err := schema.Decode(wire, DecodeOptions{})
				if err != nil {
					t.Fatal(err)
				}
				got, err := schema.Encode(decoded.Message, EncodeOptions{})
				if registration == 3 || fields.missing == "" {
					if err != nil || !bytes.Equal(got, wire) {
						t.Fatalf("Encode = %x, %v; want %x", got, err, wire)
					}
					return
				}
				var detail *Error
				if got != nil || !errors.As(err, &detail) || detail.Code != ErrMissingMandatory ||
					detail.Field != fields.missing || detail.RuleID != fields.rule {
					t.Fatalf("Encode = %x, %v; want no wire and missing %s (%s)", got, err, fields.missing, fields.rule)
				}
			})
		}
	}
}
