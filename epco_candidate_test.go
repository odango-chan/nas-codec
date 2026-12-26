package nascodec

import (
	"bytes"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

func epcoCandidate(t *testing.T, qfd *Schema) *Schema {
	t.Helper()
	types := new(protoregistry.Types)
	fileExt := dynamicpb.NewExtensionType(qfd.exts.file)
	fieldExt := dynamicpb.NewExtensionType(qfd.exts.field)
	for _, ext := range []protoreflect.ExtensionType{fileExt, fieldExt} {
		if err := types.RegisterExtension(ext); err != nil {
			t.Fatal(err)
		}
	}
	var set descriptorpb.FileDescriptorSet
	if err := (proto.UnmarshalOptions{Resolver: types}).Unmarshal(qfd.raw, &set); err != nil {
		t.Fatal(err)
	}
	get := func(m protoreflect.Message, k protoreflect.Name) protoreflect.Value {
		return m.Get(m.Descriptor().Fields().ByName(k))
	}
	boundaries, fallbacks := 0, 0
	for _, f := range set.File {
		if f.GetName() == "nas_5gsm_ies.proto" {
			for _, m := range f.MessageType {
				if m.GetName() != "AdditionalParameter" {
					continue
				}
				for _, field := range m.Field {
					if field.GetName() != "unknown" {
						continue
					}
					meta := field.GetOptions().ProtoReflect().Get(fieldExt.TypeDescriptor()).Message()
					fd := meta.Descriptor().Fields().ByName("delegation_rule_id")
					if meta.Get(fd).String() != "" {
						t.Fatal("fallback already declared")
					}
					meta.Set(fd, protoreflect.ValueOfString("R-DELEGATED-UNKNOWN-EPCO-CONTAINER"))
					fallbacks++
				}
			}
		}
		if f.GetName() != "nas_rules.proto" {
			continue
		}
		rules := get(f.GetOptions().ProtoReflect().Get(fileExt.TypeDescriptor()).Message(), "rules").List()
		for i := 0; i < rules.Len(); i++ {
			r := rules.Get(i).Message()
			if get(r, "id").String() != "R-EPCO-CONTAINER-LAYOUT" {
				continue
			}
			steps := get(get(r, "element_layout").Message(), "steps").List()
			for j := 0; j < steps.Len(); j++ {
				step := steps.Get(j).Message()
				if get(step, "field").String() != "protocol_options" {
					continue
				}
				ids := get(step, "terminator_values").List()
				for _, id := range []uint32{13, 16} {
					ids.Append(protoreflect.ValueOfUint32(id))
				}
				boundaries++
			}
		}
	}
	if boundaries != 1 || fallbacks != 1 {
		t.Fatalf("unexpected change counts %d %d", boundaries, fallbacks)
	}
	pb, e := proto.Marshal(&set)
	if e != nil {
		t.Fatal(e)
	}
	s, e := Load(pb)
	if e != nil {
		t.Fatal(e)
	}
	return s
}

func TestPlacementEpcoRealCorpus(t *testing.T) {
	p := os.Getenv("NAS_PLACEMENT_DESCRIPTOR")
	if p == "" {
		t.Skip("requires PR52 descriptor")
	}
	read := func(p string) []byte {
		a, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		return a
	}
	raw := read(p)
	base, e := Load(raw)
	if e != nil {
		t.Fatal(e)
	}
	qfd := acceptCandidate(t, base, raw)
	s := epcoCandidate(t, qfd)
	rows, e := csv.NewReader(bytes.NewReader(read("testdata/corpus/samples.csv"))).ReadAll()
	if e != nil || len(rows) != 409 {
		t.Fatal("invalid corpus")
	}
	for _, i := range []int{239, 310, 322, 323} {
		wire, err := hex.DecodeString(rows[i][8])
		if err != nil {
			t.Fatal(err)
		}
		want := dynamicpb.NewMessage(s.messages["ca.protocol.nas.v1.PduSessionEstablishmentAccept"].Desc)
		if err := protojson.Unmarshal(read("testdata/golden/accept/"+strconv.Itoa(i)+".json"), want); err != nil {
			t.Fatal(err)
		}
		dec, err := s.Decode(bytes.Clone(wire), DecodeOptions{})
		if err != nil {
			t.Errorf("EPCO row %d decode: %v", i, err)
		} else if !proto.Equal(want, dec.Message) {
			t.Errorf("EPCO row %d full object mismatch: %v", i, dec.Message)
		}
		expected := wire
		if i == 322 {
			expected, _ = hex.DecodeString("2e0501c211000901000631310101ff09060600640600c859002905010a3c0001220401010203780004010203047900060920410101097b000d80000d04080808080010020578250908696e7465726e6574170101")
		}
		out, err := s.Encode(want, EncodeOptions{})
		if err != nil || !bytes.Equal(out, expected) {
			t.Errorf("EPCO row %d independent encode: %v bytes=%x", i, err, out)
		}
	}
	replay := func(sc *Schema, b []byte) (string, string, string) {
		d, err := sc.Decode(bytes.Clone(b), DecodeOptions{})
		if err != nil {
			return "decode", err.Error(), ""
		}
		jsonBytes, err := protojson.Marshal(d.Message)
		if err != nil {
			t.Fatal(err)
		}
		out, err := sc.Encode(d.Message, EncodeOptions{})
		if err != nil {
			return "encode", err.Error(), string(jsonBytes)
		}
		if bytes.Equal(b, out) {
			return "match", "", string(jsonBytes)
		}
		return "diff", fmt.Sprintf("%x", out), string(jsonBytes)
	}
	counts := map[string]int{}
	var changed []int
	for i, r := range rows[1:] {
		wire, err := hex.DecodeString(r[8])
		if err != nil {
			t.Fatal(err)
		}
		a, b, x := replay(qfd, wire)
		c, d, y := replay(s, wire)
		counts[c]++
		if a != c || b != d {
			t.Errorf("EPCO row %d outcome %s -> %s %s", i+1, a, c, d)
		}
		if x != y {
			changed = append(changed, i+1)
		}
	}
	t.Logf("EPCO outcomes=%v objectChanges=%v", counts, changed)
	if !slices.Contains(changed, 310) || !slices.Contains(changed, 322) {
		t.Fatal("missing expected corrections")
	}
}
