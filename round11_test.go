package nascodec

import (
	"bytes"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

// mutateFixtureFieldOption returns a copy of the committed synthetic example
// descriptor set with one field's (nascodec.v1.nas) option modified in memory.
// The committed fixture itself is never modified.
func mutateFixtureFieldOption(t *testing.T, base *Schema, messageName, fieldName string, mutate func(meta protoreflect.Message)) []byte {
	t.Helper()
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
	var target *descriptorpb.FieldDescriptorProto
	for _, message := range schemaFile.MessageType {
		if message.GetName() != messageName {
			continue
		}
		for _, field := range message.Field {
			if field.GetName() == fieldName {
				target = field
				break
			}
		}
	}
	if target == nil {
		t.Fatalf("fixture field %s.%s is missing", messageName, fieldName)
	}
	meta, ok, err := decodeOption(target.GetOptions(), base.exts.field)
	if err != nil || !ok {
		t.Fatalf("decode fixture field option %s.%s: found=%v err=%v", messageName, fieldName, ok, err)
	}
	mutate(meta)
	payload, err := proto.Marshal(meta.Interface())
	if err != nil {
		t.Fatalf("marshal modified field option: %v", err)
	}
	unknown := target.GetOptions().ProtoReflect().GetUnknown()
	unknown, err = replaceExtension(unknown, base.exts.field.Number(), payload)
	if err != nil {
		t.Fatalf("replace field option: %v", err)
	}
	target.GetOptions().ProtoReflect().SetUnknown(unknown)
	raw, err := proto.Marshal(set)
	if err != nil {
		t.Fatalf("marshal modified descriptor set: %v", err)
	}
	return raw
}

func TestRegistryV7Only(t *testing.T) {
	if ContractRulesRegistryVersion != 7 {
		t.Fatalf("ContractRulesRegistryVersion = %d, want 7", ContractRulesRegistryVersion)
	}
	if len(supportedRulesRegistryVersions) != 1 || supportedRulesRegistryVersions[0] != 7 {
		t.Fatalf("supportedRulesRegistryVersions = %v, want [7]", supportedRulesRegistryVersions)
	}

	for _, tc := range []struct {
		name string
		load func(*testing.T) *Schema
	}{
		{"example fixture", loadFixture},
		{"framing fixture", loadFramingFixture},
		{"container fixture", loadContainerFixture},
	} {
		t.Run(tc.name, func(t *testing.T) {
			schema := tc.load(t)
			if got := schema.RulesRegistryVersion(); got != 7 {
				t.Errorf("registry version = %d, want 7", got)
			}
		})
	}

	base := loadFixture(t)
	data := fixtureBytes(t)

	// The default and an explicit v7 request both accept the v7 fixture.
	if _, err := Load(data, LoadOptions{}); err != nil {
		t.Fatalf("default v7 load: %v", err)
	}
	if _, err := Load(data, LoadOptions{SupportedRegistryVersions: []uint32{7}}); err != nil {
		t.Fatalf("explicit v7 load: %v", err)
	}
	// A caller list may only narrow the engine's implemented set. v1 is not
	// an implemented generation and cannot be forced through the caller list.
	for _, requested := range [][]uint32{{1}, {5, 1}, {6}, {5, 99}} {
		if _, err := Load(data, LoadOptions{SupportedRegistryVersions: requested}); !IsCode(err, ErrUnsupportedRegistryVersion) {
			t.Fatalf("caller requested registry versions %v = %v, want ErrUnsupportedRegistryVersion", requested, err)
		}
	}

	// A descriptor that actually declares registry v1 is rejected under the
	// default and under an explicit caller request for v1 or v7.
	v1 := mutateFixtureSchemaFileOption(t, base, func(meta protoreflect.Message) {
		meta.Set(dynamicField(t, meta, "rules_registry_version"), protoreflect.ValueOfUint32(1))
	})
	for _, opts := range []LoadOptions{{}, {SupportedRegistryVersions: []uint32{1}}, {SupportedRegistryVersions: []uint32{7}}} {
		if _, err := Load(v1, opts); !IsCode(err, ErrUnsupportedRegistryVersion) {
			t.Fatalf("registry v1 descriptor with %+v = %v, want ErrUnsupportedRegistryVersion", opts, err)
		}
	}

	// An unknown generation is rejected, including when the caller names it.
	v6 := mutateFixtureSchemaFileOption(t, base, func(meta protoreflect.Message) {
		meta.Set(dynamicField(t, meta, "rules_registry_version"), protoreflect.ValueOfUint32(6))
	})
	for _, opts := range []LoadOptions{{}, {SupportedRegistryVersions: []uint32{6}}, {SupportedRegistryVersions: []uint32{7}}} {
		if _, err := Load(v6, opts); !IsCode(err, ErrUnsupportedRegistryVersion) {
			t.Fatalf("registry v6 descriptor with %+v = %v, want ErrUnsupportedRegistryVersion", opts, err)
		}
	}
}

// TestMandatoryIEIClassificationIsFailClosed verifies that presence, not the
// presence of an IEI, decides the wire role. Mandatory IEI occurrences are not
// implemented and must be rejected during Load instead of being indexed as
// optional IEs. The classification must not depend on field names or values.
func TestMandatoryIEIClassificationIsFailClosed(t *testing.T) {
	base := loadFixture(t)

	t.Run("existing mandatory field gains an IEI", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "session_identity", func(meta protoreflect.Message) {
			meta.Set(dynamicField(t, meta, "iei"), protoreflect.ValueOfUint32(0x2C))
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrUnsupportedFormat) {
			t.Fatalf("mandatory IEI field = %v, want ErrUnsupportedFormat", err)
		}
		if !strings.Contains(err.Error(), "mandatory IEI") {
			t.Errorf("error does not identify the mandatory IEI role: %v", err)
		}
	})

	t.Run("existing optional IE becomes mandatory", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "alpha_info", func(meta protoreflect.Message) {
			setDynamicEnum(t, meta, "presence", "NAS_IE_PRESENCE_MANDATORY")
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrUnsupportedFormat) {
			t.Fatalf("optional IE made mandatory = %v, want ErrUnsupportedFormat", err)
		}
	})

	t.Run("IEI presence must be explicit", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "alpha_info", func(meta protoreflect.Message) {
			setDynamicEnum(t, meta, "presence", "NAS_IE_PRESENCE_UNSPECIFIED")
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("IEI with unspecified presence = %v, want ErrInvalidDescriptor", err)
		}
	})

	t.Run("conditional IEI without a condition rule is rejected", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "alpha_alt", func(meta protoreflect.Message) {
			setDynamicEnum(t, meta, "presence", "NAS_IE_PRESENCE_CONDITIONAL")
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("conditional IEI without condition rule = %v, want ErrInvalidDescriptor", err)
		}
	})
}

// TestConditionalIEIClassification verifies that a conditional IEI-bearing
// field is classified separately from an optional one while remaining part of
// the canonical IEI index used by Decode/Encode.
func TestConditionalIEIClassification(t *testing.T) {
	base := loadFixture(t)
	raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "alpha_feature", func(meta protoreflect.Message) {
		setDynamicEnum(t, meta, "presence", "NAS_IE_PRESENCE_CONDITIONAL")
	})
	schema, err := Load(raw, LoadOptions{})
	if err != nil {
		t.Fatalf("Load conditional IE fixture: %v", err)
	}
	alpha, ok := schema.MessageByFullName("nascodec.test.v1.AlphaMessage")
	if !ok {
		t.Fatal("AlphaMessage is not indexed")
	}
	if len(alpha.Conditional) != 1 || alpha.Conditional[0].Desc.Name() != "alpha_feature" {
		t.Fatalf("conditional fields = %v, want [alpha_feature]", alpha.Conditional)
	}
	if len(alpha.Optional) != 10 {
		t.Errorf("optional fields = %d, want 10 (the conditional field is not optional)", len(alpha.Optional))
	}
	if len(alpha.ieFields) != 11 {
		t.Errorf("IEI index = %d, want 11 optional+conditional fields", len(alpha.ieFields))
	}

	decoded, err := schema.Decode(mustHex(t, alphaFullWire), DecodeOptions{Context: alphaFullContext})
	if err != nil {
		t.Fatalf("decode conditional IE: %v", err)
	}
	encoded, err := schema.Encode(decoded.Message, EncodeOptions{Context: alphaFullContext})
	if err != nil {
		t.Fatalf("encode conditional IE: %v", err)
	}
	if !bytes.Equal(encoded, mustHex(t, alphaFullWire)) {
		t.Fatalf("conditional IE round trip = %x, want %x", encoded, mustHex(t, alphaFullWire))
	}
	withoutContext, err := schema.Decode(mustHex(t, alphaFullWire), DecodeOptions{})
	if err != nil {
		t.Fatalf("conditional IE without external context: %v", err)
	}
	fd := withoutContext.Message.ProtoReflect().Descriptor().Fields().ByName("alpha_feature")
	if fd == nil || !withoutContext.Message.ProtoReflect().Has(fd) {
		t.Fatal("conditional IE presence was not preserved without external context")
	}
}

func TestWireOrderMustBeExplicitAndUnique(t *testing.T) {
	base := loadFramingFixture(t)
	framingBase := base
	framingData := framingBytes(t)

	clearOrder := mutateDescriptorFieldOption(t, framingBase, framingData, "nascodec.test.framing.v1.MandatoryLvMessage", "mandatory_lv", func(meta protoreflect.Message) {
		meta.Clear(dynamicField(t, meta, "encoding_order"))
	})
	if _, err := Load(clearOrder, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
		t.Fatalf("missing encoding_order = %v, want ErrInvalidDescriptor", err)
	} else if !strings.Contains(err.Error(), "encoding_order") {
		t.Errorf("error does not identify encoding_order: %v", err)
	}

	duplicateOrder := mutateDescriptorFieldOption(t, framingBase, framingData, "nascodec.test.framing.v1.MandatoryLvMessage", "mandatory_lv", func(meta protoreflect.Message) {
		meta.Set(dynamicField(t, meta, "encoding_order"), protoreflect.ValueOfUint32(6))
	})
	if _, err := Load(duplicateOrder, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
		t.Fatalf("duplicate encoding_order = %v, want ErrInvalidDescriptor", err)
	} else if !strings.Contains(err.Error(), "encoding_order") {
		t.Errorf("error does not identify the duplicate encoding_order: %v", err)
	}
}

// mutateDescriptorFieldOption mutates one field option in an arbitrary committed
// descriptor set, identified by its message full name and field name.
func mutateDescriptorFieldOption(t *testing.T, base *Schema, raw []byte, messageFullName, fieldName string, mutate func(meta protoreflect.Message)) []byte {
	t.Helper()
	set := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(raw, set); err != nil {
		t.Fatalf("unmarshal descriptor set: %v", err)
	}
	messageName := messageFullName
	if dot := strings.LastIndex(messageFullName, "."); dot >= 0 {
		messageName = messageFullName[dot+1:]
	}
	var target *descriptorpb.FieldDescriptorProto
	for _, file := range set.File {
		for _, message := range file.MessageType {
			if message.GetName() != messageName {
				continue
			}
			for _, field := range message.Field {
				if field.GetName() == fieldName {
					target = field
					break
				}
			}
		}
	}
	if target == nil {
		t.Fatalf("descriptor field %s.%s is missing", messageFullName, fieldName)
	}
	meta, ok, err := decodeOption(target.GetOptions(), base.exts.field)
	if err != nil || !ok {
		t.Fatalf("decode field option %s.%s: found=%v err=%v", messageFullName, fieldName, ok, err)
	}
	mutate(meta)
	payload, err := proto.Marshal(meta.Interface())
	if err != nil {
		t.Fatalf("marshal modified field option: %v", err)
	}
	unknown := target.GetOptions().ProtoReflect().GetUnknown()
	unknown, err = replaceExtension(unknown, base.exts.field.Number(), payload)
	if err != nil {
		t.Fatalf("replace field option: %v", err)
	}
	target.GetOptions().ProtoReflect().SetUnknown(unknown)
	out, err := proto.Marshal(set)
	if err != nil {
		t.Fatalf("marshal modified descriptor set: %v", err)
	}
	return out
}

// TestCrossMessageCountReferenceFailsClosed verifies that a COUNT rule whose
// list field names another message stays explicitly unsupported on both
// decode and encode. The engine must not look up a same-named field by guess.
func TestCrossMessageCountReferenceFailsClosed(t *testing.T) {
	base := loadFixture(t)
	raw := mutateFixtureSchemaFileOption(t, base, func(meta protoreflect.Message) {
		rule := schemaRule(t, meta, "R-ALPHA-ITEM-COUNT")
		count := rule.Mutable(dynamicField(t, rule, "count")).Message()
		listField := count.Mutable(dynamicField(t, count, "list_field")).Message()
		setDynamicString(t, listField, "message", "nascodec.test.v1.AlphaMessage")
		setDynamicString(t, listField, "field", "alpha_items")
	})
	schema, err := Load(raw, LoadOptions{})
	if err != nil {
		t.Fatalf("Load cross-message count fixture: %v", err)
	}
	if _, err := schema.Decode(mustHex(t, alphaFullWire), DecodeOptions{Context: alphaFullContext}); !IsCode(err, ErrUnsupportedRule) {
		t.Fatalf("decode cross-message count = %v, want ErrUnsupportedRule", err)
	} else if !strings.Contains(err.Error(), "R-ALPHA-ITEM-COUNT") {
		t.Errorf("error does not identify the count rule: %v", err)
	}

	original := loadFixture(t)
	decoded, err := original.Decode(mustHex(t, alphaFullWire), DecodeOptions{Context: alphaFullContext})
	if err != nil {
		t.Fatalf("decode with original schema: %v", err)
	}
	message := cloneMessageForSchema(t, decoded.Message, schema)
	if _, err := schema.Encode(message, EncodeOptions{Context: alphaFullContext}); !IsCode(err, ErrUnsupportedRule) {
		t.Fatalf("encode cross-message count = %v, want ErrUnsupportedRule", err)
	}
}

// TestCrossMessageLengthDerivationFailsClosed verifies the same explicit
// UNSUPPORTED_RULE behaviour for a LENGTH_DERIVATION measured-field reference
// into another message.
func TestCrossMessageLengthDerivationFailsClosed(t *testing.T) {
	base := loadFixture(t)
	raw := mutateFixtureSchemaFileOption(t, base, func(meta protoreflect.Message) {
		rule := schemaRule(t, meta, "R-ALPHA-VARIANT-LENGTH")
		length := rule.Mutable(dynamicField(t, rule, "length_derivation")).Message()
		setDynamicEnum(t, length, "default_measure", "NAS_LENGTH_MEASURE_NAMED_FIELD_OCTETS")
		measured := length.Mutable(dynamicField(t, length, "measured_field")).Message()
		setDynamicString(t, measured, "message", "nascodec.test.v1.AlphaMessage")
		setDynamicString(t, measured, "field", "alpha_items")
	})
	schema, err := Load(raw, LoadOptions{})
	if err != nil {
		t.Fatalf("Load cross-message length fixture: %v", err)
	}
	if _, err := schema.Decode(mustHex(t, alphaFullWire), DecodeOptions{Context: alphaFullContext}); !IsCode(err, ErrUnsupportedRule) {
		t.Fatalf("decode cross-message length derivation = %v, want ErrUnsupportedRule", err)
	} else if !strings.Contains(err.Error(), "R-ALPHA-VARIANT-LENGTH") {
		t.Errorf("error does not identify the length rule: %v", err)
	}

	original := loadFixture(t)
	decoded, err := original.Decode(mustHex(t, alphaFullWire), DecodeOptions{Context: alphaFullContext})
	if err != nil {
		t.Fatalf("decode with original schema: %v", err)
	}
	message := cloneMessageForSchema(t, decoded.Message, schema)
	if _, err := schema.Encode(message, EncodeOptions{Context: alphaFullContext}); !IsCode(err, ErrUnsupportedRule) {
		t.Fatalf("encode cross-message length derivation = %v, want ErrUnsupportedRule", err)
	}
}

// TestCrossMessageConditionReferenceFailsClosed verifies that a condition
// operand naming a foreign message returns the explicit UNSUPPORTED_RULE error
// instead of guessing a same-named field in the current message.
func TestCrossMessageConditionReferenceFailsClosed(t *testing.T) {
	base := loadFixture(t)
	raw := mutateFixtureSchemaFileOption(t, base, func(meta protoreflect.Message) {
		rule := schemaRule(t, meta, "R-ALPHA-FEATURE")
		condition := rule.Mutable(dynamicField(t, rule, "condition")).Message()
		bindings := condition.Mutable(dynamicField(t, condition, "bindings")).List()
		binding := bindings.Get(0).Message()
		expression := binding.Mutable(dynamicField(t, binding, "expression")).Message()
		operand := expression.Mutable(dynamicField(t, expression, "operand")).Message()
		setDynamicEnum(t, operand, "kind", "NAS_CONDITION_OPERAND_KIND_FIELD_VALUE")
		setDynamicEnum(t, operand, "operator", "NAS_CONDITION_OPERATOR_EQUALS")
		operand.Clear(dynamicField(t, operand, "context_key"))
		operand.Mutable(dynamicField(t, operand, "integer_values")).List().Append(protoreflect.ValueOfInt64(1))
		field := operand.Mutable(dynamicField(t, operand, "field")).Message()
		setDynamicString(t, field, "message", "nascodec.test.v1.BetaMessage")
		setDynamicString(t, field, "field", "session_identity")
	})
	schema, err := Load(raw, LoadOptions{})
	if err != nil {
		t.Fatalf("Load cross-message condition fixture: %v", err)
	}
	if _, err := schema.Decode(mustHex(t, alphaFullWire), DecodeOptions{Context: alphaFullContext}); !IsCode(err, ErrUnsupportedRule) {
		t.Fatalf("decode cross-message condition = %v, want ErrUnsupportedRule", err)
	} else if !strings.Contains(err.Error(), "another message") {
		t.Errorf("error does not identify the cross-message condition: %v", err)
	}

	original := loadFixture(t)
	decoded, err := original.Decode(mustHex(t, alphaFullWire), DecodeOptions{Context: alphaFullContext})
	if err != nil {
		t.Fatalf("decode with original schema: %v", err)
	}
	message := cloneMessageForSchema(t, decoded.Message, schema)
	if _, err := schema.Encode(message, EncodeOptions{Context: alphaFullContext}); !IsCode(err, ErrUnsupportedRule) {
		t.Fatalf("encode cross-message condition = %v, want ErrUnsupportedRule", err)
	}
}

// cloneMessageForSchema transfers a ProtoBuf message between two loaded
// schemas' dynamic descriptors. ProtoBuf binary transfer is test plumbing only;
// the NAS encoder still receives a message described by the target schema.
func cloneMessageForSchema(t *testing.T, src proto.Message, dst *Schema) proto.Message {
	t.Helper()
	mt, ok := dst.MessageByFullName(src.ProtoReflect().Descriptor().FullName())
	if !ok {
		t.Fatalf("target schema has no message %s", src.ProtoReflect().Descriptor().FullName())
	}
	raw, err := proto.Marshal(src)
	if err != nil {
		t.Fatalf("marshal message clone: %v", err)
	}
	out := dynamicpb.NewMessage(mt.Desc)
	if err := proto.Unmarshal(raw, out); err != nil {
		t.Fatalf("unmarshal message clone: %v", err)
	}
	return out
}

// TestWrapperBytesAreNotPlainDispatch documents that the wrapper descriptor is
// not dispatchable. Its bytes happen to select no declared message type in this
// synthetic fixture; this is NOT protection detection. A caller must deliver
// plain NAS frames only.
func TestWrapperBytesAreNotPlainDispatch(t *testing.T) {
	schema := loadFramingFixture(t)
	if _, err := schema.Decode(mustHex(t, "7c010102030407aabb"), DecodeOptions{}); !IsCode(err, ErrUnknownMessageType) {
		t.Fatalf("wrapper bytes through plain Decode = %v, want ErrUnknownMessageType", err)
	}
}
