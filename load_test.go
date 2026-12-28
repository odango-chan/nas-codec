package nascodec

import (
	"sort"
	"sync"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

// TestLoadReadsProtocolMetadata verifies that Load accepts the descriptor's
// own schema metadata and enforces the registry generation implemented by the
// engine, without caller-supplied version or artifact identity options.
func TestLoadReadsProtocolMetadata(t *testing.T) {
	schema, err := Load(fixtureBytes(t))
	if err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	if got := schema.SchemaVersion(); got == "" {
		t.Fatal("loaded schema has no declared schema version")
	}
	if got := schema.RulesRegistryVersion(); got != ContractRulesRegistryVersion {
		t.Fatalf("registry version = %d, want engine version %d", got, ContractRulesRegistryVersion)
	}
}

// TestLoadRejectsInvalidDescriptors verifies structural failure modes.
func TestLoadRejectsInvalidDescriptors(t *testing.T) {
	if _, err := Load(nil); !IsCode(err, ErrInvalidDescriptor) {
		t.Fatalf("empty descriptor set = %v, want ErrInvalidDescriptor", err)
	}
	if _, err := Load([]byte{0xff, 0xff, 0xff}); !IsCode(err, ErrInvalidDescriptor) {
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
	if _, err := Load(raw); !IsCode(err, ErrInvalidDescriptor) {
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
	if _, err := Load(raw); !IsCode(err, ErrInvalidDescriptor) {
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
