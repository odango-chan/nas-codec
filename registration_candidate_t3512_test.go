package nascodec

import (
	"bytes"
	"errors"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

func candidateRequireField(t *testing.T, msg protoreflect.Message, name string) protoreflect.FieldDescriptor {
	t.Helper()
	fd := msg.Descriptor().Fields().ByName(protoreflect.Name(name))
	if fd == nil {
		t.Fatalf("message %s has no field %q", msg.Descriptor().FullName(), name)
	}
	return fd
}

func candidateRequireError(t *testing.T, err error, code ErrorCode, ruleID string) {
	t.Helper()
	if !IsCode(err, code) {
		t.Fatalf("error = %v; want %s for %s", err, code, ruleID)
	}
	var detail *Error
	if !errors.As(err, &detail) {
		t.Fatalf("error is not a structured Codec error: %v", err)
	}
	if detail.RuleID != ruleID {
		t.Fatalf("error rule = %q; want %q", detail.RuleID, ruleID)
	}
}

// TestCandidateDescriptorRequestedT3512NecessaryOnly verifies that T3512 is
// permitted but not required when the UE requests MICO and includes T3324.
// If T3512 is present, both prerequisites must be present on Decode and Encode.
func TestCandidateDescriptorRequestedT3512NecessaryOnly(t *testing.T) {
	schema := loadCandidateDescriptor(t)
	base := "7e004101000d0102f8390000000021436587f91001032e02f0f0"
	valid := mustHex(t, base+"b06a01013b0101")

	decoded, err := schema.Decode(valid, DecodeOptions{})
	if err != nil {
		t.Fatalf("Decode valid MICO/T3324/T3512 request: %v", err)
	}
	encoded, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil || !bytes.Equal(encoded, valid) {
		t.Fatalf("Encode valid request = %x, %v; want %x", encoded, err, valid)
	}

	root := decoded.Message.ProtoReflect()
	root.Clear(candidateRequireField(t, root, "mico_indication"))
	_, err = schema.Encode(decoded.Message, EncodeOptions{})
	candidateRequireError(t, err, ErrConditionViolation, "R-REGREQ-REQUESTED-T3512-VALUE")

	decoded, err = schema.Decode(valid, DecodeOptions{})
	if err != nil {
		t.Fatalf("Decode valid request for T3324 negative case: %v", err)
	}
	root = decoded.Message.ProtoReflect()
	root.Clear(candidateRequireField(t, root, "t3324_value"))
	_, err = schema.Encode(decoded.Message, EncodeOptions{})
	candidateRequireError(t, err, ErrConditionViolation, "R-REGREQ-REQUESTED-T3512-VALUE")

	withoutMico := mustHex(t, base+"6a01013b0101")
	_, err = schema.Decode(withoutMico, DecodeOptions{})
	candidateRequireError(t, err, ErrConditionViolation, "R-REGREQ-REQUESTED-T3512-VALUE")

	withoutT3324 := mustHex(t, base+"b03b0101")
	_, err = schema.Decode(withoutT3324, DecodeOptions{})
	candidateRequireError(t, err, ErrConditionViolation, "R-REGREQ-REQUESTED-T3512-VALUE")

	// "May include" is not "shall include": prerequisites without T3512 are valid.
	withoutT3512 := mustHex(t, base+"b06a0101")
	optional, err := schema.Decode(withoutT3512, DecodeOptions{})
	if err != nil {
		t.Fatalf("Decode MICO/T3324 request without optional T3512: %v", err)
	}
	encoded, err = schema.Encode(optional.Message, EncodeOptions{})
	if err != nil || !bytes.Equal(encoded, withoutT3512) {
		t.Fatalf("Encode request without T3512 = %x, %v; want %x", encoded, err, withoutT3512)
	}
}
