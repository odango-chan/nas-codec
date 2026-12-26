package nascodec

import (
	"bytes"
	"errors"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// TestCandidateDescriptorPayloadContainerTypeSufficientOnly checks the
// one-way obligation in TS 24.501 8.2.6.17A: a Payload container requires its
// type IE, but a type IE by itself does not require a Payload container.
func TestCandidateDescriptorPayloadContainerTypeSufficientOnly(t *testing.T) {
	schema := loadCandidateDescriptor(t)
	base := "7e004101000d0102f8390000000021436587f91001032e02f0f0"

	// Encode must reject a present Payload container when its type is absent.
	decoded, err := schema.Decode(mustHex(t, base), DecodeOptions{})
	if err != nil {
		t.Fatalf("Decode base RegistrationRequest: %v", err)
	}
	root := decoded.Message.ProtoReflect()
	containerField := candidateRequireField(t, root, "payload_container")
	container := dynamicpb.NewMessage(containerField.Message())
	payloadField := candidateRequireField(t, container, "payload_content")
	container.Set(payloadField, protoreflect.ValueOfBytes([]byte{0xaa}))
	root.Set(containerField, protoreflect.ValueOfMessage(container))
	_, err = schema.Encode(decoded.Message, EncodeOptions{})
	candidateRequireError(t, err, ErrMissingMandatory, "R-REGREQ-PAYLOAD-CONTAINER-TYPE")

	// Decode must reject the same missing-type wire vector, rather than
	// returning a message whose container cannot be interpreted.
	withoutType := mustHex(t, base+"7b0001aa")
	_, err = schema.Decode(withoutType, DecodeOptions{})
	candidateRequireError(t, err, ErrMissingMandatory, "R-REGREQ-PAYLOAD-CONTAINER-TYPE")

	// sufficient-only is not biconditional: a type can be present on its own.
	typeOnly := mustHex(t, base+"0801")
	typeDecoded, err := schema.Decode(typeOnly, DecodeOptions{})
	if err != nil {
		t.Fatalf("Decode type-only RegistrationRequest: %v", err)
	}
	encoded, err := schema.Encode(typeDecoded.Message, EncodeOptions{})
	if err != nil || !bytes.Equal(encoded, typeOnly) {
		t.Fatalf("Encode type-only RegistrationRequest = %x, %v; want %x", encoded, err, typeOnly)
	}

	// Keep the structured error assertion explicit: no generic parse failure
	// may mask the message-level missing-presence rule.
	var detail *Error
	if errors.As(err, &detail) {
		t.Fatalf("type-only valid request unexpectedly returned Codec error: %v", err)
	}
}
