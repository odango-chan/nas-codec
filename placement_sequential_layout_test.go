package nascodec

import (
	"bytes"
	"os"
	"testing"

	"google.golang.org/protobuf/types/dynamicpb"
)

func TestPlacementSequentialLayoutTrailers(t *testing.T) {
	path := os.Getenv("NAS_PLACEMENT_DESCRIPTOR")
	if path == "" {
		t.Skip("NAS_PLACEMENT_DESCRIPTOR is not set")
	}
	t.Setenv("NAS_CODEC_FULL_DESCRIPTOR", path)
	t.Setenv("CA_NAS_DESCRIPTOR", path)
	schema := loadExternalFullDescriptor(t)

	tests := []struct {
		name   string
		layout string
		wire   string
	}{
		{
			name:   "NSSRG values after variable S-NSSAI",
			layout: "R-5GMM-NSSRG-VALUES-FOR-SNSSAI-ELEMENT",
			wire:   "0401010a0b",
		},
		{
			name:   "NSAG priority with absent optional TAI list",
			layout: "R-5GMM-NSAG-ENTRY-ELEMENT",
			wire:   "050102010105",
		},
		{
			name:   "On-demand NSSAI without optional timer",
			layout: "R-ON-DEMAND-NSSAI-INFORMATION-LAYOUT",
			wire:   "020101",
		},
		{
			name:   "On-demand NSSAI with optional timer",
			layout: "R-ON-DEMAND-NSSAI-INFORMATION-LAYOUT",
			wire:   "050101000000",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rule := schema.rules[tc.layout]
			if rule == nil || rule.ElementLayout == nil {
				t.Fatalf("formal layout %q is missing", tc.layout)
			}
			md, err := schema.resolveMessage(rule.ElementLayout.ElementMessage)
			if err != nil {
				t.Fatal(err)
			}
			wire := mustHex(t, tc.wire)
			msg := dynamicpb.NewMessage(md)
			ctx := &evalContext{schema: schema, context: map[string]bool{}}
			consumed, err := schema.decodeLayout(rule, md, msg, wire, ctx)
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if consumed != len(wire) {
				t.Fatalf("decode consumed %d/%d octets", consumed, len(wire))
			}
			got, err := schema.encodeLayout(rule, md, msg, ctx)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			if !bytes.Equal(got, wire) {
				t.Fatalf("round trip got % X, want % X", got, wire)
			}
		})
	}
}
