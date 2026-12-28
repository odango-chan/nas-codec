package nascodec

import (
	"bytes"
	"os"
	"testing"

	"google.golang.org/protobuf/types/dynamicpb"
)

func TestPlacementLadnExistingLayout(t *testing.T) {
	path := os.Getenv("NAS_PLACEMENT_DESCRIPTOR")
	if path == "" {
		t.Skip("NAS_PLACEMENT_DESCRIPTOR is not set")
	}
	t.Setenv("NAS_CODEC_FULL_DESCRIPTOR", path)
	t.Setenv("CA_NAS_DESCRIPTOR", path)
	schema := loadExternalFullDescriptor(t)
	for _, tc := range []struct {
		name   string
		layout string
		wire   string
	}{
		{"LadnInformationEntry", "R-5GMM-LADN-INFORMATION-ENTRY-LAYOUT", "020161070000f110000001"},
		{"ExtendedLadnEntry", "R-5GMM-EXT-LADN-ENTRY-ELEMENT", "0201610101070000f110000001"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			md, err := schema.resolveMessage("ca.protocol.nas.v1." + tc.name)
			if err != nil {
				t.Fatal(err)
			}
			layout := schema.rules[tc.layout]
			if layout == nil {
				t.Fatal("missing formal layout")
			}
			wire := mustHex(t, tc.wire)
			msg := dynamicpb.NewMessage(md)
			ctx := &evalContext{schema: schema, context: map[string]bool{}}
			n, err := schema.decodeLayout(layout, md, msg, wire, ctx)
			if err != nil || n != len(wire) {
				t.Fatalf("decode consumed %d/%d: %v", n, len(wire), err)
			}
			got, err := schema.encodeLayout(layout, md, msg, ctx)
			if err != nil || !bytes.Equal(got, wire) {
				t.Fatalf("encode got %x want %x: %v", got, wire, err)
			}
		})
	}
}
