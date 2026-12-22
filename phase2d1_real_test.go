package nascodec

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"google.golang.org/protobuf/proto"
)

const phase2d1VectorManifestPath = "testdata/vectors/phase2d1.json"

type phase2d1VectorManifest struct {
	Format string `json:"format"`
	Schema struct {
		SchemaVersion        string `json:"schema_version"`
		RulesRegistryVersion uint32 `json:"rules_registry_version"`
		DescriptorSHA256     string `json:"descriptor_sha256"`
		NASMessages          int    `json:"nas_messages"`
		Rules                int    `json:"rules"`
	} `json:"schema"`
	Vectors []phase2d1Vector `json:"vectors"`
}

type phase2d1Vector struct {
	ID              string          `json:"id"`
	Source          string          `json:"source"`
	Revision        string          `json:"revision"`
	SourcePath      string          `json:"source_path"`
	License         string          `json:"license"`
	WireHex         string          `json:"wire_hex"`
	Expect          string          `json:"expect"`
	Message         string          `json:"message"`
	Context         map[string]bool `json:"context"`
	StrictRoundTrip bool            `json:"strict_round_trip"`
	Error           ErrorCode       `json:"error"`
	ExpectedRuleID  string          `json:"expected_rule_id"`
	Note            string          `json:"note"`
}

// TestPhase2D1FormalDescriptorFacts checks the real ca-schemas DescriptorSet,
// not a synthetic fixture, for the LENGTH_WIDTH declarations, the
// cross-message condition reference and the formal absence of sequence
// operands. The descriptor is external and the test is skipped without it.
func TestPhase2D1FormalDescriptorFacts(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}

	for _, tc := range []struct {
		id         string
		cases      int
		defaultVal int32
	}{
		{"R-EPCO-PROTOCOL-OPTION-LENGTH-WIDTH", 0, lengthIndicatorOne},
		{"R-EPCO-CONTAINER-LENGTH-WIDTH", 16, lengthIndicatorOne},
		{"R-SERVICE-LEVEL-AA-PARAMETER-LENGTH-WIDTH", 7, lengthIndicatorOne},
	} {
		rule, ok := schema.Rule(tc.id)
		if !ok {
			t.Fatalf("formal descriptor has no rule %s", tc.id)
		}
		if rule.Kind != ruleKindLengthWidth {
			t.Errorf("rule %s kind = %d, want LENGTH_WIDTH", tc.id, rule.Kind)
		}
		if rule.LengthWidth == nil {
			t.Fatalf("rule %s has no decoded length-width payload", tc.id)
		}
		if rule.LengthWidth.DefaultWidth != tc.defaultVal {
			t.Errorf("rule %s default width = %d, want %d", tc.id, rule.LengthWidth.DefaultWidth, tc.defaultVal)
		}
		if got := len(rule.LengthWidth.Cases); got != tc.cases {
			t.Errorf("rule %s case count = %d, want %d", tc.id, got, tc.cases)
		}
	}
	if rule, _ := schema.Rule("R-SERVICE-LEVEL-AA-PARAMETER-LENGTH-WIDTH"); rule != nil {
		foundNone := false
		for _, c := range rule.LengthWidth.Cases {
			if c.Width == lengthIndicatorNone {
				foundNone = true
			}
		}
		if !foundNone {
			t.Error("formal Service-level-AA length-width rule has no NONE case")
		}
	}

	if got := countSequenceConditionOperands(schema); got != 0 {
		t.Errorf("formal descriptor has %d sequence operands, want 0 (the engine keeps them explicitly unsupported)", got)
	}

	rule, ok := schema.Rule("R-PDUSESSMODREJ-BACK-OFF-TIMER-VALUE")
	if !ok || rule.Condition == nil {
		t.Fatal("formal cross-message condition rule R-PDUSESSMODREJ-BACK-OFF-TIMER-VALUE is missing")
	}
	foundReference := false
	for _, binding := range rule.Condition.Bindings {
		var operands []*ConditionOperand
		collectConditionOperands(binding.Expr, &operands)
		for _, op := range operands {
			if op.Field.Message == "ca.protocol.nas.v1.FiveGsmCause" && op.Field.Field == "cause" {
				foundReference = true
			}
		}
	}
	if !foundReference {
		t.Error("formal cross-message condition rule does not reference FiveGsmCause.cause as expected")
	}
}

func countSequenceConditionOperands(schema *Schema) int {
	count := 0
	for _, rule := range schema.Rules() {
		if rule.Condition == nil {
			continue
		}
		for _, binding := range rule.Condition.Bindings {
			var operands []*ConditionOperand
			collectConditionOperands(binding.Expr, &operands)
			for _, op := range operands {
				if op.Kind == operandKindSequencePredecessor || op.Kind == operandKindSequenceSuccessor {
					count++
				}
			}
		}
	}
	return count
}

func collectConditionOperands(expr *ConditionExpr, out *[]*ConditionOperand) {
	if expr == nil {
		return
	}
	if expr.Operand != nil {
		*out = append(*out, expr.Operand)
	}
	for _, child := range expr.AllOf {
		collectConditionOperands(child, out)
	}
	for _, child := range expr.AnyOf {
		collectConditionOperands(child, out)
	}
	collectConditionOperands(expr.Not, out)
}

// TestPhase2D1RealVectors runs public-source NAS vectors against the formal
// ca-schemas DescriptorSet. Accepted vectors are checked for byte-identical
// round trips; rejected vectors pin the exact expected error.
func TestPhase2D1RealVectors(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	raw, err := os.ReadFile(phase2d1VectorManifestPath)
	if err != nil {
		t.Fatalf("read vector manifest: %v", err)
	}
	var manifest phase2d1VectorManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("parse vector manifest: %v", err)
	}
	if manifest.Format != "nas-codec phase2d1 vector manifest v1" {
		t.Fatalf("unexpected vector manifest format %q", manifest.Format)
	}
	if schema.DescriptorSHA256() != manifest.Schema.DescriptorSHA256 ||
		schema.SchemaVersion() != manifest.Schema.SchemaVersion ||
		schema.RulesRegistryVersion() != manifest.Schema.RulesRegistryVersion ||
		len(schema.Messages()) != manifest.Schema.NASMessages ||
		len(schema.Rules()) != manifest.Schema.Rules {
		t.Fatalf("vector manifest schema identity does not match the loaded descriptor: sha=%s version=%s registry=%d messages=%d rules=%d",
			schema.DescriptorSHA256(), schema.SchemaVersion(), schema.RulesRegistryVersion(), len(schema.Messages()), len(schema.Rules()))
	}

	for _, vector := range manifest.Vectors {
		vector := vector
		t.Run(vector.ID, func(t *testing.T) {
			for _, field := range []struct {
				name  string
				value string
			}{
				{"source", vector.Source},
				{"revision", vector.Revision},
				{"source_path", vector.SourcePath},
				{"license", vector.License},
			} {
				if field.value == "" {
					t.Errorf("vector does not record %s", field.name)
				}
			}
			wire, err := hex.DecodeString(vector.WireHex)
			if err != nil {
				t.Fatalf("invalid vector hex: %v", err)
			}
			decoded, err := schema.Decode(wire, DecodeOptions{Context: vector.Context})
			switch vector.Expect {
			case "accept":
				if err != nil {
					t.Fatalf("decode rejected the vector: %v", err)
				}
				if got := string(decoded.MessageType.Desc.FullName()); got != vector.Message {
					t.Errorf("decoded message = %s, want %s", got, vector.Message)
				}
				encoded, err := schema.Encode(decoded.Message, EncodeOptions{Context: vector.Context})
				if err != nil {
					t.Fatalf("encode failed after a successful decode: %v", err)
				}
				if vector.StrictRoundTrip {
					if !bytes.Equal(encoded, wire) {
						t.Errorf("round trip = %x, want %x", encoded, wire)
					}
					return
				}
				again, err := schema.Decode(encoded, DecodeOptions{Context: vector.Context})
				if err != nil {
					t.Fatalf("decode of the canonical encoding failed: %v", err)
				}
				if !proto.Equal(decoded.Message, again.Message) {
					t.Error("canonical re-encoding changed the ProtoBuf value")
				}
			case "reject":
				if err == nil {
					t.Fatal("decode unexpectedly accepted a vector marked reject")
				}
				if !IsCode(err, vector.Error) {
					t.Errorf("decode error = %v, want code %s", err, vector.Error)
				}
				if vector.ExpectedRuleID != "" {
					var engineErr *Error
					if !errors.As(err, &engineErr) {
						t.Fatalf("error is not a structured engine error: %v", err)
					}
					if engineErr.RuleID != vector.ExpectedRuleID {
						t.Errorf("error rule id = %q, want %q", engineErr.RuleID, vector.ExpectedRuleID)
					}
				}
			default:
				t.Fatalf("unknown vector expectation %q", vector.Expect)
			}
		})
	}
}
