package nascodec

import (
	"bytes"
	"errors"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

func p2f2RequireField(t *testing.T, md protoreflect.MessageDescriptor, name string) protoreflect.FieldDescriptor {
	t.Helper()
	fd := md.Fields().ByName(protoreflect.Name(name))
	if fd == nil {
		t.Fatalf("message %s has no field %s", md.FullName(), name)
	}
	return fd
}

func p2f2SetMessage(t *testing.T, msg protoreflect.Message, name string) protoreflect.Message {
	t.Helper()
	fd := p2f2RequireField(t, msg.Descriptor(), name)
	child := dynamicpb.NewMessage(fd.Message())
	msg.Set(fd, protoreflect.ValueOfMessage(child))
	return child
}

// p2f2MobileIdentity builds the smallest valid FiveGsMobileIdentity for one
// identity variant, using legal zero/false/enum-zero values for the
// type-conditional fields.
func p2f2MobileIdentity(t *testing.T, schema *Schema, variant string) protoreflect.Message {
	t.Helper()
	md, err := schema.resolveMessage("ca.protocol.nas.v1.FiveGsMobileIdentity")
	if err != nil {
		t.Fatalf("resolve FiveGsMobileIdentity: %v", err)
	}
	msg := dynamicpb.NewMessage(md)
	setType := func(value int32) { p2d2bSetEnum(t, msg, "type_of_identity", value) }
	switch variant {
	case "no_identity":
		setType(0)
		p2d2bSetUint(t, msg, "no_identity_spare_bits", 0)
		p2f2SetMessage(t, msg, "no_identity")
	case "guti":
		setType(2)
		p2d2bSetUint(t, msg, "guti_or_stmsi_fixed_bits", 30)
		guti := p2f2SetMessage(t, msg, "five_g_guti")
		p2d2bSetUint(t, guti, "five_g_tmsi", 0)
	case "imei":
		setType(3)
		p2d2bSetUint(t, msg, "identity_digit_1", 0)
		p2d2bSetBool(t, msg, "odd_even_indication", false)
		imei := p2f2SetMessage(t, msg, "imei_or_imeisv")
		p2d2bSetBytes(t, imei, "identity_digits", []byte{0, 1, 2, 3, 4, 5, 6})
	case "mac":
		setType(6)
		p2d2bSetBool(t, msg, "mauri", false)
		p2d2bSetUint(t, msg, "mac_spare_bits", 0)
		mac := p2f2SetMessage(t, msg, "mac_address")
		p2d2bSetBytes(t, mac, "mac_address", []byte{0, 1, 2, 3, 4, 5})
	case "suci":
		setType(1)
		p2d2bSetEnum(t, msg, "supi_format", 0)
		p2d2bSetUint(t, msg, "suci_spare_bit8", 0)
		p2d2bSetUint(t, msg, "suci_spare_bit4", 0)
		suci := p2f2SetMessage(t, msg, "suci")
		imsi := p2f2SetMessage(t, suci, "suci_imsi")
		p2d2bSetEnum(t, imsi, "protection_scheme_id", 0)
		p2d2bSetBytes(t, imsi, "msin_digits", []byte{0x12})
	case "eui64":
		setType(7)
		p2d2bSetUint(t, msg, "eui64_spare_bits", 0)
		eui := p2f2SetMessage(t, msg, "eui64")
		p2d2bSetBytes(t, eui, "eui64", []byte{0, 1, 2, 3, 4, 5, 6, 7})
	default:
		t.Fatalf("unknown variant %q", variant)
	}
	return msg
}

func p2f2Validate(t *testing.T, schema *Schema, msg protoreflect.Message, decode bool) error {
	t.Helper()
	ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
	ctx.pushScope(msg)
	defer ctx.popScope()
	return schema.validateMessageConditions(nil, msg, ctx, decode)
}

func TestPhase2F2ExplicitPresenceDescriptor(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	if got := schema.DescriptorSHA256(); got != fullDescriptorSHA256 {
		t.Fatalf("descriptor SHA-256 = %s, want %s", got, fullDescriptorSHA256)
	}
	if got := schema.SchemaVersion(); got != "2.4.0" {
		t.Fatalf("schema version = %q, want 2.4.0", got)
	}
	if got := schema.RulesRegistryVersion(); got != 8 {
		t.Fatalf("registry version = %d, want 8", got)
	}
	semantic := 0
	for _, r := range schema.Rules() {
		if r.Readiness == readinessSemanticOnly {
			semantic++
		}
	}
	if semantic != 260 {
		t.Fatalf("semantic-only rules = %d, want 260", semantic)
	}
	for _, id := range []string{"R-REGREQ-FIVE-GMM-CAPABILITY", "R-REGREQ-UE-SECURITY-CAPABILITY"} {
		r, ok := schema.Rule(id)
		if !ok || r.Readiness != readinessSemanticOnly || r.Condition == nil {
			t.Fatalf("expected retained semantic-only registration condition %s", id)
		}
	}
	r, ok := schema.Rule("R-AUTHFAIL-AUTHENTICATION-FAILURE-PARAMETER")
	if !ok || r.Readiness != readinessSemanticOnly || r.Condition == nil {
		t.Fatal("expected retained semantic-only Authentication Failure condition")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.FiveGsMobileIdentity")
	if err != nil {
		t.Fatal(err)
	}
	optional := []string{
		"identity_digit_1", "odd_even_indication", "supi_format",
		"suci_spare_bit8", "suci_spare_bit4", "mauri",
		"mac_spare_bits", "no_identity_spare_bits", "eui64_spare_bits",
	}
	for _, name := range optional {
		fd := p2f2RequireField(t, md, name)
		if !fd.HasPresence() {
			t.Errorf("%s has no explicit presence", name)
		}
		if fd.ContainingOneof() == nil || !fd.ContainingOneof().IsSynthetic() {
			t.Errorf("%s is not represented by a synthetic oneof", name)
		}
	}
	if guti := p2f2RequireField(t, md, "guti_or_stmsi_fixed_bits"); guti.HasPresence() {
		t.Error("guti_or_stmsi_fixed_bits must keep implicit presence (fixed value 30)")
	}
	business := 0
	for i := 0; i < md.Oneofs().Len(); i++ {
		oneof := md.Oneofs().Get(i)
		if oneof.IsSynthetic() {
			continue
		}
		business++
		if oneof.Name() != "identity" {
			t.Errorf("unexpected business oneof %s", oneof.Name())
		}
	}
	if business != 1 {
		t.Errorf("business oneof count = %d, want 1", business)
	}
	if !md.Fields().ByName("suci").ContainingOneof().IsSynthetic() {
		if md.Fields().ByName("suci").ContainingOneof().Name() != "identity" {
			t.Error("suci is not a member of the real identity oneof")
		}
	}
}

func TestPhase2F2OptionalScalarPresenceStates(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.FiveGsMobileIdentity")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		field  string
		value  protoreflect.Value
		absent bool
	}{
		{"bool-false", "odd_even_indication", protoreflect.ValueOfBool(false), false},
		{"bool-true", "odd_even_indication", protoreflect.ValueOfBool(true), false},
		{"bool-absent", "odd_even_indication", protoreflect.Value{}, true},
		{"uint-0", "identity_digit_1", protoreflect.ValueOfUint32(0), false},
		{"uint-nonzero", "identity_digit_1", protoreflect.ValueOfUint32(5), false},
		{"uint-absent", "identity_digit_1", protoreflect.Value{}, true},
		{"enum-0", "supi_format", protoreflect.ValueOfEnum(0), false},
		{"enum-nonzero", "supi_format", protoreflect.ValueOfEnum(2), false},
		{"enum-absent", "supi_format", protoreflect.Value{}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := dynamicpb.NewMessage(md)
			fd := p2f2RequireField(t, md, tc.field)
			if !tc.absent {
				msg.Set(fd, tc.value)
			}
			if got := fieldIsPresent(msg, fd); got != !tc.absent {
				t.Fatalf("fieldIsPresent before marshal = %v, want %v", got, !tc.absent)
			}
			raw, err := proto.Marshal(msg.Interface())
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			decoded := dynamicpb.NewMessage(md)
			if err := proto.Unmarshal(raw, decoded.Interface()); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if got := fieldIsPresent(decoded, fd); got != !tc.absent {
				t.Fatalf("fieldIsPresent after marshal = %v, want %v", got, !tc.absent)
			}
			if !tc.absent {
				got := decoded.Get(fd)
				if got.Interface() != tc.value.Interface() {
					t.Fatalf("value after marshal = %v, want %v", got.Interface(), tc.value.Interface())
				}
			}
		})
	}
}

func TestPhase2F2FiveGsMobileIdentityZeroWire(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.FiveGsMobileIdentity")
	if err != nil {
		t.Fatal(err)
	}
	zeroFields := []string{
		"identity_digit_1", "odd_even_indication", "supi_format",
		"suci_spare_bit8", "suci_spare_bit4", "mauri",
		"mac_spare_bits", "no_identity_spare_bits", "eui64_spare_bits",
	}
	for _, variant := range []string{"no_identity", "guti", "imei", "mac", "suci", "eui64"} {
		t.Run(variant, func(t *testing.T) {
			msg := p2f2MobileIdentity(t, schema, variant)
			ctx := &evalContext{schema: schema, direction: directionMSToNetwork}
			wire, err := schema.encodeMessageValue(md, msg, ctx)
			if err != nil {
				t.Fatalf("encodeMessageValue: %v", err)
			}
			decoded := dynamicpb.NewMessage(md)
			if err := schema.decodeMessageValue(md, decoded, wire, ctx); err != nil {
				t.Fatalf("decodeMessageValue: %v (wire %x)", err, wire)
			}
			for _, name := range zeroFields {
				if msg.Has(p2f2RequireField(t, md, name)) != decoded.Has(p2f2RequireField(t, md, name)) {
					t.Errorf("presence of %s differs after decode (encoded=%v decoded=%v)", name,
						msg.Has(p2f2RequireField(t, md, name)), decoded.Has(p2f2RequireField(t, md, name)))
				}
			}
			if err := p2f2Validate(t, schema, msg, false); err != nil {
				t.Fatalf("validate encode message: %v", err)
			}
			if err := p2f2Validate(t, schema, decoded, true); err != nil {
				t.Fatalf("validate decoded message: %v", err)
			}
			raw, err := proto.Marshal(decoded.Interface())
			if err != nil {
				t.Fatalf("marshal decoded: %v", err)
			}
			roundtripped := dynamicpb.NewMessage(md)
			if err := proto.Unmarshal(raw, roundtripped.Interface()); err != nil {
				t.Fatalf("unmarshal decoded: %v", err)
			}
			if err := p2f2Validate(t, schema, roundtripped, true); err != nil {
				t.Fatalf("validate marshal round-trip: %v", err)
			}
			again, err := schema.encodeMessageValue(md, decoded, ctx)
			if err != nil {
				t.Fatalf("re-encodeMessageValue: %v", err)
			}
			if !bytes.Equal(again, wire) {
				t.Fatalf("re-encode = %x, want %x", again, wire)
			}
		})
	}
}

func TestPhase2F2FiveGsMobileIdentityConditionalPresence(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.FiveGsMobileIdentity")
	if err != nil {
		t.Fatal(err)
	}
	t.Run("condition true and zero field present passes", func(t *testing.T) {
		msg := p2f2MobileIdentity(t, schema, "suci")
		if err := p2f2Validate(t, schema, msg, true); err != nil {
			t.Fatalf("validate: %v", err)
		}
	})
	t.Run("condition true and missing field is rejected", func(t *testing.T) {
		msg := p2f2MobileIdentity(t, schema, "eui64")
		fd := p2f2RequireField(t, md, "eui64_spare_bits")
		msg.Clear(fd)
		err := p2f2Validate(t, schema, msg, true)
		if !IsCode(err, ErrMissingMandatory) {
			t.Fatalf("validate = %v, want MISSING_MANDATORY", err)
		}
		var engineErr *Error
		if !errors.As(err, &engineErr) || engineErr.Field != "eui64_spare_bits" ||
			engineErr.RuleID != "R-5GMM-MOBILE-IDENTITY-OCTET1-BITS" {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("condition false and zero field present is rejected", func(t *testing.T) {
		msg := p2f2MobileIdentity(t, schema, "suci")
		p2d2bSetUint(t, msg, "eui64_spare_bits", 0)
		err := p2f2Validate(t, schema, msg, true)
		if !IsCode(err, ErrConditionViolation) {
			t.Fatalf("validate = %v, want CONDITION_VIOLATION", err)
		}
		var engineErr *Error
		if !errors.As(err, &engineErr) || engineErr.Field != "eui64_spare_bits" {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("condition false and field absent passes", func(t *testing.T) {
		msg := p2f2MobileIdentity(t, schema, "imei")
		if err := p2f2Validate(t, schema, msg, true); err != nil {
			t.Fatalf("validate: %v", err)
		}
	})
}

func TestPhase2F2IdentityResponseZeroFieldsDecodeEncode(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.IdentityResponse")
	if err != nil {
		t.Fatal(err)
	}
	for _, variant := range []string{"suci", "imei", "no_identity", "eui64"} {
		t.Run(variant, func(t *testing.T) {
			msg := dynamicpb.NewMessage(md)
			p2d2bSetEnum(t, msg, "extended_protocol_discriminator", 0x7E)
			p2d2bSetEnum(t, msg, "security_header_type", 0)
			p2d2bSetUint(t, msg, "spare_half_octet", 0)
			p2d2bSetEnum(t, msg, "message_type", 0x5C)
			identity := p2f2MobileIdentity(t, schema, variant)
			msg.Set(md.Fields().ByName("mobile_identity"), protoreflect.ValueOfMessage(identity))

			wire, err := schema.Encode(msg.Interface(), EncodeOptions{})
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			decoded, err := schema.Decode(wire, DecodeOptions{})
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			decodedMessage := decoded.Message.ProtoReflect()
			gotIdentity := decodedMessage.Get(decodedMessage.Descriptor().Fields().ByName("mobile_identity")).Message()
			if variant == "suci" {
				supi := gotIdentity.Descriptor().Fields().ByName("supi_format")
				if !gotIdentity.Has(supi) || gotIdentity.Get(supi).Enum() != 0 {
					t.Errorf("decoded supi_format present=%v value=%v", gotIdentity.Has(supi), gotIdentity.Get(supi).Enum())
				}
			}
			if variant == "imei" {
				odd := gotIdentity.Descriptor().Fields().ByName("odd_even_indication")
				if !gotIdentity.Has(odd) || gotIdentity.Get(odd).Bool() {
					t.Errorf("decoded odd_even_indication present=%v value=%v", gotIdentity.Has(odd), gotIdentity.Get(odd).Bool())
				}
			}
			if variant == "eui64" {
				spare := gotIdentity.Descriptor().Fields().ByName("eui64_spare_bits")
				if !gotIdentity.Has(spare) || gotIdentity.Get(spare).Uint() != 0 {
					t.Errorf("decoded eui64_spare_bits present=%v value=%v", gotIdentity.Has(spare), gotIdentity.Get(spare).Uint())
				}
			}
			again, err := schema.Encode(decoded.Message, EncodeOptions{})
			if err != nil {
				t.Fatalf("re-Encode: %v", err)
			}
			if !bytes.Equal(again, wire) {
				t.Fatalf("re-encode = %x, want %x", again, wire)
			}
		})
	}
}

func TestPhase2F2IdentityResponseMissingMandatoryStillRejected(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}
	md, err := schema.resolveMessage("ca.protocol.nas.v1.IdentityResponse")
	if err != nil {
		t.Fatal(err)
	}
	msg := dynamicpb.NewMessage(md)
	p2d2bSetEnum(t, msg, "extended_protocol_discriminator", 0x7E)
	p2d2bSetEnum(t, msg, "security_header_type", 0)
	p2d2bSetUint(t, msg, "spare_half_octet", 0)
	p2d2bSetEnum(t, msg, "message_type", 0x5C)
	if _, err := schema.Encode(msg.Interface(), EncodeOptions{}); err == nil {
		t.Fatal("Encode accepted a message without the mandatory mobile_identity IE")
	} else if !IsCode(err, ErrMissingMandatory) {
		t.Fatalf("Encode error = %v, want MISSING_MANDATORY", err)
	}
}
