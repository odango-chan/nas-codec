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

const phase2cVectorManifestPath = "testdata/vectors/phase2c.json"

type phase2cVectorManifest struct {
	Format string `json:"format"`
	Schema struct {
		SchemaVersion        string `json:"schema_version"`
		RulesRegistryVersion uint32 `json:"rules_registry_version"`
		DescriptorSHA256     string `json:"descriptor_sha256"`
		NASMessages          int    `json:"nas_messages"`
		Rules                int    `json:"rules"`
	} `json:"schema"`
	Vectors []phase2cVector `json:"vectors"`
}

type phase2cVector struct {
	ID              string          `json:"id"`
	Source          string          `json:"source"`
	SourcePath      string          `json:"source_path"`
	WireHex         string          `json:"wire_hex"`
	Expect          string          `json:"expect"`
	Message         string          `json:"message"`
	Context         map[string]bool `json:"context"`
	StrictRoundTrip bool            `json:"strict_round_trip"`
	Error           ErrorCode       `json:"error"`
	ExpectedRuleID  string          `json:"expected_rule_id"`
	Note            string          `json:"note"`
}

// TestPhase2CRealVectors runs the committed public-source vectors against the
// complete ca-schemas descriptor. The descriptor is external to this repository;
// when it is not provisioned the test is skipped and is never reported as a
// successful run.
func TestPhase2CRealVectors(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	raw, err := os.ReadFile(phase2cVectorManifestPath)
	if err != nil {
		t.Fatalf("read vector manifest: %v", err)
	}
	var manifest phase2cVectorManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("parse vector manifest: %v", err)
	}
	if manifest.Format != "nas-codec phase2c vector manifest v1" {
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
