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

// Example_parseValidate shows the two-step structural parse and post-parse
// validation flow. Parse consumes the complete wire structure without running
// the semantic presence walk. Validate can then be called with additional
// caller-supplied context; a missing key is incomplete validation, not a
// successful verification.
func Example_parseValidate() {
	descriptorSet, err := os.ReadFile("testdata/schema/example.descriptor.pb")
	if err != nil {
		log.Fatal(err)
	}
	schema, err := nascodec.Load(descriptorSet, nascodec.LoadOptions{})
	if err != nil {
		log.Fatal(err)
	}

	// The full synthetic Alpha message with its two context-conditioned IEs.
	wire, err := hex.DecodeString(
		"7e0601e12102ac2a22075a2300031122332405021123245625031001ab2601052a01012b0105")
	if err != nil {
		log.Fatal(err)
	}
	parsed, err := schema.Parse(wire, nascodec.DecodeOptions{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("parsed: %s\n", parsed.MessageType().Meta.Name)

	err = schema.Validate(parsed, nascodec.DecodeOptions{})
	fmt.Printf("validate without context: %s\n", nascodec.CodeOf(err))

	context := map[string]bool{"sample_feature_requested": true}
	if err := schema.Validate(parsed, nascodec.DecodeOptions{Context: context}); err != nil {
		log.Fatal(err)
	}
	fmt.Println("validate with context: ok")

	// Output:
	// parsed: SAMPLE ALPHA REQUEST
	// validate without context: MISSING_CONTEXT
	// validate with context: ok
}
