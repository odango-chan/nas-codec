package nascodec

import (
	"bytes"
	"testing"
)

func TestCIoTSharedDiscriminator(t *testing.T) {
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("external NAS descriptor unavailable")
	}
	for _, hex := range []string{
		"7e004f016f0305a1b2",
		"7e004f016f031fffb2",
		"7e004f016f0320a1b2",
		"7e004f016f044001a1b2",
	} {
		t.Run(hex, func(t *testing.T) {
			wire := mustHex(t, hex)
			decoded, err := schema.Decode(wire, DecodeOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if hex == "7e004f016f0305a1b2" {
				root := decoded.Message.ProtoReflect()
				ie := root.Get(root.Descriptor().Fields().ByName("ciot_small_data_container")).Message()
				body := ie.Get(ie.Descriptor().Fields().ByName("control_plane_user_data")).Message()
				fields := body.Descriptor().Fields()
				if got := body.Get(fields.ByName("pdu_session_identity")).Enum(); got != 5 {
					t.Fatalf("PDU session identity = %d, want 5", got)
				}
				if got := body.Get(fields.ByName("control_plane_user_data")).Bytes(); !bytes.Equal(got, []byte{0xa1, 0xb2}) {
					t.Fatalf("payload = %x, want a1b2", got)
				}
			}
			got, err := schema.Encode(decoded.Message, EncodeOptions{})
			if err != nil || !bytes.Equal(got, wire) {
				t.Fatalf("Encode = %x, %v; want %x", got, err, wire)
			}
		})
	}
}
