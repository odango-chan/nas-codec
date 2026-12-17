package nascodec

import (
	"os"
	"testing"
)

// FuzzLoadDescriptor exercises the Loader with the committed synthetic
// DescriptorSet and bounded mutations. Load is required to reject malformed
// inputs without panicking; it must never infer wire roles or coordinates.
func FuzzLoadDescriptor(f *testing.F) {
	data, err := os.ReadFile(fixtureDescriptorSetPath)
	if err != nil {
		f.Fatalf("cannot read fixture descriptor set: %v", err)
	}
	f.Add(data)
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 1<<20 {
			return
		}
		_, _ = Load(input, LoadOptions{})
	})
}
