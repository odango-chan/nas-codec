//go:build phase2ediag

package nascodec

import "testing"

func TestPhase2EClassifyStage(t *testing.T) {
	cases := []struct {
		name string
		fn   string
		op   string
		want string
	}{
		{"post-parse", "github.com/odango-chan/nas-codec.(*Schema).walkMessageConditions", "DECODE", Phase2EStagePostParsePresence},
		{"encode-precheck", "github.com/odango-chan/nas-codec.(*Schema).validateMessageConditions", "ENCODE", Phase2EStageEncodePrecheck},
		{"conditional-block", "github.com/odango-chan/nas-codec.(*Schema).evaluateRuleForBlock", "DECODE", Phase2EStageConditionalBlock},
		{"oneof", "github.com/odango-chan/nas-codec.(*Schema).valueOneofSelectionRequired", "DECODE", Phase2EStageOneofDiscriminator},
		{"wire-decode", "github.com/odango-chan/nas-codec.(*Schema).decodeLayoutSteps", "DECODE", Phase2EStageWireDecode},
	}
	for _, tc := range cases {
		frames := []phase2eFrame{{Function: "github.com/odango-chan/nas-codec.(*evalContext).lookupContext"}, {Function: tc.fn}}
		got, _ := classifyPhase2EStage(frames, tc.op)
		if got != tc.want {
			t.Errorf("%s: stage = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestPhase2EDiagnosticPreservesDefaultAndFlagsIncompleteValidation(t *testing.T) {
	schema := loadFixture(t)
	wire := mustHex(t, alphaFullWire)

	_, err := schema.Decode(wire, DecodeOptions{})
	if !IsCode(err, ErrMissingContext) {
		t.Fatalf("production Decode without context = %v, want ErrMissingContext", err)
	}
	_, tracedErr, trace := DecodePhase2E(schema, wire, DecodeOptions{})
	if !IsCode(tracedErr, ErrMissingContext) {
		t.Fatalf("DecodePhase2E without context = %v, want ErrMissingContext", tracedErr)
	}
	if len(trace.Events) == 0 || trace.Events[0].Stage != Phase2EStagePostParsePresence {
		t.Fatalf("missing-context event = %+v, want a post-parse presence event", trace.Events)
	}

	research, err := DecodePhase2EResearch(schema, wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("research decode: %v", err)
	}
	if !research.WireComplete || !research.Recoverable || research.ValidationComplete {
		t.Fatalf("research flags = wire=%v recoverable=%v validated=%v, want wire=true recoverable=true validated=false",
			research.WireComplete, research.Recoverable, research.ValidationComplete)
	}
	if research.Decoded == nil || research.Decoded.Message == nil {
		t.Fatal("research decode did not return the complete ProtoBuf message")
	}
	if research.OtherError != "" {
		t.Fatalf("research decode unexpected other error: %s", research.OtherError)
	}

	decoded, err := schema.Decode(wire, DecodeOptions{Context: alphaFullContext})
	if err != nil {
		t.Fatalf("decode with context: %v", err)
	}
	if _, err := schema.Encode(decoded.Message, EncodeOptions{}); !IsCode(err, ErrMissingContext) {
		t.Fatalf("production Encode without context = %v, want ErrMissingContext", err)
	}
	_, tracedEncErr, encTrace := EncodePhase2E(schema, decoded.Message, EncodeOptions{})
	if !IsCode(tracedEncErr, ErrMissingContext) {
		t.Fatalf("EncodePhase2E without context = %v, want ErrMissingContext", tracedEncErr)
	}
	if len(encTrace.Events) == 0 || encTrace.Events[0].Stage != Phase2EStageEncodePrecheck {
		t.Fatalf("encode missing-context event = %+v, want an encode precheck event", encTrace.Events)
	}
}
