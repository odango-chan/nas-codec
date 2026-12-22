package nascodec

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestPhase2D6ServiceLevelAaPendingIndication(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	_, msg := p2d2aFormalSLAMessage(t, schema, 0x0A, 0x10)
	wire, err := schema.Encode(msg.Interface(), EncodeOptions{})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	want := mustHex(t, "2e0000d80006a11003414243")
	if !bytes.Equal(wire, want) {
		t.Fatalf("type 1 shared-octet wire = %x, want %x", wire, want)
	}
	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	containerFD := msg.Descriptor().Fields().ByName("service_level_aa_container")
	container := decoded.Message.ProtoReflect().Get(containerFD).Message()
	params := container.Get(container.Descriptor().Fields().ByName("parameters")).List()
	if params.Len() != 2 {
		t.Fatalf("decoded parameters = %d, want 2", params.Len())
	}
	first := params.Get(0).Message()
	if got := first.Get(first.Descriptor().Fields().ByName("parameter_type")).Enum(); got != 0x0A {
		t.Errorf("first parameter_type = 0x%x, want 0x0A", got)
	}
	if first.Has(first.Descriptor().Fields().ByName("length")) {
		t.Error("first parameter has a length field; type 1 must share the discriminator octet")
	}
	pending := first.Get(first.Descriptor().Fields().ByName("service_level_aa_pending_indication")).Message()
	if got := pending.Get(pending.Descriptor().Fields().ByName("service_level_aa_procedure_to_be_performed")).Bool(); !got {
		t.Error("pending indication = false, want true")
	}
	second := params.Get(1).Message()
	if got := second.Get(second.Descriptor().Fields().ByName("parameter_type")).Enum(); got != 0x10 {
		t.Errorf("second parameter_type = 0x%x, want 0x10", got)
	}
	if got := second.Get(second.Descriptor().Fields().ByName("length")).Uint(); got != 3 {
		t.Errorf("second parameter length = %d, want 3", got)
	}
	device := second.Get(second.Descriptor().Fields().ByName("service_level_device_id")).Message()
	if got := device.Get(device.Descriptor().Fields().ByName("device_id")).String(); got != "ABC" {
		t.Errorf("device_id = %q, want ABC", got)
	}
	again, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("re-Encode: %v", err)
	}
	if !bytes.Equal(again, want) {
		t.Fatalf("decoded re-encode = %x, want %x", again, want)
	}
}

func TestPhase2D6ServiceLevelAaPendingIndicationFalse(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	_, msg := p2d2aFormalSLAMessage(t, schema, 0x0A, 0x10)
	containerFD := msg.Descriptor().Fields().ByName("service_level_aa_container")
	container := msg.Get(containerFD).Message()
	params := container.Get(container.Descriptor().Fields().ByName("parameters")).List()
	pending := params.Get(0).Message().Get(params.Get(0).Message().Descriptor().Fields().ByName("service_level_aa_pending_indication")).Message()
	pending.Set(pending.Descriptor().Fields().ByName("service_level_aa_procedure_to_be_performed"), protoreflect.ValueOfBool(false))
	wire, err := schema.Encode(msg.Interface(), EncodeOptions{})
	if err != nil {
		t.Fatalf("Encode false pending indication: %v", err)
	}
	want := mustHex(t, "2e0000d80006a01003414243")
	if !bytes.Equal(wire, want) {
		t.Fatalf("type 1 false wire = %x, want %x", wire, want)
	}
	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("Decode false pending indication: %v", err)
	}
	again, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("re-Encode false pending indication: %v", err)
	}
	if !bytes.Equal(again, want) {
		t.Fatalf("false decoded re-encode = %x, want %x", again, want)
	}
}

func TestPhase2D6ServiceLevelAaMultiplePendingIndications(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	_, msg := p2d2aFormalSLAMessage(t, schema, 0x0A, 0x0A, 0x10)
	wire, err := schema.Encode(msg.Interface(), EncodeOptions{})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	want := mustHex(t, "2e0000d80007a1a11003414243")
	if !bytes.Equal(wire, want) {
		t.Fatalf("multiple type 1 wire = %x, want %x", wire, want)
	}
	decoded, err := schema.Decode(wire, DecodeOptions{})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	containerFD := msg.Descriptor().Fields().ByName("service_level_aa_container")
	container := decoded.Message.ProtoReflect().Get(containerFD).Message()
	params := container.Get(container.Descriptor().Fields().ByName("parameters")).List()
	if params.Len() != 3 {
		t.Fatalf("decoded parameters = %d, want 3", params.Len())
	}
	for i := 0; i < 2; i++ {
		param := params.Get(i).Message()
		if got := param.Get(param.Descriptor().Fields().ByName("parameter_type")).Enum(); got != 0x0A {
			t.Errorf("parameter %d type = 0x%x, want 0x0A", i, got)
		}
		if param.Has(param.Descriptor().Fields().ByName("length")) {
			t.Errorf("parameter %d has a length field, want absent", i)
		}
	}
	again, err := schema.Encode(decoded.Message, EncodeOptions{})
	if err != nil {
		t.Fatalf("re-Encode: %v", err)
	}
	if !bytes.Equal(again, want) {
		t.Fatalf("multiple type 1 decoded re-encode = %x, want %x", again, want)
	}
}

func TestPhase2D6ServiceLevelAaMalformedSharedOctet(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	// 0x0A is the bare parameter type. A type 1 embedded IE must encode the
	// IEI in the high half-octet and the value in the low half-octet (0xA1).
	bad := mustHex(t, "2e0000d800060a1003414243")
	_, err := schema.Decode(bad, DecodeOptions{})
	if !IsCode(err, ErrUnsupportedRule) {
		t.Fatalf("malformed shared discriminator octet = %v, want UNSUPPORTED_RULE", err)
	}
}

func TestPhase2D6UnsupportedSharedShapeFailsClosed(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	childMD, err := schema.resolveMessage("ca.protocol.nas.v1.ServiceLevelAaPendingIndication")
	if err != nil {
		t.Fatal(err)
	}
	plan, ok := schema.fieldsByMessage[childMD.FullName()]
	if !ok {
		t.Fatal("ServiceLevelAaPendingIndication field plan is missing")
	}
	var valueField *Field
	for _, f := range plan {
		if f.Desc.Name() == "service_level_aa_procedure_to_be_performed" {
			valueField = f
			break
		}
	}
	if valueField == nil || valueField.Meta.ValueBits == nil {
		t.Fatal("ServiceLevelAaPendingIndication value_bits metadata is missing")
	}
	oldValueBits := valueField.Meta.ValueBits
	valueField.Meta.ValueBits = nil
	defer func() { valueField.Meta.ValueBits = oldValueBits }()
	_, err = schema.Decode(mustHex(t, "2e0000d80006a11003414243"), DecodeOptions{})
	if !IsCode(err, ErrUnsupportedRule) {
		t.Fatalf("unsupported shared octet shape = %v, want UNSUPPORTED_RULE", err)
	}
}

func TestPhase2D6ServiceLevelAaLengthPresence(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	_, msg := p2d2aFormalSLAMessage(t, schema, 0x0A, 0x10)
	containerFD := msg.Descriptor().Fields().ByName("service_level_aa_container")
	container := msg.Get(containerFD).Message()
	params := container.Get(container.Descriptor().Fields().ByName("parameters")).List()
	first := params.Get(0).Message()
	first.Set(first.Descriptor().Fields().ByName("length"), protoreflect.ValueOfUint32(1))
	_, err := schema.Encode(msg.Interface(), EncodeOptions{})
	if !IsCode(err, ErrConditionViolation) {
		t.Fatalf("type 1 parameter with a length field = %v, want CONDITION_VIOLATION", err)
	}
}
