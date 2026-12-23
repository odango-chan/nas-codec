package nascodec

import (
	"bytes"
	"errors"
	"sync"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

type phase2f1ErrorFingerprint struct {
	code       ErrorCode
	offset     int
	field      string
	rule       string
	contextKey string
	messageTy  string
	text       string
}

func phase2f1Fingerprint(err error) phase2f1ErrorFingerprint {
	if err == nil {
		return phase2f1ErrorFingerprint{code: "<nil>"}
	}
	var engineErr *Error
	if !errors.As(err, &engineErr) {
		return phase2f1ErrorFingerprint{code: "<non-engine>", text: err.Error()}
	}
	return phase2f1ErrorFingerprint{
		code:       engineErr.Code,
		offset:     engineErr.Offset,
		field:      engineErr.Field,
		rule:       engineErr.RuleID,
		contextKey: engineErr.ContextKey,
		messageTy:  engineErr.MessageTy,
		text:       engineErr.Error(),
	}
}

func phase2f1RequireSameError(t *testing.T, got, want error) {
	t.Helper()
	gotFP := phase2f1Fingerprint(got)
	wantFP := phase2f1Fingerprint(want)
	if gotFP != wantFP {
		t.Fatalf("error = %+v, want %+v", gotFP, wantFP)
	}
}

// TestPhase2F1ParseStopsBeforePostParseValidation verifies that a structurally
// complete message parses while a purely semantic context condition is left for
// Validate.
func TestPhase2F1ParseStopsBeforePostParseValidation(t *testing.T) {
	schema := loadFixture(t)
	wire := mustHex(t, alphaFullWire)

	parsed, err := schema.Parse(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("Parse without context: %v", err)
	}
	if parsed == nil || parsed.Message() == nil {
		t.Fatal("Parse returned no message snapshot")
	}
	if got, want := parsed.Wire(), wire; !bytes.Equal(got, want) {
		t.Errorf("Parsed.Wire = %x, want %x", got, want)
	}
	if got, want := parsed.MessageType().Meta.Name, "SAMPLE ALPHA REQUEST"; got != want {
		t.Errorf("Parsed.MessageType = %q, want %q", got, want)
	}
	if got := parsed.Schema(); got != schema {
		t.Error("Parsed.Schema is not the parsing Schema")
	}
	if got, want := parsed.DescriptorSHA256(), schema.DescriptorSHA256(); got != want {
		t.Errorf("Parsed.DescriptorSHA256 = %q, want %q", got, want)
	}
	if got, want := parsed.SchemaVersion(), schema.SchemaVersion(); got != want {
		t.Errorf("Parsed.SchemaVersion = %q, want %q", got, want)
	}
	if got, want := parsed.RulesRegistryVersion(), schema.RulesRegistryVersion(); got != want {
		t.Errorf("Parsed.RulesRegistryVersion = %d, want %d", got, want)
	}

	err = schema.Validate(parsed, DecodeOptions{})
	if !IsCode(err, ErrMissingContext) {
		t.Fatalf("Validate without context = %v, want ErrMissingContext", err)
	}
	var engineErr *Error
	if !errors.As(err, &engineErr) || engineErr.ContextKey != alphaFullContextKey {
		t.Fatalf("Validate missing-context error = %+v, want context key %q", err, alphaFullContextKey)
	}
}

// TestPhase2F1ParseLeavesRequiredPresenceForValidate verifies that the same
// post-parse condition is also a MISSING_MANDATORY failure when the caller
// context requires a field that the wire does not carry, and that Parse itself
// still succeeds.
func TestPhase2F1ParseLeavesRequiredPresenceForValidate(t *testing.T) {
	schema := loadFixture(t)
	wire := mustHex(t, "7e0601e12102ac2a")

	parsed, err := schema.Parse(wire, DecodeOptions{Context: alphaFullContext})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	err = schema.Validate(parsed, DecodeOptions{})
	p2d2bRequireCode(t, err, ErrMissingMandatory, "R-ALPHA-FEATURE", "alpha_feature",
		"nascodec.test.v1.AlphaMessage")
}

// TestPhase2F1ValidateWithSupplementaryContext verifies that a caller can
// supply context after Parse, that a wrong value is an explicit condition
// violation, and that a supplied map is not retained by the snapshot.
func TestPhase2F1ValidateWithSupplementaryContext(t *testing.T) {
	schema := loadFixture(t)
	wire := mustHex(t, alphaFullWire)
	parsed, err := schema.Parse(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if err := schema.Validate(parsed, DecodeOptions{Context: alphaFullContext}); err != nil {
		t.Fatalf("Validate with supplementary correct context: %v", err)
	}
	err = schema.Validate(parsed, DecodeOptions{Context: alphaNoFeatureContext})
	if !IsCode(err, ErrConditionViolation) {
		t.Fatalf("Validate with contradictory context = %v, want ErrConditionViolation", err)
	}
	p2d2bRequireCode(t, err, ErrConditionViolation, "R-ALPHA-FEATURE", "alpha_feature",
		"nascodec.test.v1.AlphaMessage")
	// The successful and failed validations used a per-call context merge; the
	// snapshot is unchanged, so a later validation without context still reports
	// the missing key instead of having inherited a result.
	if err := schema.Validate(parsed, DecodeOptions{}); !IsCode(err, ErrMissingContext) {
		t.Fatalf("Validate after supplementary calls = %v, want ErrMissingContext", err)
	}
}

// TestPhase2F1ValidateFalseAndMissingContextAreDifferent verifies that a false
// caller decision is evaluated (and can violate a rule) whereas a missing key
// remains incomplete validation.
func TestPhase2F1ValidateFalseAndMissingContextAreDifferent(t *testing.T) {
	schema := loadFixture(t)
	wire := mustHex(t, alphaFullWire)

	missing, err := schema.Parse(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("Parse with missing context: %v", err)
	}
	if err := schema.Validate(missing, DecodeOptions{}); !IsCode(err, ErrMissingContext) {
		t.Fatalf("Validate with missing context = %v, want ErrMissingContext", err)
	}

	falseCtx := map[string]bool{
		alphaFullContextKey:     false,
		"sample_feature_forced": true,
	}
	falseParsed, err := schema.Parse(wire, DecodeOptions{Context: falseCtx})
	if err != nil {
		t.Fatalf("Parse with false context: %v", err)
	}
	err = schema.Validate(falseParsed, DecodeOptions{})
	if !IsCode(err, ErrConditionViolation) {
		t.Fatalf("Validate with false context = %v, want ErrConditionViolation", err)
	}
	if IsCode(err, ErrMissingContext) {
		t.Fatalf("a false context value was treated as a missing key: %v", err)
	}
}

// TestPhase2F1ValidateContextConflict verifies the parse-time snapshot rule for
// a conflicting value and the allowed addition of a new key.
func TestPhase2F1ValidateContextConflict(t *testing.T) {
	schema := loadFixture(t)
	wire := mustHex(t, alphaFullWire)
	parsed, err := schema.Parse(wire, DecodeOptions{Context: alphaFullContext})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if err := schema.Validate(parsed, DecodeOptions{Context: alphaFullContext}); err != nil {
		t.Fatalf("Validate with the same context: %v", err)
	}
	err = schema.Validate(parsed, DecodeOptions{Context: map[string]bool{alphaFullContextKey: false}})
	if !IsCode(err, ErrContextConflict) {
		t.Fatalf("Validate with conflicting context = %v, want ErrContextConflict", err)
	}
	var engineErr *Error
	if !errors.As(err, &engineErr) || engineErr.ContextKey != alphaFullContextKey {
		t.Fatalf("context conflict error = %+v, want context key %q", err, alphaFullContextKey)
	}

	// Adding a new key is allowed; the parse-time key keeps its value.
	noCtxParsed, err := schema.Parse(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("Parse without context: %v", err)
	}
	if err := schema.Validate(noCtxParsed, DecodeOptions{Context: alphaFullContext}); err != nil {
		t.Fatalf("Validate with added context: %v", err)
	}
}

// TestPhase2F1ValidateRejectsInvalidSnapshots covers nil, zero, cross-schema
// and message-type-inconsistent snapshots.
func TestPhase2F1ValidateRejectsInvalidSnapshots(t *testing.T) {
	first := loadFixture(t)
	second := loadFixture(t)
	wire := mustHex(t, alphaFullWire)
	parsed, err := first.Parse(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if err := first.Validate(nil, DecodeOptions{}); !IsCode(err, ErrInvalidParsed) {
		t.Fatalf("Validate(nil) = %v, want ErrInvalidParsed", err)
	}
	var zero Parsed
	if err := first.Validate(&zero, DecodeOptions{}); !IsCode(err, ErrInvalidParsed) {
		t.Fatalf("Validate(zero Parsed) = %v, want ErrInvalidParsed", err)
	}
	if err := second.Validate(parsed, DecodeOptions{}); !IsCode(err, ErrInvalidParsed) {
		t.Fatalf("cross-schema Validate = %v, want ErrInvalidParsed", err)
	}

	betaParsed, err := first.Parse(mustHex(t, "7e0601e2"), DecodeOptions{})
	if err != nil {
		t.Fatalf("Parse Beta: %v", err)
	}
	alphaType, ok := first.MessageByFullName("nascodec.test.v1.AlphaMessage")
	if !ok {
		t.Fatal("AlphaMessage is not indexed")
	}
	tampered := *betaParsed
	tampered.mt = alphaType
	if err := first.Validate(&tampered, DecodeOptions{}); !IsCode(err, ErrInvalidParsed) {
		t.Fatalf("message-type-inconsistent Parsed = %v, want ErrInvalidParsed", err)
	}
}

// TestPhase2F1StructuralErrorsPreserved verifies that Parse retains the
// existing structural failures and their first-error priority.
func TestPhase2F1StructuralErrorsPreserved(t *testing.T) {
	schema := loadFixture(t)
	cases := []struct {
		name string
		wire []byte
		code ErrorCode
	}{
		{"empty", nil, ErrTruncated},
		{"truncated header", []byte{0x7e, 0x06, 0x01}, ErrTruncated},
		{"unknown epd", []byte{0x01, 0x06, 0x01, 0xe1}, ErrUnknownEPD},
		{"unknown message type", []byte{0x7e, 0x06, 0x01, 0xff}, ErrUnknownMessageType},
		{"invalid minimum length", mustHex(t, "7e0601e121012a"), ErrInvalidLength},
		{"length beyond input", mustHex(t, "7e0601e121052a"), ErrTruncated},
		{"unknown iei", mustHex(t, "7e0601e1ff"), ErrUnknownIEI},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, parseErr := schema.Parse(tc.wire, DecodeOptions{})
			if !IsCode(parseErr, tc.code) {
				t.Fatalf("Parse = %v, want %s", parseErr, tc.code)
			}
			_, decodeErr := schema.Decode(tc.wire, DecodeOptions{})
			if !IsCode(decodeErr, tc.code) {
				t.Fatalf("Decode = %v, want %s", decodeErr, tc.code)
			}
			phase2f1RequireSameError(t, parseErr, decodeErr)
		})
	}
}

// TestPhase2F1ParseValidateEqualsDecode verifies that Decode is exactly Parse
// followed by Validate with the same context, including the first error and the
// successful message and wire, across every prefix of a complete message.
func TestPhase2F1ParseValidateEqualsDecode(t *testing.T) {
	schema := loadFixture(t)
	complete := mustHex(t, alphaFullWire)
	contexts := []struct {
		name    string
		context map[string]bool
	}{
		{"missing", nil},
		{"true", alphaFullContext},
		{"false", alphaNoFeatureContext},
	}
	inputs := make([][]byte, 0, len(complete)+2)
	for i := 0; i <= len(complete); i++ {
		inputs = append(inputs, append([]byte(nil), complete[:i]...))
	}
	inputs = append(inputs, append(append([]byte(nil), complete...), 0xff))
	inputs = append(inputs, append(append([]byte(nil), complete...), 0x2a, 0x00))

	for _, tc := range contexts {
		t.Run(tc.name, func(t *testing.T) {
			for _, wire := range inputs {
				opts := DecodeOptions{Context: tc.context}
				decoded, decodeErr := schema.Decode(wire, opts)
				parsed, parseErr := schema.Parse(wire, opts)
				if parseErr != nil {
					if decoded != nil {
						t.Fatalf("Parse failed but Decode returned a result for wire %x", wire)
					}
					phase2f1RequireSameError(t, parseErr, decodeErr)
					continue
				}
				validateErr := schema.Validate(parsed, DecodeOptions{})
				phase2f1RequireSameError(t, validateErr, decodeErr)
				if validateErr != nil || decodeErr != nil {
					continue
				}
				if !proto.Equal(decoded.Message, parsed.Message()) {
					t.Fatalf("Decode and Parse message differ for wire %x", wire)
				}
				if !bytes.Equal(decoded.Wire, parsed.Wire()) {
					t.Fatalf("Decode and Parse wire differ for wire %x", wire)
				}
			}
		})
	}
}

// TestPhase2F1ConditionalBlockNeedsContextDuringParse verifies that a context
// needed to decide a structural conditional block fails Parse rather than being
// deferred to Validate.
func TestPhase2F1ConditionalBlockNeedsContextDuringParse(t *testing.T) {
	schema := loadPhase2D2BFixture(t)
	wire := mustHex(t, "7d0000c17102a155")
	context := map[string]bool{"p2d2b_single": true}

	if _, err := schema.Parse(wire, DecodeOptions{}); !IsCode(err, ErrMissingContext) {
		t.Fatalf("Parse without structural context = %v, want ErrMissingContext", err)
	}
	parsed, err := schema.Parse(wire, DecodeOptions{Context: context})
	if err != nil {
		t.Fatalf("Parse with structural context: %v", err)
	}
	if err := schema.Validate(parsed, DecodeOptions{}); err != nil {
		t.Fatalf("Validate with recorded structural context: %v", err)
	}
	if _, err := schema.Decode(wire, DecodeOptions{}); !IsCode(err, ErrMissingContext) {
		t.Fatalf("Decode without structural context = %v, want ErrMissingContext", err)
	}
}

// TestPhase2F1ValidateNestedAncestorAndRepeatedScopes verifies that the
// independent validation walk rebuilds a correct root scope and checks each
// nested and repeated message instance with its own live ancestor path.
func TestPhase2F1ValidateNestedAncestorAndRepeatedScopes(t *testing.T) {
	schema := loadPhase2D3AFixture(t)
	t.Run("ancestor scope", func(t *testing.T) {
		context := map[string]bool{"p2d3a_gate": true}
		parsed, err := schema.Parse(mustHex(t, "7c0000c171150102aabb1020010211220200030301330140040002"),
			DecodeOptions{Context: context})
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if err := schema.Validate(parsed, DecodeOptions{Context: context}); err != nil {
			t.Fatalf("Validate valid ancestor snapshot: %v", err)
		}
		// White-box mutation of the stored snapshot makes the ancestor's mode
		// disagree with the child field that is already present.
		root := p2d2bIE(t, parsed.msg, "root_ie")
		p2d2bSetUint(t, root, "mode", 0)
		err = schema.Validate(parsed, DecodeOptions{Context: context})
		p2d2bRequireCode(t, err, ErrConditionViolation, "R-P2D3A-PARENT-GATE", "extra",
			"nascodec.test.p2d3a.v1.P2D3AGatedChild")
	})

	t.Run("repeated instance isolation", func(t *testing.T) {
		context := map[string]bool{"p2d3a_gate": false}
		wire := mustHex(t, "7c0000c171170201011102000303013302010501550400020602667700")
		parsed, err := schema.Parse(wire, DecodeOptions{Context: context})
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if err := schema.Validate(parsed, DecodeOptions{Context: context}); err != nil {
			t.Fatalf("Validate valid repeated snapshot: %v", err)
		}

		first := p2d3aItemsOf(t, parsed.msg).Get(0).Message()
		p2d2bSetUint(t, first, "id", 2)
		err = schema.Validate(parsed, DecodeOptions{Context: context})
		p2d2bRequireCode(t, err, ErrConditionViolation, "R-P2D3A-ITEM-GATE", "conditional_child",
			"nascodec.test.p2d3a.v1.P2D3AItem")
	})

	t.Run("repeated instance missing required child", func(t *testing.T) {
		context := map[string]bool{"p2d3a_gate": false}
		wire := mustHex(t, "7c0000c171170201011102000303013302010501550400020602667700")
		parsed, err := schema.Parse(wire, DecodeOptions{Context: context})
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		second := p2d3aItemsOf(t, parsed.msg).Get(1).Message()
		p2d2bSetUint(t, second, "id", 1)
		err = schema.Validate(parsed, DecodeOptions{Context: context})
		p2d2bRequireCode(t, err, ErrMissingMandatory, "R-P2D3A-ITEM-GATE", "conditional_child",
			"nascodec.test.p2d3a.v1.P2D3AItem")
	})
}

func p2d3aItemsOf(t *testing.T, msg protoreflect.Message) protoreflect.List {
	t.Helper()
	root := p2d2bIE(t, msg, "root_ie")
	listField := root.Descriptor().Fields().ByName("message_list")
	if listField == nil || listField.Kind() != protoreflect.MessageKind {
		t.Fatal("P2D3ARoot has no message_list field")
	}
	container := root.Get(listField).Message()
	itemsField := container.Descriptor().Fields().ByName("items")
	if itemsField == nil || !itemsField.IsList() {
		t.Fatal("P2D3AMessageList has no repeated items field")
	}
	return container.Get(itemsField).List()
}

// TestPhase2F1ParsedSnapshotIsolation verifies that input bytes, returned
// messages, returned wire copies and returned context maps cannot alter the
// stored parse snapshot or a later validation.
func TestPhase2F1ParsedSnapshotIsolation(t *testing.T) {
	schema := loadFixture(t)
	original := mustHex(t, alphaFullWire)
	input := append([]byte(nil), original...)
	context := map[string]bool{alphaFullContextKey: true}

	parsed, err := schema.Parse(input, DecodeOptions{Context: context})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	// Mutating the caller's input and context after Parse must not change the
	// snapshot.
	input[0] ^= 0xff
	context[alphaFullContextKey] = false
	context["later_key"] = true
	if got := parsed.Wire(); !bytes.Equal(got, original) {
		t.Errorf("Parsed.Wire changed after input mutation: %x", got)
	}
	if got := parsed.Context(); len(got) != 1 || !got[alphaFullContextKey] {
		t.Errorf("Parsed.Context changed after caller map mutation: %v", got)
	}

	// Mutating a returned message copy must not change the next copy or the
	// validation result.
	first := parsed.Message()
	if first == nil {
		t.Fatal("Parsed.Message returned nil")
	}
	message := first.ProtoReflect()
	featureField := message.Descriptor().Fields().ByName("alpha_feature")
	if featureField == nil {
		t.Fatal("AlphaMessage has no alpha_feature field")
	}
	if !fieldIsPresent(message, featureField) {
		t.Fatal("parsed AlphaMessage has no alpha_feature")
	}
	message.Clear(featureField)
	second := parsed.Message()
	if !fieldIsPresent(second.ProtoReflect(), featureField) {
		t.Error("mutating a returned message changed the stored snapshot")
	}
	if err := schema.Validate(parsed, DecodeOptions{}); err != nil {
		t.Fatalf("Validate after returned-message mutation: %v", err)
	}

	// Returned wire and context slices/maps are copies as well.
	wireCopy := parsed.Wire()
	wireCopy[0] ^= 0xff
	if got := parsed.Wire(); !bytes.Equal(got, original) {
		t.Error("mutating a returned wire copy changed the snapshot")
	}
	contextCopy := parsed.Context()
	contextCopy[alphaFullContextKey] = false
	contextCopy["another_key"] = true
	if got := parsed.Context(); len(got) != 1 || !got[alphaFullContextKey] {
		t.Errorf("mutating a returned context copy changed the snapshot: %v", got)
	}
	if err := schema.Validate(parsed, DecodeOptions{}); err != nil {
		t.Fatalf("Validate after returned-copy mutations: %v", err)
	}
}

// TestPhase2F1ConcurrentParseValidate exercises concurrent Parse, Validate,
// accessors, Decode and Encode on shared inputs and a shared Parsed snapshot.
func TestPhase2F1ConcurrentParseValidate(t *testing.T) {
	schema := loadFixture(t)
	wire := mustHex(t, alphaFullWire)
	shared, err := schema.Parse(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	const workers = 16
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			parsed, err := schema.Parse(wire, DecodeOptions{})
			if err != nil {
				errCh <- err
				return
			}
			if err := schema.Validate(parsed, DecodeOptions{}); !IsCode(err, ErrMissingContext) {
				errCh <- err
				return
			}
			if err := schema.Validate(parsed, DecodeOptions{Context: alphaFullContext}); err != nil {
				errCh <- err
				return
			}
			if err := schema.Validate(parsed, DecodeOptions{Context: alphaNoFeatureContext}); !IsCode(err, ErrConditionViolation) {
				errCh <- err
				return
			}
			if err := schema.Validate(shared, DecodeOptions{Context: alphaFullContext}); err != nil {
				errCh <- err
				return
			}
			decoded, err := schema.Decode(wire, DecodeOptions{Context: alphaFullContext})
			if err != nil {
				errCh <- err
				return
			}
			encoded, err := schema.Encode(decoded.Message, EncodeOptions{Context: alphaFullContext})
			if err != nil {
				errCh <- err
				return
			}
			if !bytes.Equal(encoded, wire) {
				errCh <- errors.New("re-encoded wire differs")
				return
			}
			_ = shared.Message()
			_ = shared.Wire()
			_ = shared.Context()
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent operation: %v", err)
	}
}
