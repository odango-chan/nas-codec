package nascodec

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// TestCandidateDescriptorCiotBoundaryEvidence checks the Ciot value-length
// boundaries through production Encode/Decode. It is executable boundary
// evidence, not a generic length theorem.
func TestCandidateDescriptorCiotBoundaryEvidence(t *testing.T) {
	schema := loadCandidateDescriptor(t)
	baseWire := mustHex(t, "7e004f016f0305a1b2")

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
		name        string
		expectedLen int
		setup       func(protoreflect.Message)
		check       func(t *testing.T, ciot protoreflect.Message)
	}{
		{
			name:        "CP payload length 1 (value 2)",
			expectedLen: 8,
			setup: func(ciot protoreflect.Message) {
				setEnum(ciot, "data_type", 0)
				branch := ciot.Mutable(ciot.Descriptor().Fields().ByName("control_plane_user_data")).Message()
				setEnum(branch, "ddx", 2)
				setEnum(branch, "pdu_session_identity", 7)
				setBytes(branch, "control_plane_user_data", []byte{0xaa})
			},
			check: func(t *testing.T, ciot protoreflect.Message) {
				branch := ciot.Get(ciot.Descriptor().Fields().ByName("control_plane_user_data")).Message()
				if got := branch.Get(branch.Descriptor().Fields().ByName("control_plane_user_data")).Bytes(); !bytes.Equal(got, []byte{0xaa}) {
					t.Fatalf("CP payload = %x, want aa", got)
				}
			},
		},
		{
			name:        "CP payload length 254 (value 255)",
			expectedLen: 261,
			setup: func(ciot protoreflect.Message) {
				setEnum(ciot, "data_type", 0)
				branch := ciot.Mutable(ciot.Descriptor().Fields().ByName("control_plane_user_data")).Message()
				setEnum(branch, "ddx", 2)
				setEnum(branch, "pdu_session_identity", 7)
				setBytes(branch, "control_plane_user_data", bytes.Repeat([]byte{0xaa}, 254))
			},
			check: func(t *testing.T, ciot protoreflect.Message) {
				branch := ciot.Get(ciot.Descriptor().Fields().ByName("control_plane_user_data")).Message()
				if got := len(branch.Get(branch.Descriptor().Fields().ByName("control_plane_user_data")).Bytes()); got != 254 {
					t.Fatalf("CP payload length = %d, want 254", got)
				}
			},
		},
		{
			name:        "SMS payload length 254 (value 255)",
			expectedLen: 261,
			setup: func(ciot protoreflect.Message) {
				setEnum(ciot, "data_type", 1)
				branch := ciot.Mutable(ciot.Descriptor().Fields().ByName("sms_data")).Message()
				setUint(branch, "spare_bits", 0)
				setBytes(branch, "sms_message", bytes.Repeat([]byte{0xbb}, 254))
			},
			check: func(t *testing.T, ciot protoreflect.Message) {
				branch := ciot.Get(ciot.Descriptor().Fields().ByName("sms_data")).Message()
				if got := len(branch.Get(branch.Descriptor().Fields().ByName("sms_message")).Bytes()); got != 254 {
					t.Fatalf("SMS payload length = %d, want 254", got)
				}
			},
		},
		{
			name:        "location additional 253 + payload 0 (value 255)",
			expectedLen: 261,
			setup: func(ciot protoreflect.Message) {
				setEnum(ciot, "data_type", 2)
				branch := ciot.Mutable(ciot.Descriptor().Fields().ByName("location_services_message")).Message()
				setEnum(branch, "ddx", 2)
				setUint(branch, "spare_bits", 0)
				setBytes(branch, "additional_information", bytes.Repeat([]byte{0xcc}, 253))
				setBytes(branch, "location_services_message", []byte{})
			},
			check: func(t *testing.T, ciot protoreflect.Message) {
				branch := ciot.Get(ciot.Descriptor().Fields().ByName("location_services_message")).Message()
				if got := branch.Get(branch.Descriptor().Fields().ByName("length_of_additional_information")).Uint(); got != 253 {
					t.Fatalf("location length = %d, want 253", got)
				}
				if got := len(branch.Get(branch.Descriptor().Fields().ByName("location_services_message")).Bytes()); got != 0 {
					t.Fatalf("location payload length = %d, want 0", got)
				}
			},
		},
		{
			name:        "location additional 0 + payload 253 (value 255)",
			expectedLen: 261,
			setup: func(ciot protoreflect.Message) {
				setEnum(ciot, "data_type", 2)
				branch := ciot.Mutable(ciot.Descriptor().Fields().ByName("location_services_message")).Message()
				setEnum(branch, "ddx", 2)
				setUint(branch, "spare_bits", 0)
				setBytes(branch, "additional_information", []byte{})
				setBytes(branch, "location_services_message", bytes.Repeat([]byte{0xdd}, 253))
			},
			check: func(t *testing.T, ciot protoreflect.Message) {
				branch := ciot.Get(ciot.Descriptor().Fields().ByName("location_services_message")).Message()
				if got := branch.Get(branch.Descriptor().Fields().ByName("length_of_additional_information")).Uint(); got != 0 {
					t.Fatalf("location length = %d, want 0", got)
				}
				if got := len(branch.Get(branch.Descriptor().Fields().ByName("location_services_message")).Bytes()); got != 253 {
					t.Fatalf("location payload length = %d, want 253", got)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decoded, err := schema.Decode(baseWire, DecodeOptions{})
			if err != nil {
				t.Fatalf("decode base CP vector: %v", err)
			}
			root := decoded.Message.ProtoReflect()
			ciotField := root.Descriptor().Fields().ByName("ciot_small_data_container")
			if ciotField == nil {
				t.Fatal("Ciot field missing")
			}
			root.Clear(ciotField)
			ciot := root.Mutable(ciotField).Message()
			tc.setup(ciot)

			got, err := schema.Encode(decoded.Message, EncodeOptions{})
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if len(got) != tc.expectedLen {
				t.Fatalf("wire length = %d, want %d", len(got), tc.expectedLen)
			}
			decodedAgain, err := schema.Decode(got, DecodeOptions{})
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			ciotAgain := decodedAgain.Message.ProtoReflect().Get(ciotField).Message()
			tc.check(t, ciotAgain)
		})
	}
}
