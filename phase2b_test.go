package nascodec

import (
	"os"
	"testing"
)

// TestPhase2BFullDescriptorLoad exercises the real, untrimmed ca-schemas
// DescriptorSet when CA_NAS_DESCRIPTOR points at it. The test is skipped when
// the external artifact is not provisioned; it is never reported as PASS in
// that case.
func TestPhase2BFullDescriptorLoad(t *testing.T) {
	path := os.Getenv("CA_NAS_DESCRIPTOR")
	if path == "" {
		t.Skip("CA_NAS_DESCRIPTOR is not provisioned")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read descriptor: %v", err)
	}
	schema, err := Load(data, LoadOptions{})
	if err != nil {
		t.Fatalf("Load(full ca-schemas descriptor): %v", err)
	}
	counts := map[WireRole]int{}
	for _, mt := range schema.Messages() {
		for _, f := range mt.Fields {
			if f.Meta.DecoderOnly {
				counts[WireRoleUnspecified]++
				continue
			}
			counts[WireRole(f.Meta.WireRole)]++
		}
	}
	if got := counts[WireRoleUnspecified]; got != 1 {
		t.Errorf("decoder-only without wire role = %d, want 1", got)
	}
	for role, want := range map[WireRole]int{
		WireRoleHeader:         195,
		WireRoleSpareHalfOctet: 46,
		WireRoleMandatoryIE:    63,
		WireRoleOptionalIE:     365,
	} {
		if got := counts[role]; got != want {
			t.Errorf("role %s count = %d, want %d", role, got, want)
		}
	}
	var env *MessageType
	for _, mt := range schema.Messages() {
		if mt.Envelope != nil {
			if env != nil {
				t.Fatal("more than one envelope message")
			}
			env = mt
		}
	}
	if env == nil {
		t.Fatal("full descriptor declares no envelope")
	}
	if env.Envelope.Role != envelopeRoleSecurityProtected {
		t.Errorf("envelope role = %d, want security protected", env.Envelope.Role)
	}
	if len(env.Envelope.Selector) != 2 {
		t.Errorf("envelope selector terms = %d, want 2", len(env.Envelope.Selector))
	}
	if env.Envelope.OpaquePayload.Field != "plain_5gs_nas_message" {
		t.Errorf("opaque payload = %q", env.Envelope.OpaquePayload.Field)
	}
}
