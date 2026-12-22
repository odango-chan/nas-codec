package nascodec

import (
	"os"
	"testing"
)

// FuzzLoadDescriptor exercises the Loader with every committed synthetic
// DescriptorSet and bounded mutations. The fixtures cover the basic example,
// the envelope/framing wrapper, the container/rule-registry shapes and the
// Phase 2-C type-only/repeated-IE shape. Load is required to reject malformed
// inputs without panicking; it must never infer wire roles or coordinates.
func FuzzLoadDescriptor(f *testing.F) {
	for _, path := range []string{
		fixtureDescriptorSetPath,
		framingDescriptorSetPath,
		containerFixtureDescriptorSetPath,
		wireFixtureDescriptorPath,
		phase2d1FixtureDescriptorPath,
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			f.Fatalf("cannot read fixture descriptor set %s: %v", path, err)
		}
		f.Add(data)
	}
	// The NewNAS descriptor is generated from its example source and is
	// git-ignored. Use it as an extra seed when the generator has run; the
	// fuzz target must still start from a clean checkout.
	if newNAS, err := os.ReadFile("examples/newnas/schema/newnas.descriptor.pb"); err == nil {
		f.Add(newNAS)
	}
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 1<<20 {
			return
		}
		_, _ = Load(input, LoadOptions{})
	})
}
