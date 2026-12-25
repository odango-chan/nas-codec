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
	wire := mustHex(t, "2e0509c2310023010006313f0101ff010200172130121000000000000000001100000000000000007f010604f42404f42459322905010a0909e6220401000000790006012041010109250605636d6e6574")
	if _, err := schema.Decode(wire, DecodeOptions{}); err != nil {
		t.Fatalf("Decode packet filter with fixed-size IPv4 component followed by sibling components: %v", err)
	}
}
