package nascodec

import (
	"os"
	"testing"
)

func TestPhase2D7PacketFilterFixedOneofBoundary(t *testing.T) {
	descriptorPath := os.Getenv("NAS_PLACEMENT_DESCRIPTOR")
	if descriptorPath == "" {
		t.Skip("NAS_PLACEMENT_DESCRIPTOR is not provisioned")
	}
	descriptor, err := os.ReadFile(descriptorPath)
	if err != nil {
		t.Fatalf("read PR #52 Placement descriptor: %v", err)
	}
	schema, err := Load(descriptor)
	if err != nil {
		t.Fatalf("load PR #52 Placement descriptor: %v", err)
	}

	// hzane sample 11970-81: the first IPv4 address-and-mask component is
	// eight octets; following packet-filter components belong to the same
	// packet-filter contents and must not be absorbed into that oneof value.
	// The later EPS-bearer-identity rule is a known descriptor false positive;
	// reaching it proves this decode passed the nested packet-filter boundary.
	wire := mustHex(t, "2e0509c2310023010006313f0101ff010200172130121000000000000000001100000000000000007f010604f42404f42459322905010a0909e6220401000000790006012041010109250605636d6e6574")
	_, err = schema.Decode(wire, DecodeOptions{})
	codecErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("Decode error = %v, want the later descriptor-rule error after the packet-filter component was consumed", err)
	}
	if codecErr.Code != ErrMissingMandatory || codecErr.Field != "eps_bearer_identity" || codecErr.RuleID != "R-QFD-EPS-BEARER-IDENTITY-MO" {
		t.Fatalf("Decode stopped at %s field=%s rule=%s, want later R-QFD-EPS-BEARER-IDENTITY-MO error (packet-filter boundary must be consumed first)", codecErr.Code, codecErr.Field, codecErr.RuleID)
	}
}
