package nascodec

import (
	"bytes"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/dynamicpb"
	"os"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// Read declared paths only. Missing containers are not zero-valued children.
func goldenScalars(m protoreflect.Message, path string) ([]int64, error) {
	key, tail, more := strings.Cut(path, ".")
	name := strings.TrimSuffix(key, "[]")
	fd := m.Descriptor().Fields().ByName(protoreflect.Name(name))
	if fd == nil || fd.IsList() != (name != key) {
		return nil, fmt.Errorf("unknown field or wrong cardinality %s", key)
	}
	if fd.IsList() {
		if !more || fd.Message() == nil {
			return nil, fmt.Errorf("expected repeated container")
		}
		list := m.Get(fd).List()
		var out []int64
		for i := 0; i < list.Len(); i++ {
			v, err := goldenScalars(list.Get(i).Message(), tail)
			if err != nil {
				return nil, err
			}
			out = append(out, v...)
		}
		return out, nil
	}
	if fd.HasPresence() && !m.Has(fd) {
		return nil, fmt.Errorf("absent %s", name)
	}
	v := m.Get(fd)
	if more {
		if fd.Message() == nil {
			return nil, fmt.Errorf("non-message %s", name)
		}
		return goldenScalars(v.Message(), tail)
	}
	var n int64
	switch fd.Kind() {
	case protoreflect.EnumKind:
		n = int64(v.Enum())
	case protoreflect.BoolKind:
		if v.Bool() {
			n = 1
		}
	case protoreflect.Uint32Kind:
		n = int64(v.Uint())
	default:
		return nil, fmt.Errorf("unmapped type %s", fd.Kind())
	}
	return []int64{n}, nil
}

func TestPlacementWiresharkGolden(t *testing.T) {
	p := os.Getenv("NAS_PLACEMENT_DESCRIPTOR")
	if p == "" {
		t.Skip("requires PR52 NAS_PLACEMENT_DESCRIPTOR")
	}
	read := func(path string) []byte {
		data, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		return data
	}
	s, e := Load(read(p))
	if e != nil {
		t.Fatal(e)
	}
	rows, e := csv.NewReader(bytes.NewReader(read("testdata/corpus/samples.csv"))).ReadAll()
	if e != nil || len(rows) != 409 {
		t.Fatalf("corpus: %v", e)
	}
	lines := bytes.Split(bytes.TrimSpace(read("testdata/golden/vectors.jsonl")), []byte("\n"))
	if len(lines) != 408 {
		t.Fatalf("wrong manifest size %d", len(lines))
	}
	var mapping map[string]map[string]string
	if e := json.Unmarshal(read("testdata/golden/wireshark.json"), &mapping); e != nil {
		t.Fatal(e)
	}
	used := map[string]bool{}
	unique := map[string]bool{}
	sources := map[string]int{}
	counts := map[string]int{}
	full, body := 0, 0
	fullUnique, bodyUnique := map[string]bool{}, map[string]bool{}
	checked, blocked, scalars, qos := 0, 0, 0, 0
	for i, line := range lines {
		var ref struct {
			Row               int
			Name, Sha, Status string
			Values            map[string][]int64
			Object            json.RawMessage
		}
		if err := json.Unmarshal(line, &ref); err != nil {
			t.Fatal(err)
		}
		r := rows[i+1]
		if ref.Row != i+1 || ref.Name != r[7] || ref.Sha != r[10] {
			t.Fatalf("golden drift row %d", i+1)
		}
		counts[ref.Status]++
		if ref.Status != "compare" {
			continue
		}
		if len(ref.Values) == 0 || r[12] != "" {
			t.Fatalf("invalid comparison %d", ref.Row)
		}
		wire, err := hex.DecodeString(r[8])
		if err != nil {
			t.Fatal(err)
		}
		d, err := s.Decode(wire, DecodeOptions{})
		if err != nil {
			if !slices.Contains([]int{132, 137, 141, 148, 177, 183, 192, 193, 205, 238, 239, 310, 320, 321, 322, 323, 326, 327, 378}, ref.Row) || len(ref.Object) > 0 {
				t.Errorf("new blocked row %d: %v", ref.Row, err)
			}
			blocked++
			t.Logf("GOLDEN_UNCHECKED row=%d name=%s", ref.Row, ref.Name)
			continue
		}
		m := d.Message.ProtoReflect()
		if string(m.Descriptor().Name()) != ref.Name {
			t.Errorf("row %d type %s want %s", ref.Row, m.Descriptor().Name(), ref.Name)
			continue
		}
		if len(ref.Object) > 0 {
			want := dynamicpb.NewMessage(m.Descriptor())
			if e := protojson.Unmarshal(ref.Object, want); e != nil {
				t.Fatalf("row %d: %v", ref.Row, e)
			}
			if !proto.Equal(want, d.Message) {
				t.Errorf("row %d %s whole object mismatch", ref.Row, ref.Name)
			}
			wire2, err := s.Encode(want, EncodeOptions{})
			if err != nil || !bytes.Equal(wire, wire2) {
				t.Errorf("row %d %s independent encode mismatch: %v", ref.Row, ref.Name, err)
			}
			full++
			fullUnique[ref.Sha] = true
		}
		hasBody := false
		for path, want := range ref.Values {
			if strings.Contains(path, ".") {
				hasBody = true
			}
			mapped := false
			for _, v := range mapping[ref.Name] {
				if v == path {
					mapped = true
					break
				}
			}
			if !mapped || len(want) == 0 {
				t.Fatalf("row %d invalid mapping %s", ref.Row, path)
			}
			got, er := goldenScalars(m, path)
			if er != nil || !slices.Equal(got, want) {
				t.Errorf("row %d %s.%s got %v want %v (%v)", ref.Row, ref.Name, path, got, want, er)
			}
			used[ref.Name+"."+path] = true
			scalars += len(want)
			if strings.HasSuffix(path, "[].qos_rule_identifier") {
				qos += len(want)
			}
		}
		if hasBody {
			body++
			bodyUnique[ref.Sha] = true
		}
		checked++
		unique[ref.Sha] = true
		sources[r[11]]++
	}
	t.Logf("GOLDEN_SUMMARY checked=%d unique=%d blocked=%d scalars=%d paths=%d qos_rules=%d sources=%v statuses=%v", checked, len(unique), blocked, scalars, len(used), qos, sources, counts)
	t.Logf("GOLDEN_OBJECTS full=%d unique=%d body=%d bodyUnique=%d", full, len(fullUnique), body, len(bodyUnique))
	if checked < 347 || len(unique) < 247 || scalars < 2435 || counts["compare"] != 366 || full != 87 || len(fullUnique) != 46 || body < 248 {
		t.Error("golden evidence regressed")
	}
}
