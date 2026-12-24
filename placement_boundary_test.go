package nascodec

import (
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

func TestDecodeLayoutFixedBytesFieldChecksAbsolutePlacementBoundary(t *testing.T) {
	schema := loadFixture(t)
	md, err := schema.resolveMessage("nascodec.test.v1.AlphaBlobValue")
	if err != nil {
		t.Fatal(err)
	}
	fields, err := schema.fieldPlan(md)
	if err != nil {
		t.Fatal(err)
	}
	var blob *Field
	for _, field := range fields {
		if field.Desc.Name() == "blob" {
			blob = field
			break
		}
	}
	if blob == nil {
		t.Fatal("blob field not found")
	}

	// The bytes field starts at relative octet 1 of a Placement segment whose
	// base is absolute octet 1. Its two-octet value therefore ends at absolute
	// octet 3, beyond the decoder's absolute limit of 2.
	octet, msb, width := uint32(1), uint32(8), uint32(16)
	blob.Meta.BitOctet = &octet
	blob.Meta.BitMSB = &msb
	blob.Meta.BitWidth = &width

	msg := dynamicpb.NewMessage(md)
	dec := &layoutDecoder{
		data:                       []byte{0xaa, 0xbb},
		cursor:                     1,
		baseOctet:                  1,
		limit:                      2,
		pendingOneofDiscriminators: map[string]uint64{},
	}
	err = schema.decodeLayoutFixedBytesField(
		LayoutStep{Kind: layoutStepField, Field: "blob"},
		blob, md, msg, dec,
	)
	if !IsCode(err, ErrTruncated) {
		t.Fatalf("decode error = %v, want ErrTruncated (without panic)", err)
	}
	codecErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("decode error type = %T, want *Error", err)
	}
	if codecErr.Offset != 1 {
		t.Fatalf("error offset = %d, want absolute offset 1", codecErr.Offset)
	}
}
