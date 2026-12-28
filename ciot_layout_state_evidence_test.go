package nascodec

import (
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// TestCandidateDescriptorCiotLayoutStateEvidence calls the production
// decodeLayout directly on the Ciot container rule and observes the consumed
// layout cursor state for the three branches. It is executable state evidence,
// not a Lean refinement proof.
func TestCandidateDescriptorCiotLayoutStateEvidence(t *testing.T) {
	schema := loadCandidateDescriptor(t)
	rule, ok := schema.Rule("R-5GMM-CIOT-CONTAINER-LAYOUT")
	if !ok || rule.ElementLayout == nil {
		t.Fatal("R-5GMM-CIOT-CONTAINER-LAYOUT is missing")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.CiotSmallDataContainer")
	if err != nil {
		t.Fatalf("resolve CiotSmallDataContainer: %v", err)
	}
	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}

	cases := []struct {
		name     string
		wire     []byte
		dataType int32
		branch   protoreflect.Name
	}{
		{
			name:     "CP",
			wire:     []byte{0x0a, 0xaa, 0xbb},
			dataType: 0,
			branch:   "control_plane_user_data",
		},
		{
			name:     "SMS",
			wire:     []byte{0x20, 0xcc, 0xdd},
			dataType: 1,
			branch:   "sms_data",
		},
		{
			name:     "location",
			wire:     []byte{0x50, 0x02, 0x11, 0x22, 0x33},
			dataType: 2,
			branch:   "location_services_message",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := dynamicpb.NewMessage(md)
			consumed, err := schema.decodeLayout(rule, md, msg, tc.wire, ctx)
			if err != nil {
				t.Fatalf("decodeLayout: %v", err)
			}
			if consumed != len(tc.wire) {
				t.Fatalf("layout cursor consumed = %d, want %d", consumed, len(tc.wire))
			}
			if got := msg.Get(md.Fields().ByName("data_type")).Enum(); got != protoreflect.EnumNumber(tc.dataType) {
				t.Fatalf("data_type = %d, want %d", got, tc.dataType)
			}
			branchField := md.Fields().ByName(tc.branch)
			if branchField == nil {
				t.Fatalf("branch field %s missing", tc.branch)
			}
			if !msg.Has(branchField) {
				t.Fatalf("branch field %s not selected", tc.branch)
			}
		})
	}
}
