package nascodec

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// TestCandidateDescriptorCiotEncodeLayoutStateEvidence calls the production
// encodeLayout directly on the Ciot container rule and checks the produced
// value bytes for the three branches. It is executable state evidence, not a
// Lean refinement proof.
func TestCandidateDescriptorCiotEncodeLayoutStateEvidence(t *testing.T) {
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

	setEnum := func(msg protoreflect.Message, name protoreflect.Name, v int32) {
		t.Helper()
		fd := msg.Descriptor().Fields().ByName(name)
		if fd == nil || fd.Kind() != protoreflect.EnumKind {
			t.Fatalf("field %s is missing or not enum", name)
		}
		msg.Set(fd, protoreflect.ValueOfEnum(protoreflect.EnumNumber(v)))
	}
	setUint := func(msg protoreflect.Message, name protoreflect.Name, v uint64) {
		t.Helper()
		fd := msg.Descriptor().Fields().ByName(name)
		if fd == nil || fd.Kind() != protoreflect.Uint32Kind {
			t.Fatalf("field %s is missing or not uint32", name)
		}
		msg.Set(fd, protoreflect.ValueOfUint32(uint32(v)))
	}
	setBytes := func(msg protoreflect.Message, name protoreflect.Name, v []byte) {
		t.Helper()
		fd := msg.Descriptor().Fields().ByName(name)
		if fd == nil || fd.Kind() != protoreflect.BytesKind {
			t.Fatalf("field %s is missing or not bytes", name)
		}
		msg.Set(fd, protoreflect.ValueOfBytes(v))
	}

	cases := []struct {
		name     string
		dataType int32
		branch   protoreflect.Name
		expected []byte
		prepare  func(protoreflect.Message)
	}{
		{
			name:     "CP",
			dataType: 0,
			branch:   "control_plane_user_data",
			expected: []byte{0x0a, 0xaa, 0xbb},
			prepare: func(branch protoreflect.Message) {
				setEnum(branch, "ddx", 1)
				setEnum(branch, "pdu_session_identity", 2)
				setBytes(branch, "control_plane_user_data", []byte{0xaa, 0xbb})
			},
		},
		{
			name:     "SMS",
			dataType: 1,
			branch:   "sms_data",
			expected: []byte{0x20, 0xcc, 0xdd},
			prepare: func(branch protoreflect.Message) {
				setUint(branch, "spare_bits", 0)
				setBytes(branch, "sms_message", []byte{0xcc, 0xdd})
			},
		},
		{
			name:     "location",
			dataType: 2,
			branch:   "location_services_message",
			expected: []byte{0x50, 0x02, 0x11, 0x22, 0x33},
			prepare: func(branch protoreflect.Message) {
				setEnum(branch, "ddx", 2)
				setUint(branch, "spare_bits", 0)
				setBytes(branch, "additional_information", []byte{0x11, 0x22})
				setBytes(branch, "location_services_message", []byte{0x33})
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := dynamicpb.NewMessage(md)
			setEnum(msg.ProtoReflect(), "data_type", tc.dataType)
			branch := msg.ProtoReflect().Mutable(md.Fields().ByName(tc.branch)).Message()
			tc.prepare(branch)

			got, err := schema.encodeLayout(rule, md, msg, ctx)
			if err != nil {
				t.Fatalf("encodeLayout: %v", err)
			}
			if !bytes.Equal(got, tc.expected) {
				t.Fatalf("layout bytes = %x, want %x", got, tc.expected)
			}
		})
	}
}
