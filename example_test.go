package nascodec_test

import (
	"encoding/hex"
	"fmt"
	"log"
	"os"

	nascodec "github.com/odango-chan/nas-codec"
)

// Example shows the full codec flow against the synthetic example schema that
// ships in testdata/schema: load a caller-supplied FileDescriptorSet, decode one
// NAS message into a dynamic Protocol Buffers message, and encode it back to the
// same NAS octets.
func Example() {
	descriptorSet, err := os.ReadFile("testdata/schema/example.descriptor.pb")
	if err != nil {
		log.Fatal(err)
	}
	schema, err := nascodec.Load(descriptorSet, nascodec.LoadOptions{})
	if err != nil {
		log.Fatal(err)
	}

	wire, err := hex.DecodeString("7e0601e12102ac2a")
	if err != nil {
		log.Fatal(err)
	}
	context := map[string]bool{"sample_feature_requested": false, "sample_feature_forced": true}
	decoded, err := schema.Decode(wire, nascodec.DecodeOptions{Context: context})
	if err != nil {
		log.Fatal(err)
	}

	message := decoded.Message.ProtoReflect()
	infoField := message.Descriptor().Fields().ByName("alpha_info")
	info := message.Get(infoField).Message()
	payloadField := info.Descriptor().Fields().ByName("payload")

	fmt.Printf("message: %s\n", decoded.MessageType.Meta.Name)
	fmt.Printf("alpha_info.payload: %d\n", info.Get(payloadField).Uint())

	encoded, err := schema.Encode(decoded.Message, nascodec.EncodeOptions{Context: context})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("re-encoded: %x\n", encoded)

	// Output:
	// message: SAMPLE ALPHA REQUEST
	// alpha_info.payload: 42
	// re-encoded: 7e0601e12102ac2a
}
