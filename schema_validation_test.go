package nascodec

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

// These tests derive invalid descriptor sets from the committed synthetic
// fixture in memory. They add rules and nested rule references to the fixture's
// file option and check that Load rejects the result with ErrInvalidDescriptor;
// the committed fixture itself is never modified.

// TestLoadRejectsInvalidNestedRuleReference verifies that a rule reference that
// is nested inside an element layout is validated during Load, not lazily on the
// first Decode/Encode call.
func TestLoadRejectsInvalidNestedRuleReference(t *testing.T) {
	base := loadFixture(t)
	cases := []struct {
		name string
		ref  string
	}{
		// No rule with this id is registered.
		{"missing rule", "R-MISSING-NESTED"},
		// The rule exists but its registered kind is COUNT, not ELEMENT_LAYOUT.
		{"wrong-kind rule", "R-ALPHA-ITEM-COUNT"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := mutateFixtureSchemaFileOption(t, base, func(meta protoreflect.Message) {
				appendStepToSchemaRule(t, meta, "R-ALPHA-ITEM-LAYOUT", tc.ref)
			})
			_, err := Load(raw, LoadOptions{})
			if !IsCode(err, ErrInvalidDescriptor) {
				t.Fatalf("Load = %v, want ErrInvalidDescriptor", err)
			}
			if !strings.Contains(err.Error(), tc.ref) {
				t.Errorf("Load error does not name the invalid reference %q: %v", tc.ref, err)
			}
		})
	}
}

// TestLoadRejectsElementLayoutReferenceCycles verifies deterministic rejection
// of self-references and mutual A->B->A references between element-layout rules.
func TestLoadRejectsElementLayoutReferenceCycles(t *testing.T) {
	base := loadFixture(t)
	cases := []struct {
		name   string
		mutate func(t *testing.T, meta protoreflect.Message)
	}{
		{
			name: "self reference",
			mutate: func(t *testing.T, meta protoreflect.Message) {
				appendSchemaRule(t, meta, "R-TEST-SELF", []string{"R-TEST-SELF"})
				appendStepToSchemaRule(t, meta, "R-ALPHA-ITEM-LAYOUT", "R-TEST-SELF")
			},
		},
		{
			name: "mutual reference",
			mutate: func(t *testing.T, meta protoreflect.Message) {
				appendSchemaRule(t, meta, "R-TEST-CYCLE-A", []string{"R-TEST-CYCLE-B"})
				appendSchemaRule(t, meta, "R-TEST-CYCLE-B", []string{"R-TEST-CYCLE-A"})
				appendStepToSchemaRule(t, meta, "R-ALPHA-ITEM-LAYOUT", "R-TEST-CYCLE-A")
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := mutateFixtureSchemaFileOption(t, base, func(meta protoreflect.Message) { tc.mutate(t, meta) })
			_, err := Load(raw, LoadOptions{})
			if !IsCode(err, ErrInvalidDescriptor) {
				t.Fatalf("Load = %v, want ErrInvalidDescriptor", err)
			}
			if !strings.Contains(err.Error(), "cycle") {
				t.Errorf("Load error does not report a reference cycle: %v", err)
			}
		})
	}
}

// TestLoadAllowsElementLayoutRuleReuse verifies that the cycle guard does not
// reject legitimate reuse: one shared layout rule reachable from two different
// layouts must still load.
func TestLoadAllowsElementLayoutRuleReuse(t *testing.T) {
	base := loadFixture(t)
	raw := mutateFixtureSchemaFileOption(t, base, func(meta protoreflect.Message) {
		appendSchemaRule(t, meta, "R-TEST-SHARED", nil)
		appendSchemaRule(t, meta, "R-TEST-REUSE-A", []string{"R-TEST-SHARED"})
		appendSchemaRule(t, meta, "R-TEST-REUSE-B", []string{"R-TEST-SHARED"})
		appendStepToSchemaRule(t, meta, "R-ALPHA-ITEM-LAYOUT", "R-TEST-REUSE-A")
		appendStepToSchemaRule(t, meta, "R-ALPHA-VARIANT-LAYOUT", "R-TEST-REUSE-B")
	})
	schema, err := Load(raw, LoadOptions{})
	if err != nil {
		t.Fatalf("Load of a descriptor set with legitimate rule reuse: %v", err)
	}
	for _, id := range []string{"R-TEST-SHARED", "R-TEST-REUSE-A", "R-TEST-REUSE-B"} {
		if _, ok := schema.Rule(id); !ok {
			t.Errorf("rule %q was not registered", id)
		}
	}
}

// mutateFixtureSchemaFileOption returns a copy of the committed fixture
// descriptor set with the synthetic schema file's (nas_file) option modified in
// memory.
func mutateFixtureSchemaFileOption(t *testing.T, base *Schema, mutate func(meta protoreflect.Message)) []byte {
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
	meta, ok, err := decodeOption(schemaFile.GetOptions(), base.exts.file)
	if err != nil || !ok {
		t.Fatalf("decode fixture file option: found=%v err=%v", ok, err)
	}
	mutate(meta)
	payload, err := proto.Marshal(meta.Interface())
	if err != nil {
		t.Fatalf("marshal modified file option: %v", err)
	}
	unknown := schemaFile.GetOptions().ProtoReflect().GetUnknown()
	unknown, err = replaceExtension(unknown, protowire.Number(base.exts.file.Number()), payload)
	if err != nil {
		t.Fatalf("replace file option: %v", err)
	}
	schemaFile.GetOptions().ProtoReflect().SetUnknown(unknown)
	raw, err := proto.Marshal(set)
	if err != nil {
		t.Fatalf("marshal modified descriptor set: %v", err)
	}
	return raw
}

// appendSchemaRule appends one synthetic executable element-layout rule with the
// given nested element-layout references.
func appendSchemaRule(t *testing.T, meta protoreflect.Message, id string, refs []string) {
	t.Helper()
	rulesField := schemaRulesField(t, meta)
	rules := meta.Mutable(rulesField).List()
	rule := dynamicpb.NewMessage(rulesField.Message())
	rules.Append(protoreflect.ValueOfMessage(rule))

	setDynamicString(t, rule, "id", id)
	setDynamicString(t, rule, "spec_ref", "synthetic test modification")
	setDynamicString(t, rule, "summary", "synthetic test modification")
	setDynamicEnum(t, rule, "kind", "NAS_RULE_KIND_ELEMENT_LAYOUT")
	setDynamicEnum(t, rule, "readiness", "NAS_RULE_READINESS_EXECUTABLE")

	layoutField := dynamicField(t, rule, "element_layout")
	layout := rule.Mutable(layoutField).Message()
	if len(refs) == 0 {
		appendLayoutStep(t, layout, "")
		return
	}
	for _, ref := range refs {
		appendLayoutStep(t, layout, ref)
	}
}

// appendStepToSchemaRule appends one nested element-layout reference to an
// existing schema rule.
func appendStepToSchemaRule(t *testing.T, meta protoreflect.Message, ruleID, ref string) {
	t.Helper()
	rule := schemaRule(t, meta, ruleID)
	layoutField := dynamicField(t, rule, "element_layout")
	layout := rule.Mutable(layoutField).Message()
	appendLayoutStep(t, layout, ref)
}

// appendLayoutStep appends one layout step with an explicit end-terminal kind
// and, when ref is not empty, a nested element-layout rule reference.
func appendLayoutStep(t *testing.T, layout protoreflect.Message, ref string) {
	t.Helper()
	stepsField := dynamicField(t, layout, "steps")
	steps := layout.Mutable(stepsField).List()
	step := dynamicpb.NewMessage(stepsField.Message())
	steps.Append(protoreflect.ValueOfMessage(step))

	setDynamicEnum(t, step, "kind", "NAS_LAYOUT_STEP_KIND_END")
	if ref != "" {
		setDynamicString(t, step, "element_layout_rule_id", ref)
	}
}

// schemaRulesField returns the repeated rules field of the file option.
func schemaRulesField(t *testing.T, meta protoreflect.Message) protoreflect.FieldDescriptor {
	t.Helper()
	return dynamicField(t, meta, "rules")
}

// schemaRule returns the rules list element with the given id.
func schemaRule(t *testing.T, meta protoreflect.Message, id string) protoreflect.Message {
	t.Helper()
	rules := meta.Mutable(schemaRulesField(t, meta)).List()
	for i := 0; i < rules.Len(); i++ {
		rule := rules.Get(i).Message()
		if dynamicString(t, rule, "id") == id {
			return rule
		}
	}
	t.Fatalf("fixture rule %q is missing", id)
	return nil
}

func dynamicField(t *testing.T, msg protoreflect.Message, name string) protoreflect.FieldDescriptor {
	t.Helper()
	field := msg.Descriptor().Fields().ByName(protoreflect.Name(name))
	if field == nil {
		t.Fatalf("descriptor %s has no field %q", msg.Descriptor().FullName(), name)
	}
	return field
}

func dynamicString(t *testing.T, msg protoreflect.Message, name string) string {
	t.Helper()
	return msg.Get(dynamicField(t, msg, name)).String()
}

func setDynamicString(t *testing.T, msg protoreflect.Message, name, value string) {
	t.Helper()
	msg.Set(dynamicField(t, msg, name), protoreflect.ValueOfString(value))
}

func setDynamicEnum(t *testing.T, msg protoreflect.Message, name, valueName string) {
	t.Helper()
	field := dynamicField(t, msg, name)
	value := field.Enum().Values().ByName(protoreflect.Name(valueName))
	if value == nil {
		t.Fatalf("enum %s has no value %q", field.Enum().FullName(), valueName)
	}
	msg.Set(field, protoreflect.ValueOfEnum(value.Number()))
}
