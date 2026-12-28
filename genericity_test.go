package nascodec

import (
	"bytes"
	"fmt"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// TestDescriptorDrivenMessageAddition proves that adding a conforming message to
// a DescriptorSet needs no message-specific Go code: the engine indexes and
// serves the new message purely from descriptor metadata.
//
// The test derives a third synthetic message from the fixture's Beta message at
// run time. It is the migration of the isolated two-message genericity probe
// that accompanied the engine in its original repository.
func TestDescriptorDrivenMessageAddition(t *testing.T) {
	base := loadFixture(t)
	set := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(fixtureBytes(t), set); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	var schemaFile *descriptorpb.FileDescriptorProto
	for _, file := range set.File {
		if file.GetName() == "testdata/schema/example.proto" {
			schemaFile = file
			break
		}
	}
	if schemaFile == nil {
		t.Fatal("fixture schema file is missing")
	}

	var beta *descriptorpb.DescriptorProto
	for _, message := range schemaFile.MessageType {
		if message.GetName() == "BetaMessage" {
			beta = message
			break
		}
	}
	if beta == nil {
		t.Fatal("fixture BetaMessage is missing")
	}

	// Derive GammaMessage from BetaMessage and drop the direction-conditioned
	// IE: its condition rule names the Beta message, so a different message must
	// declare its own rule instead of inheriting one.
	gamma := proto.Clone(beta).(*descriptorpb.DescriptorProto)
	gamma.Name = proto.String("GammaMessage")
	gamma.Field = nil
	for _, field := range beta.Field {
		if field.GetName() == "beta_mo_only" {
			continue
		}
		gamma.Field = append(gamma.Field, proto.Clone(field).(*descriptorpb.FieldDescriptorProto))
	}

	// Update the message-level option through the descriptor's own extension
	// descriptor, exactly as a schema author would declare it.
	messageOption, ok, err := decodeOption(gamma.GetOptions(), base.exts.message)
	if err != nil || !ok {
		t.Fatalf("decode message option: found=%v err=%v", ok, err)
	}
	setOption := func(name string, value protoreflect.Value) {
		t.Helper()
		field := messageOption.Descriptor().Fields().ByName(protoreflect.Name(name))
		if field == nil {
			t.Fatalf("message option field %q is missing", name)
		}
		messageOption.Set(field, value)
	}
	setOption("name", protoreflect.ValueOfString("SAMPLE GAMMA REQUEST"))
	setOption("message_type_code", protoreflect.ValueOfUint32(0xE3))
	setOption("optional_ie_count", protoreflect.ValueOfUint32(1))
	optionBytes, err := proto.Marshal(messageOption.Interface())
	if err != nil {
		t.Fatalf("marshal message option: %v", err)
	}
	unknown := gamma.GetOptions().ProtoReflect().GetUnknown()
	unknown, err = replaceExtension(unknown, protowire.Number(base.exts.message.Number()), optionBytes)
	if err != nil {
		t.Fatalf("replace message option: %v", err)
	}
	gamma.GetOptions().ProtoReflect().SetUnknown(unknown)
	schemaFile.MessageType = append(schemaFile.MessageType, gamma)

	// The message-type selector enum must enumerate the new code; this is
	// schema data, not a switch in Decode or Encode.
	var selector *descriptorpb.EnumDescriptorProto
	for _, enum := range schemaFile.EnumType {
		if enum.GetName() == "SampleMessageType" {
			selector = enum
			break
		}
	}
	if selector == nil {
		t.Fatal("fixture SampleMessageType enum is missing")
	}
	selector.Value = append(selector.Value, &descriptorpb.EnumValueDescriptorProto{
		Name:   proto.String("SAMPLE_MESSAGE_TYPE_GAMMA"),
		Number: proto.Int32(0xE3),
	})

	raw, err := proto.Marshal(set)
	if err != nil {
		t.Fatalf("marshal derived descriptor set: %v", err)
	}
	schema, err := Load(raw)
	if err != nil {
		t.Fatalf("load derived descriptor set: %v", err)
	}
	if got := len(schema.Messages()); got != 4 {
		t.Fatalf("indexed messages = %d, want 4", got)
	}
	gammaType, ok := schema.MessageByFullName("nascodec.test.v1.GammaMessage")
	if !ok {
		t.Fatal("derived message was not indexed")
	}
	if gammaType.Meta.Name != "SAMPLE GAMMA REQUEST" || gammaType.Meta.MessageTypeCode != 0xE3 {
		t.Fatalf("derived metadata = %q/0x%X", gammaType.Meta.Name, gammaType.Meta.MessageTypeCode)
	}

	wire := mustHex(t, "7e0601e3310109")
	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode derived message: %v", err)
	}
	if got := messageField(subMessageField(decoded.Message.ProtoReflect(), "beta_info"), "code").Uint(); got != 9 {
		t.Errorf("derived message beta_info.code = %d, want 9", got)
	}
	encoded, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("encode derived message: %v", err)
	}
	if !bytes.Equal(encoded, wire) {
		t.Fatalf("derived message round trip = %x, want %x", encoded, wire)
	}

	// The original messages still work unchanged, and the derived message has
	// its own declared IE inventory.
	unknownIE, err := schema.Decode(mustHex(t, "7e0601e32102ac2a"), DecodeOptions{})
	if err != nil {
		t.Fatalf("unknown non-comprehension IEI in derived message should be skipped: %v", err)
	}
	if got := string(unknownIE.MessageType.Desc.FullName()); got != "nascodec.test.v1.GammaMessage" {
		t.Fatalf("decoded message = %s, want GammaMessage", got)
	}
	betaInfo := unknownIE.MessageType.Desc.Fields().ByName("beta_info")
	if unknownIE.Message.ProtoReflect().Has(betaInfo) {
		t.Fatal("undeclared IEI was assigned to the derived message's beta_info field")
	}
	if _, err := schema.Decode(mustHex(t, "7e0601e4"), DecodeOptions{}); !IsCode(err, ErrUnknownMessageType) {
		t.Fatalf("undeclared derived message type = %v, want ErrUnknownMessageType", err)
	}
}

// replaceExtension replaces one length-delimited extension payload in a
// serialized options message. The engine never compiles a schema's options into
// Go, so the test manipulates the same unknown-field representation that protoc
// produces.
func replaceExtension(raw []byte, wanted protowire.Number, payload []byte) ([]byte, error) {
	var out []byte
	found := false
	for len(raw) > 0 {
		number, wireType, tagLen := protowire.ConsumeTag(raw)
		if tagLen < 0 {
			return nil, protowire.ParseError(tagLen)
		}
		valueLen := protowire.ConsumeFieldValue(number, wireType, raw[tagLen:])
		if valueLen < 0 {
			return nil, protowire.ParseError(valueLen)
		}
		if number == wanted {
			if found {
				return nil, fmt.Errorf("extension %d is not unique", wanted)
			}
			out = protowire.AppendTag(out, number, protowire.BytesType)
			out = protowire.AppendBytes(out, payload)
			found = true
		} else {
			out = append(out, raw[:tagLen+valueLen]...)
		}
		raw = raw[tagLen+valueLen:]
	}
	if !found {
		return nil, fmt.Errorf("extension %d is missing", wanted)
	}
	return out, nil
}
