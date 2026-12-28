package nascodec

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// TestCandidateDescriptorCiotEncodeNegativeEvidence exercises Encode failure
// paths for invalid Ciot field inputs. It is test support, not a T2/T5 proof.
func TestCandidateDescriptorCiotEncodeNegativeEvidence(t *testing.T) {
	schema := loadCandidateDescriptor(t)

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
		name  string
		code  ErrorCode
		setup func(protoreflect.Message)
	}{
		{
			name: "SMS spare bits nonzero",
			code: ErrValueRange,
			setup: func(ciot protoreflect.Message) {
				setEnum(ciot, "data_type", 1)
				branch := ciot.Mutable(ciot.Descriptor().Fields().ByName("sms_data")).Message()
				setUint(branch, "spare_bits", 1)
				setBytes(branch, "sms_message", []byte{0xaa})
			},
		},
		{
			name: "CP empty payload",
			code: ErrInvalidLength,
			setup: func(ciot protoreflect.Message) {
				setEnum(ciot, "data_type", 0)
				branch := ciot.Mutable(ciot.Descriptor().Fields().ByName("control_plane_user_data")).Message()
				setEnum(branch, "ddx", 0)
				setEnum(branch, "pdu_session_identity", 0)
				setBytes(branch, "control_plane_user_data", []byte{})
			},
		},
		{
			name: "location payload exceeds maximum",
			code: ErrInvalidLength,
			setup: func(ciot protoreflect.Message) {
				setEnum(ciot, "data_type", 2)
				branch := ciot.Mutable(ciot.Descriptor().Fields().ByName("location_services_message")).Message()
				setEnum(branch, "ddx", 0)
				setUint(branch, "spare_bits", 0)
				setBytes(branch, "additional_information", []byte{})
				setBytes(branch, "location_services_message", bytes.Repeat([]byte{0xaa}, 254))
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := newCiotControlPlaneRequest(t, schema)
			root := msg.ProtoReflect()
			ciotField := root.Descriptor().Fields().ByName("ciot_small_data_container")
			if ciotField == nil {
				t.Fatal("Ciot field missing")
			}
			ciot := root.Mutable(ciotField).Message()
			tc.setup(ciot)

			_, err := schema.Encode(msg, EncodeOptions{})
			if err == nil {
				t.Fatalf("Encode unexpectedly succeeded")
			}
			if got := CodeOf(err); got != tc.code {
				t.Fatalf("Encode code = %q, want %q (%v)", got, tc.code, err)
			}
		})
	}
}
