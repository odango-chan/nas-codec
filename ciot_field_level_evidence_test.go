package nascodec

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// TestCandidateDescriptorCiotFieldLevelEvidence constructs the complete
// ControlPlaneServiceRequest from scratch, sets CiotSmallDataContainer fields
// independently, checks Encode against expected full wires and checks Decode
// back to the independent field inputs. The Ciot field inputs and expected
// bytes are derived from the fixed protocol clause, not from a previous Decode
// of the same vector.
func TestCandidateDescriptorCiotFieldLevelEvidence(t *testing.T) {
	schema := loadCandidateDescriptor(t)
	mt, ok := schema.MessageByFullName("ca.protocol.nas.v1.ControlPlaneServiceRequest")
	if !ok {
		t.Fatal("ControlPlaneServiceRequest is not a dispatchable NAS message")
	}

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

	newRoot := func() *dynamicpb.Message {
		msg := dynamicpb.NewMessage(mt.Desc)
		setEnum(msg.ProtoReflect(), "extended_protocol_discriminator", 126)
		setEnum(msg.ProtoReflect(), "security_header_type", 0)
		setUint(msg.ProtoReflect(), "spare_half_octet", 0)
		setEnum(msg.ProtoReflect(), "message_type", 79)
		svc := msg.ProtoReflect().Mutable(msg.Descriptor().Fields().ByName("control_plane_service_type")).Message()
		setEnum(svc, "control_plane_service_typevalue", 1)
		msg.ProtoReflect().Mutable(msg.Descriptor().Fields().ByName("ng_ksi")).Message()
		return msg
	}

	type ciotCase struct {
		name        string
		dataType    int32
		branch      protoreflect.Name
		expected    string
		prepare     func(protoreflect.Message)
		checkDecode func(t *testing.T, ciot protoreflect.Message)
	}

	cases := []ciotCase{
		{
			name:     "CP ddx=1 pdu=2 payload=aabb",
			dataType: 0,
			branch:   "control_plane_user_data",
			expected: "7e004f016f030aaabb",
			prepare: func(branch protoreflect.Message) {
				setEnum(branch, "ddx", 1)
				setEnum(branch, "pdu_session_identity", 2)
				setBytes(branch, "control_plane_user_data", []byte{0xaa, 0xbb})
			},
			checkDecode: func(t *testing.T, ciot protoreflect.Message) {
				branch := ciot.Get(ciot.Descriptor().Fields().ByName("control_plane_user_data")).Message()
				if got := branch.Get(branch.Descriptor().Fields().ByName("ddx")).Enum(); got != 1 {
					t.Fatalf("CP ddx = %d, want 1", got)
				}
				if got := branch.Get(branch.Descriptor().Fields().ByName("pdu_session_identity")).Enum(); got != 2 {
					t.Fatalf("CP pdu_session_identity = %d, want 2", got)
				}
				if got := branch.Get(branch.Descriptor().Fields().ByName("control_plane_user_data")).Bytes(); !bytes.Equal(got, []byte{0xaa, 0xbb}) {
					t.Fatalf("CP payload = %x, want aabb", got)
				}
			},
		},
		{
			name:     "SMS payload=ccdd",
			dataType: 1,
			branch:   "sms_data",
			expected: "7e004f016f0320ccdd",
			prepare: func(branch protoreflect.Message) {
				setUint(branch, "spare_bits", 0)
				setBytes(branch, "sms_message", []byte{0xcc, 0xdd})
			},
			checkDecode: func(t *testing.T, ciot protoreflect.Message) {
				branch := ciot.Get(ciot.Descriptor().Fields().ByName("sms_data")).Message()
				if got := branch.Get(branch.Descriptor().Fields().ByName("spare_bits")).Uint(); got != 0 {
					t.Fatalf("SMS spare_bits = %d, want 0", got)
				}
				if got := branch.Get(branch.Descriptor().Fields().ByName("sms_message")).Bytes(); !bytes.Equal(got, []byte{0xcc, 0xdd}) {
					t.Fatalf("SMS payload = %x, want ccdd", got)
				}
			},
		},
		{
			name:     "location ddx=2 additional=1122 payload=33",
			dataType: 2,
			branch:   "location_services_message",
			expected: "7e004f016f055002112233",
			prepare: func(branch protoreflect.Message) {
				setEnum(branch, "ddx", 2)
				setUint(branch, "spare_bits", 0)
				setBytes(branch, "additional_information", []byte{0x11, 0x22})
				setBytes(branch, "location_services_message", []byte{0x33})
			},
			checkDecode: func(t *testing.T, ciot protoreflect.Message) {
				branch := ciot.Get(ciot.Descriptor().Fields().ByName("location_services_message")).Message()
				if got := branch.Get(branch.Descriptor().Fields().ByName("ddx")).Enum(); got != 2 {
					t.Fatalf("location ddx = %d, want 2", got)
				}
				if got := branch.Get(branch.Descriptor().Fields().ByName("length_of_additional_information")).Uint(); got != 2 {
					t.Fatalf("location length = %d, want 2", got)
				}
				if got := branch.Get(branch.Descriptor().Fields().ByName("additional_information")).Bytes(); !bytes.Equal(got, []byte{0x11, 0x22}) {
					t.Fatalf("location additional = %x, want 1122", got)
				}
				if got := branch.Get(branch.Descriptor().Fields().ByName("location_services_message")).Bytes(); !bytes.Equal(got, []byte{0x33}) {
					t.Fatalf("location payload = %x, want 33", got)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := newRoot()
			root := msg.ProtoReflect()
			ciotField := root.Descriptor().Fields().ByName("ciot_small_data_container")
			if ciotField == nil || ciotField.Kind() != protoreflect.MessageKind {
				t.Fatal("ControlPlaneServiceRequest.ciot_small_data_container field is missing")
			}
			ciot := root.Mutable(ciotField).Message()
			setEnum(ciot, "data_type", tc.dataType)
			branch := ciot.Mutable(ciot.Descriptor().Fields().ByName(tc.branch)).Message()
			tc.prepare(branch)

			got, err := schema.Encode(msg, EncodeOptions{})
			if err != nil {
				t.Fatalf("encode independent Ciot fields: %v", err)
			}
			if want := mustHex(t, tc.expected); !bytes.Equal(got, want) {
				t.Fatalf("encode = %x, want %x", got, want)
			}

			decodedAgain, err := schema.Decode(mustHex(t, tc.expected), DecodeOptions{})
			if err != nil {
				t.Fatalf("decode expected wire: %v", err)
			}
			ciotAgain := decodedAgain.Message.ProtoReflect().Get(ciotField).Message()
			tc.checkDecode(t, ciotAgain)
		})
	}
}
