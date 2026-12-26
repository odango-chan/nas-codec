package nascodec

import (
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// newCiotControlPlaneRequest builds the complete ControlPlaneServiceRequest
// from scratch with fixed known-valid header fields. Ciot fields are left to
// the caller so evidence tests can set them independently.
func newCiotControlPlaneRequest(t *testing.T, schema *Schema) *dynamicpb.Message {
	t.Helper()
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
