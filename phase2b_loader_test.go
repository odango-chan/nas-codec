package nascodec

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// TestRegistryV8IsNativeAndCannotBeExpanded verifies the D-01 gate: the engine
// implements only registry v8 and LoadOptions can narrow, never widen, that set.
func TestRegistryV8IsNativeAndCannotBeExpanded(t *testing.T) {
	if ContractRulesRegistryVersion != 8 {
		t.Fatalf("native registry version = %d, want 8", ContractRulesRegistryVersion)
	}
	base := loadFixture(t)
	data := fixtureBytes(t)
	for _, tc := range []struct {
		name string
		opts LoadOptions
		ok   bool
	}{
		{"default", LoadOptions{}, true},
		{"native v8", LoadOptions{SupportedRegistryVersions: []uint32{8}}, true},
		{"caller cannot enable v7", LoadOptions{SupportedRegistryVersions: []uint32{7}}, false},
		{"caller cannot enable v1", LoadOptions{SupportedRegistryVersions: []uint32{1}}, false},
		{"caller cannot enable v4", LoadOptions{SupportedRegistryVersions: []uint32{4}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Load(data, tc.opts)
			if tc.ok && err != nil {
				t.Fatalf("Load = %v, want success", err)
			}
			if !tc.ok && !IsCode(err, ErrUnsupportedRegistryVersion) {
				t.Fatalf("Load = %v, want ErrUnsupportedRegistryVersion", err)
			}
		})
	}

	_ = base
	raw := mutateFixtureSchemaFileOption(t, base, func(meta protoreflect.Message) {
		setDynamicUint32(t, meta, "rules_registry_version", 1)
	})
	if _, err := Load(raw, LoadOptions{}); !IsCode(err, ErrUnsupportedRegistryVersion) {
		t.Fatalf("descriptor declaring registry v1 with defaults = %v, want ErrUnsupportedRegistryVersion", err)
	}
	if _, err := Load(raw, LoadOptions{SupportedRegistryVersions: []uint32{1}}); !IsCode(err, ErrUnsupportedRegistryVersion) {
		t.Fatalf("descriptor declaring registry v1 with LoadOptions{1} = %v, want ErrUnsupportedRegistryVersion (the caller cannot expand native support)", err)
	}
}

// TestNasWireRoleIsRequiredAndChecked verifies D-03 role validation has no
// heuristic fallback and rejects an explicit role that contradicts metadata.
func TestNasWireRoleIsRequiredAndChecked(t *testing.T) {
	base := loadFixture(t)
	t.Run("missing role", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "extended_protocol_discriminator", func(meta protoreflect.Message) {
			setDynamicEnum(t, meta, "wire_role", "NAS_WIRE_ROLE_UNSPECIFIED")
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "wire_role") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR naming wire_role", err)
		}
	})
	t.Run("role contradicts metadata", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "message_type", func(meta protoreflect.Message) {
			setDynamicEnum(t, meta, "wire_role", "NAS_WIRE_ROLE_OPTIONAL_IE")
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "OPTIONAL_IE") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for role/metadata contradiction", err)
		}
	})
	t.Run("mandatory before later header", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "session_identity", func(meta protoreflect.Message) {
			setDynamicEnum(t, meta, "wire_role", "NAS_WIRE_ROLE_MANDATORY_IE")
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "does not follow all HEADER fields") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for a mandatory field before a later header", err)
		}
	})
	t.Run("decoder only is independent", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "extended_protocol_discriminator", func(meta protoreflect.Message) {
			setDynamicBool(t, meta, "decoder_only", true)
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "decoder-only") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for decoder_only with a wire role", err)
		}
	})
	t.Run("role on an IE value field", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaInfoValue", "mode", func(meta protoreflect.Message) {
			setDynamicEnum(t, meta, "wire_role", "NAS_WIRE_ROLE_HEADER")
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "wire_role") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for wire_role on an IE value field", err)
		}
	})
}

// TestDualCoordinateValidation verifies coordinates are checked against their
// own origin and capacity, overlaps are rejected, and the selector must be one
// octet at a byte boundary.
func TestDualCoordinateValidation(t *testing.T) {
	base := loadFixture(t)
	t.Run("value-part out of range", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaInfoValue", "mode", func(meta protoreflect.Message) {
			setDynamicUint32(t, meta, "bit_octet", 3)
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "outside the value-part capacity") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for a value-part out-of-range coordinate", err)
		}
	})
	t.Run("overlap", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaItem", "item_level", func(meta protoreflect.Message) {
			setDynamicUint32(t, meta, "bit_msb", 8)
			setDynamicUint32(t, meta, "bit_width", 4)
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "overlap") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for overlapping value-part coordinates", err)
		}
	})
	t.Run("selector alignment", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "message_type", func(meta protoreflect.Message) {
			setDynamicUint32(t, meta, "bit_octet", 4)
			setDynamicUint32(t, meta, "bit_msb", 8)
			setDynamicUint32(t, meta, "bit_width", 4)
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "selector") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for an unaligned selector", err)
		}
	})
}

// TestLoaderMetadataConsistency covers the structural metadata rules that make
// the wire role, framing, coordinate and version declarations agree with each
// other. Each case mutates the synthetic fixture in memory only.
func TestLoaderMetadataConsistency(t *testing.T) {
	base := loadFixture(t)
	t.Run("message schema version must match the schema file", func(t *testing.T) {
		raw := mutateFixtureMessageOption(t, base, "AlphaMessage", base.exts.message, func(meta protoreflect.Message) {
			setDynamicString(t, meta, "schema_version", "1.0.1")
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "schema_version") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR naming schema_version", err)
		}
	})
	t.Run("encoding order is one-based", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "extended_protocol_discriminator", func(meta protoreflect.Message) {
			setDynamicUint32(t, meta, "encoding_order", 0)
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "1-based") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for encoding_order 0", err)
		}
	})
	t.Run("optional IE cannot use a value-only format", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "alpha_feature", func(meta protoreflect.Message) {
			setDynamicEnum(t, meta, "format", "NAS_IE_FORMAT_LV")
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "OPTIONAL_IE") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for an IEI-bearing LV format", err)
		}
	})
	t.Run("mandatory V has no length indicator", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "extended_protocol_discriminator", func(meta protoreflect.Message) {
			setDynamicEnum(t, meta, "length_indicator", "NAS_LENGTH_INDICATOR_ONE_OCTET")
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "length_indicator") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for a V header with a length indicator", err)
		}
	})
	t.Run("IEI must fit its width", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "alpha_feature", func(meta protoreflect.Message) {
			setDynamicUint32(t, meta, "iei", 0x100)
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "does not fit") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for an oversized IEI", err)
		}
	})
	t.Run("four-bit IEI requires TV", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "alpha_half", func(meta protoreflect.Message) {
			setDynamicEnum(t, meta, "format", "NAS_IE_FORMAT_TLV")
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "four-bit") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for a half-octet IEI on TLV", err)
		}
	})
	t.Run("alternate IEI width must match the occurrence", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "AlphaMessage", "alpha_alt", func(meta protoreflect.Message) {
			alts := meta.Mutable(dynamicField(t, meta, "alternate_iei")).List()
			setDynamicUint32(t, alts.Get(0).Message(), "iei_width_bits", 4)
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "alternate IEI") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for an alternate IEI width mismatch", err)
		}
	})
	t.Run("fixed bit region stays in one octet", func(t *testing.T) {
		raw := mutateFixtureMessageOption(t, base, "AlphaInfoValue", base.exts.wire, func(meta protoreflect.Message) {
			regions := meta.Mutable(dynamicField(t, meta, "fixed_bit_regions")).List()
			setDynamicUint32(t, regions.Get(0).Message(), "bit_width", 2)
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "bit_msb") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for a fixed region crossing its octet", err)
		}
	})
	t.Run("fixed bit region value fits its width", func(t *testing.T) {
		raw := mutateFixtureMessageOption(t, base, "AlphaInfoValue", base.exts.wire, func(meta protoreflect.Message) {
			regions := meta.Mutable(dynamicField(t, meta, "fixed_bit_regions")).List()
			region := regions.Get(0).Message()
			region.Set(dynamicField(t, region, "value"), protoreflect.ValueOfUint64(2))
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "outside its") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for a fixed-region value overflow", err)
		}
	})
	t.Run("rule readiness must be classified", func(t *testing.T) {
		raw := mutateFixtureSchemaFileOption(t, base, func(meta protoreflect.Message) {
			rule := schemaRule(t, meta, "R-ALPHA-FEATURE")
			setDynamicEnum(t, rule, "readiness", "NAS_RULE_READINESS_UNSPECIFIED")
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "readiness") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for an unclassified rule", err)
		}
	})
}

// TestDetachedLayoutCycleIsRejected verifies that cycle detection is
// registry-wide; a cyclic layout that no message references is still invalid.
func TestDetachedLayoutCycleIsRejected(t *testing.T) {
	base := loadFixture(t)
	raw := mutateFixtureSchemaFileOption(t, base, func(meta protoreflect.Message) {
		appendSchemaRule(t, meta, "R-TEST-DETACHED-A", []string{"R-TEST-DETACHED-B"})
		appendSchemaRule(t, meta, "R-TEST-DETACHED-B", []string{"R-TEST-DETACHED-A"})
	})
	_, err := Load(raw, LoadOptions{})
	if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for a detached layout cycle", err)
	}
}

// TestEnvelopeStructure verifies generic envelope loading and malformed
// envelope rejection without any message-name special case.
func TestEnvelopeStructure(t *testing.T) {
	base := loadFixture(t)
	env, ok := base.MessageByFullName("nascodec.test.v1.SampleEnvelopeMessage")
	if !ok {
		t.Fatal("synthetic envelope message is not indexed")
	}
	if env.Envelope == nil {
		t.Fatal("synthetic envelope has no envelope metadata")
	}
	if len(env.Header) != 2 || len(env.Mandatory) != 1 || env.Mandatory[0].Desc.Name() != "payload" {
		t.Fatalf("envelope wire parts: header=%v mandatory=%v; want two header fields and payload in mandatory part", fieldNames(env.Header), fieldNames(env.Mandatory))
	}
	if env.Selector != nil {
		t.Fatal("an envelope must not be given a message_type_code selector")
	}
	if env.Meta.MessageTypeCode != 0 {
		t.Fatalf("envelope message_type_code = %d, want 0", env.Meta.MessageTypeCode)
	}
	if len(env.Envelope.Selector) != 2 || env.Envelope.OpaquePayload.Field != "payload" {
		t.Fatalf("unexpected parsed envelope selector/payload: %+v", env.Envelope)
	}

	t.Run("missing selector", func(t *testing.T) {
		raw := mutateFixtureMessageOption(t, base, "SampleEnvelopeMessage", base.exts.envelope, func(meta protoreflect.Message) {
			meta.Clear(dynamicField(t, meta, "selector"))
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "selector") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for an envelope without a selector", err)
		}
	})
	t.Run("selector unknown field", func(t *testing.T) {
		raw := mutateFixtureMessageOption(t, base, "SampleEnvelopeMessage", base.exts.envelope, func(meta protoreflect.Message) {
			terms := meta.Mutable(dynamicField(t, meta, "selector")).List()
			term := terms.Get(0).Message()
			ref := term.Mutable(dynamicField(t, term, "field")).Message()
			setDynamicString(t, ref, "field", "no_such_selector_field")
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "unknown field") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for an unresolved envelope selector", err)
		}
	})
	t.Run("missing opaque payload", func(t *testing.T) {
		raw := mutateFixtureMessageOption(t, base, "SampleEnvelopeMessage", base.exts.envelope, func(meta protoreflect.Message) {
			ref := meta.Mutable(dynamicField(t, meta, "opaque_payload")).Message()
			setDynamicString(t, ref, "field", "no_such_payload")
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "opaque payload") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for a missing opaque payload", err)
		}
	})
	t.Run("decoder-only payload without encoding order", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "SampleEnvelopeMessage", "payload", func(meta protoreflect.Message) {
			setDynamicBool(t, meta, "decoder_only", true)
			setDynamicEnum(t, meta, "wire_role", "NAS_WIRE_ROLE_UNSPECIFIED")
			meta.Clear(dynamicField(t, meta, "encoding_order"))
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "opaque payload") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR instead of panic", err)
		}
	})
	t.Run("decoder-only selector", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "SampleEnvelopeMessage", "security_header_type", func(meta protoreflect.Message) {
			setDynamicBool(t, meta, "decoder_only", true)
			setDynamicEnum(t, meta, "wire_role", "NAS_WIRE_ROLE_UNSPECIFIED")
			meta.Clear(dynamicField(t, meta, "encoding_order"))
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "selector field") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for a decoder-only selector", err)
		}
	})
	t.Run("integer-only enum selector", func(t *testing.T) {
		raw := mutateFixtureMessageOption(t, base, "SampleEnvelopeMessage", base.exts.envelope, func(meta protoreflect.Message) {
			term := meta.Mutable(dynamicField(t, meta, "selector")).List().Get(1).Message()
			term.Clear(dynamicField(t, term, "enum_values"))
			term.Mutable(dynamicField(t, term, "integer_values")).List().Append(protoreflect.ValueOfInt64(1))
		})
		if _, err := Load(raw, LoadOptions{}); err != nil {
			t.Fatalf("Load = %v, want success for declared numeric enum value", err)
		}
	})
	t.Run("enum selector overflow", func(t *testing.T) {
		raw := mutateFixtureMessageOption(t, base, "SampleEnvelopeMessage", base.exts.envelope, func(meta protoreflect.Message) {
			term := meta.Mutable(dynamicField(t, meta, "selector")).List().Get(1).Message()
			term.Mutable(dynamicField(t, term, "integer_values")).List().Append(protoreflect.ValueOfInt64(1<<32 + 1))
		})
		if _, err := Load(raw, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for enum overflow", err)
		}
	})
	for _, tc := range []struct {
		name string
		v    int64
		ok   bool
	}{
		{"uint32 selector valid", 255, true},
		{"uint32 selector exceeds wire width", 256, false},
		{"uint32 selector negative", -1, false},
		{"uint32 selector exceeds protobuf width", 1 << 32, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := mutateFixtureMessageOption(t, base, "SampleEnvelopeMessage", base.exts.envelope, func(meta protoreflect.Message) {
				term := meta.Mutable(dynamicField(t, meta, "selector")).List().Get(1).Message()
				term.Clear(dynamicField(t, term, "enum_values"))
				term.Mutable(dynamicField(t, term, "integer_values")).List().Append(protoreflect.ValueOfInt64(tc.v))
			})
			set := &descriptorpb.FileDescriptorSet{}
			if err := proto.Unmarshal(raw, set); err != nil {
				t.Fatal(err)
			}
			for _, file := range set.File {
				if file.GetName() != "testdata/schema/example.proto" {
					continue
				}
				msg := findDescriptorProto(t, file.MessageType, "SampleEnvelopeMessage")
				for _, fd := range msg.Field {
					if fd.GetName() == "security_header_type" {
						fd.Type = descriptorpb.FieldDescriptorProto_TYPE_UINT32.Enum()
						fd.TypeName = nil
					}
				}
			}
			raw, err := proto.Marshal(set)
			if err != nil {
				t.Fatal(err)
			}
			_, err = Load(raw, LoadOptions{})
			if tc.ok && err != nil {
				t.Fatalf("Load = %v, want success", err)
			}
			if !tc.ok && !IsCode(err, ErrInvalidDescriptor) {
				t.Fatalf("Load = %v, want INVALID_DESCRIPTOR", err)
			}
		})
	}
	t.Run("non-numeric selector", func(t *testing.T) {
		raw := mutateFixtureMessageOption(t, base, "SampleEnvelopeMessage", base.exts.envelope, func(meta protoreflect.Message) {
			term := meta.Mutable(dynamicField(t, meta, "selector")).List().Get(1).Message()
			ref := term.Mutable(dynamicField(t, term, "field")).Message()
			setDynamicString(t, ref, "field", "payload")
			term.Clear(dynamicField(t, term, "enum_values"))
			term.Mutable(dynamicField(t, term, "integer_values")).List().Append(protoreflect.ValueOfInt64(1))
		})
		if _, err := Load(raw, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for a bytes selector", err)
		}
	})
	t.Run("payload must have mandatory wire role", func(t *testing.T) {
		raw := mutateFixtureFieldOption(t, base, "SampleEnvelopeMessage", "payload", func(meta protoreflect.Message) {
			setDynamicEnum(t, meta, "wire_role", "NAS_WIRE_ROLE_HEADER")
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "MANDATORY_IE") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for envelope payload role", err)
		}
	})
	t.Run("envelope must not have message_type_code", func(t *testing.T) {
		raw := mutateFixtureMessageOption(t, base, "SampleEnvelopeMessage", base.exts.message, func(meta protoreflect.Message) {
			setDynamicUint32(t, meta, "message_type_code", 0xE9)
		})
		_, err := Load(raw, LoadOptions{})
		if !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "message_type_code") {
			t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for an envelope that declares a message_type_code", err)
		}
	})
}

// TestRuleFieldReferenceIsValidatedAndRetained verifies the Loader resolves and
// retains complete NasFieldReference values instead of ignoring or reducing
// them to a string map.
func TestRuleFieldReferenceIsValidatedAndRetained(t *testing.T) {
	base := loadFixture(t)
	r, ok := base.Rule("R-ALPHA-FEATURE")
	if !ok {
		t.Fatal("R-ALPHA-FEATURE is missing")
	}
	if r.Condition == nil || len(r.Condition.Bindings) == 0 {
		t.Fatal("R-ALPHA-FEATURE has no condition binding")
	}
	ref := r.Condition.Bindings[0].Field
	if ref.Message != "nascodec.test.v1.AlphaMessage" || ref.Field != "alpha_feature" {
		t.Fatalf("retained reference = %+v, want message+field intact", ref)
	}

	raw := mutateFixtureSchemaFileOption(t, base, func(meta protoreflect.Message) {
		rule := schemaRule(t, meta, "R-ALPHA-FEATURE")
		condition := rule.Mutable(dynamicField(t, rule, "condition")).Message()
		bindings := condition.Mutable(dynamicField(t, condition, "bindings")).List()
		binding := bindings.Get(0).Message()
		field := binding.Mutable(dynamicField(t, binding, "field")).Message()
		setDynamicString(t, field, "message", "nascodec.test.v1.NoSuchMessage")
	})
	if _, err := Load(raw, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) || !strings.Contains(err.Error(), "NoSuchMessage") {
		t.Fatalf("Load = %v, want INVALID_DESCRIPTOR for an unresolved field reference", err)
	}
}

// TestLoadErrorIsDeterministic verifies the Loader reports the same first
// structural blocker on repeated loads of the same descriptor, independent of
// map/file iteration order.
func TestLoadErrorIsDeterministic(t *testing.T) {
	base := loadFixture(t)
	raw := mutateFixtureFieldOption(t, base, "BetaMessage", "beta_info", func(meta protoreflect.Message) {
		setDynamicEnum(t, meta, "wire_role", "NAS_WIRE_ROLE_UNSPECIFIED")
	})
	var first string
	for i := 0; i < 25; i++ {
		_, err := Load(raw, LoadOptions{})
		if err == nil {
			t.Fatal("Load unexpectedly succeeded")
		}
		if i == 0 {
			first = err.Error()
			continue
		}
		if got := err.Error(); got != first {
			t.Fatalf("Load error changed between runs:\nfirst: %s\nlater: %s", first, got)
		}
	}
}

func fieldNames(fields []*Field) []string {
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		out = append(out, string(f.Desc.Name()))
	}
	return out
}

func mutateFixtureMessageOption(t *testing.T, base *Schema, messageName string, ext protoreflect.ExtensionDescriptor, mutate func(meta protoreflect.Message)) []byte {
	t.Helper()
	set := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(fixtureBytes(t), set); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}
	var file *descriptorpb.FileDescriptorProto
	for _, f := range set.File {
		if f.GetName() == "testdata/schema/example.proto" {
			file = f
			break
		}
	}
	if file == nil {
		t.Fatal("fixture schema file is missing")
	}
	msg := findDescriptorProto(t, file.MessageType, messageName)
	meta, ok, err := decodeOption(msg.GetOptions(), ext)
	if err != nil || !ok {
		t.Fatalf("decode message option: found=%v err=%v", ok, err)
	}
	mutate(meta)
	payload, err := proto.Marshal(meta.Interface())
	if err != nil {
		t.Fatalf("marshal modified message option: %v", err)
	}
	unknown := msg.GetOptions().ProtoReflect().GetUnknown()
	unknown, err = replaceExtension(unknown, protowire.Number(ext.Number()), payload)
	if err != nil {
		t.Fatalf("replace message option: %v", err)
	}
	msg.GetOptions().ProtoReflect().SetUnknown(unknown)
	raw, err := proto.Marshal(set)
	if err != nil {
		t.Fatalf("marshal modified descriptor set: %v", err)
	}
	return raw
}

func findDescriptorProto(t *testing.T, messages []*descriptorpb.DescriptorProto, name string) *descriptorpb.DescriptorProto {
	t.Helper()
	for _, msg := range messages {
		if msg.GetName() == name {
			return msg
		}
		if found := findNestedMessage(msg.NestedType, name); found != nil {
			return found
		}
	}
	t.Fatalf("fixture message %s is missing", name)
	return nil
}

func findNestedMessage(messages []*descriptorpb.DescriptorProto, name string) *descriptorpb.DescriptorProto {
	for _, msg := range messages {
		if msg.GetName() == name {
			return msg
		}
		if found := findNestedMessage(msg.NestedType, name); found != nil {
			return found
		}
	}
	return nil
}

func setDynamicUint32(t *testing.T, msg protoreflect.Message, name string, value uint32) {
	t.Helper()
	msg.Set(dynamicField(t, msg, name), protoreflect.ValueOfUint32(value))
}

func setDynamicBool(t *testing.T, msg protoreflect.Message, name string, value bool) {
	t.Helper()
	msg.Set(dynamicField(t, msg, name), protoreflect.ValueOfBool(value))
}
