package nascodec

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"sync"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

// TestLoadPinsOptionalDigest verifies that the engine has no default digest
// binding: an unpinned load succeeds, and a caller-supplied digest is verified
// strictly, case-insensitively.
func TestLoadPinsOptionalDigest(t *testing.T) {
	data := fixtureBytes(t)
	sum := sha256.Sum256(data)
	digest := hex.EncodeToString(sum[:])

	schema, err := Load(data, LoadOptions{})
	if err != nil {
		t.Fatalf("unpinned load: %v", err)
	}
	if got := schema.DescriptorSHA256(); got != digest {
		t.Errorf("reported digest = %q, want %q", got, digest)
	}
	if schema, err = Load(data, LoadOptions{ExpectedSHA256: digest}); err != nil {
		t.Fatalf("pinned load: %v", err)
	}
	if got := schema.DescriptorSHA256(); got != digest {
		t.Errorf("pinned digest = %q, want %q", got, digest)
	}
	upper := make([]byte, len(digest))
	for i := range digest {
		c := digest[i]
		if c >= 'a' && c <= 'f' {
			c -= 'a' - 'A'
		}
		upper[i] = c
	}
	if _, err := Load(data, LoadOptions{ExpectedSHA256: string(upper)}); err != nil {
		t.Fatalf("uppercase pinned digest: %v", err)
	}

	if _, err := Load(data, LoadOptions{ExpectedSHA256: "0000000000000000000000000000000000000000000000000000000000000000"}); !IsCode(err, ErrDescriptorDigestMismatch) {
		t.Fatalf("wrong pinned digest = %v, want ErrDescriptorDigestMismatch", err)
	}
}

// TestLoadVersionGates verifies caller-controlled schema and registry version
// acceptance. The engine has no built-in schema-version pin.
func TestLoadVersionGates(t *testing.T) {
	data := fixtureBytes(t)

	if _, err := Load(data, LoadOptions{SupportedSchemaVersions: []string{"1.0.0"}}); err != nil {
		t.Fatalf("accepted schema version: %v", err)
	}
	if _, err := Load(data, LoadOptions{SupportedSchemaVersions: []string{"9.9.9"}}); !IsCode(err, ErrUnsupportedSchemaVersion) {
		t.Fatalf("unexpected schema version = %v, want ErrUnsupportedSchemaVersion", err)
	}
	if _, err := Load(data, LoadOptions{SupportedRegistryVersions: []uint32{ContractRulesRegistryVersion}}); err != nil {
		t.Fatalf("accepted registry version: %v", err)
	}
	if _, err := Load(data, LoadOptions{SupportedRegistryVersions: []uint32{99}}); !IsCode(err, ErrUnsupportedRegistryVersion) {
		t.Fatalf("unsupported registry version = %v, want ErrUnsupportedRegistryVersion", err)
	}
}

// TestLoadRejectsInvalidDescriptors verifies structural failure modes.
func TestLoadRejectsInvalidDescriptors(t *testing.T) {
	if _, err := Load(nil, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
		t.Fatalf("empty descriptor set = %v, want ErrInvalidDescriptor", err)
	}
	if _, err := Load([]byte{0xff, 0xff, 0xff}, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
		t.Fatalf("garbage descriptor set = %v, want ErrInvalidDescriptor", err)
	}

	set := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(fixtureBytes(t), set); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	// Without the schema file there is no schema file option.
	withoutSchema := &descriptorpb.FileDescriptorSet{}
	for _, file := range set.File {
		if file.GetName() != "testdata/schema/example.proto" {
			withoutSchema.File = append(withoutSchema.File, file)
		}
	}
	raw, err := proto.Marshal(withoutSchema)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if _, err := Load(raw, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
		t.Fatalf("descriptor set without schema file option = %v, want ErrInvalidDescriptor", err)
	}

	// Without the contract file the option extensions cannot be resolved.
	withoutContract := &descriptorpb.FileDescriptorSet{}
	for _, file := range set.File {
		if file.GetName() != "nascodec/v1/nas_options.proto" {
			withoutContract.File = append(withoutContract.File, file)
		}
	}
	raw, err = proto.Marshal(withoutContract)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if _, err := Load(raw, LoadOptions{}); !IsCode(err, ErrInvalidDescriptor) {
		t.Fatalf("descriptor set without options contract = %v, want ErrInvalidDescriptor", err)
	}
}

// TestSchemaConcurrentUse verifies that a loaded Schema is immutable and safe
// for concurrent Decode/Encode calls.
func TestSchemaConcurrentUse(t *testing.T) {
	schema := loadFixture(t)
	wire := mustHex(t, alphaFullWire)
	const workers = 8
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			decoded, err := schema.Decode(wire, DecodeOptions{Context: alphaFullContext})
			if err != nil {
				errs <- err
				return
			}
			encoded, err := schema.Encode(decoded.Message, EncodeOptions{Context: alphaFullContext})
			if err != nil {
				errs <- err
				return
			}
			if string(encoded) != string(wire) {
				errs <- errRoundTripMismatch
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent use: %v", err)
	}
}

type roundTripError struct{}

func (roundTripError) Error() string { return "concurrent round trip mismatch" }

var errRoundTripMismatch = roundTripError{}

// TestFixtureDescriptorSetIsSelfContained documents the rights boundary of the
// committed test artifact: the descriptor set contains only the synthetic
// schema, the public contract and the third-party descriptor.proto import. No
// restricted NAS schema, evidence or generated protocol model is bundled.
func TestFixtureDescriptorSetIsSelfContained(t *testing.T) {
	set := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(fixtureBytes(t), set); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}
	var got []string
	for _, file := range set.File {
		got = append(got, file.GetName())
	}
	sort.Strings(got)
	want := []string{
		"google/protobuf/descriptor.proto",
		"nascodec/v1/nas_options.proto",
		"testdata/schema/example.proto",
	}
	if len(got) != len(want) {
		t.Fatalf("descriptor set files = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("descriptor set files = %v, want %v", got, want)
		}
	}
}
