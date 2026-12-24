package nascodec

import (
	"bytes"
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
