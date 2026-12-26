package nascodec

import (
	"bytes"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
	"os"
	"slices"
	"testing"
)

const acceptQFD = "R-QFD-EPS-BEARER-IDENTITY-MO"
const acceptAddress = "R-PDUSESSESTACC-PDU-ADDRESS"

// Build a test-only variant of the input descriptor and pass it through normal Load.
// Preserve the direction predicate and scope. No production metadata is changed.
func acceptCandidate(t *testing.T, base *Schema, raw []byte) *Schema {
	t.Helper()
	types := new(protoregistry.Types)
	ext := dynamicpb.NewExtensionType(base.exts.file)
	if err := types.RegisterExtension(ext); err != nil {
		t.Fatal(err)
	}
	var set descriptorpb.FileDescriptorSet
	if err := (proto.UnmarshalOptions{Resolver: types}).Unmarshal(raw, &set); err != nil {
		t.Fatal(err)
	}
	changed := 0
	get := func(m protoreflect.Message, k protoreflect.Name) protoreflect.Value {
		return m.Get(m.Descriptor().Fields().ByName(k))
	}
	for _, f := range set.File {
		if f.GetName() != "nas_rules.proto" {
			continue
		}
		meta := f.GetOptions().ProtoReflect().Get(ext.TypeDescriptor()).Message()
		rules := get(meta, "rules").List()
		for i := 0; i < rules.Len(); i++ {
			r := rules.Get(i).Message()
			if get(r, "id").String() != acceptQFD {
				continue
			}
			bs := get(get(r, "condition").Message(), "bindings").List()
			if bs.Len() != 1 {
				t.Fatal("unexpected binding count")
			}
			b := bs.Get(0).Message()
			fd := b.Descriptor().Fields().ByName("presence_relation")
			if b.Get(fd).Enum() != protoreflect.EnumNumber(biconditional) {
				t.Fatal("baseline changed")
			}
			b.Set(fd, protoreflect.ValueOfEnum(protoreflect.EnumNumber(necessaryOnly)))
			changed++
		}
	}
	if changed != 1 {
		t.Fatalf("changed %d bindings", changed)
	}
	pb, err := proto.Marshal(&set)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Load(pb)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestPlacementAcceptRealRows(t *testing.T) {
	path := os.Getenv("NAS_PLACEMENT_DESCRIPTOR")
	if path == "" {
		t.Skip("requires PR52 descriptor")
	}
	read := func(p string) []byte {
		a, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		return a
	}
	raw := read(path)
	base, e := Load(raw)
	if e != nil {
		t.Fatal(e)
	}
	candidate := acceptCandidate(t, base, raw)
	rows, e := csv.NewReader(bytes.NewReader(read("testdata/corpus/samples.csv"))).ReadAll()
	if e != nil {
		t.Fatal(e)
	}
	refs := bytes.Split(read("testdata/golden/vectors.jsonl"), []byte("\n"))
	var good, missing, nfields int
	expect := func(row int, err error, rule string) {
		var issue *Error
		if !errors.As(err, &issue) || issue.RuleID != rule || string(issue.Code) != "MISSING_MANDATORY" {
			t.Fatalf("row %d expected %s got %v", row, rule, err)
		}
	}
	for _, i := range []int{192, 193, 238, 239, 310, 320, 321, 322, 323} {
		var ref struct {
			Row               int
			Sha, Name, Status string
			Values            map[string][]int64
		}
		if err := json.Unmarshal(refs[i-1], &ref); err != nil {
			t.Fatal(err)
		}
		if ref.Row != i || ref.Sha != rows[i][10] || ref.Status != "compare" || ref.Name != "PduSessionEstablishmentAccept" {
			t.Fatal(i)
		}
		wire, err := hex.DecodeString(rows[i][8])
		if err != nil {
			t.Fatal(err)
		}
		_, err = base.Decode(bytes.Clone(wire), DecodeOptions{})
		address := slices.Contains([]int{192, 193, 238, 320, 321}, i)
		if address {
			expect(i, err, acceptAddress)
		} else {
			expect(i, err, acceptQFD)
		}
		dec, err := candidate.Decode(bytes.Clone(wire), DecodeOptions{})
		if address {
			expect(i, err, acceptAddress)
			missing++
			// Derived control: keep source immutable. Add the address IE from row 323 after AMBR.
			wire = bytes.Join([][]byte{wire[:23], {0x29, 5, 1, 10, 60, 0, 1}, wire[23:]}, nil)
			dec, err = candidate.Decode(bytes.Clone(wire), DecodeOptions{})
		}
		if err != nil {
			t.Errorf("ACCEPT row=%d derived=%t decode %v", i, address, err)
			continue
		}
		m := dec.Message.ProtoReflect()
		if string(m.Descriptor().Name()) != ref.Name {
			t.Fatal(i)
		}
		if i == 239 {
			copyMsg := proto.Clone(dec.Message)
			field := func(m protoreflect.Message, key protoreflect.Name) protoreflect.Value {
				return m.Get(m.Descriptor().Fields().ByName(key))
			}
			rules := field(field(copyMsg.ProtoReflect(), "authorized_qos_rules").Message(), "qos_rules").List()
			filters := field(field(rules.Get(1).Message(), "packet_filters").Message(), "packet_filters").List()
			components := field(filters.Get(0).Message(), "components").List()
			if components.Len() != 2 {
				t.Fatal("expected two components")
			}
			for j, key := range []protoreflect.Name{"ipv4_remote_address", "ipv4_local_address"} {
				item := components.Get(j).Message()
				if !item.Has(item.Descriptor().Fields().ByName(key)) {
					t.Fatalf("wrong component %d", j)
				}
			}
			for j := 0; j < 2; j++ {
				item := components.Get(j).Message()
				orig := proto.Clone(item.Interface())
				fallback := item.Mutable(item.Descriptor().Fields().ByName("unknown")).Message()
				fallback.Set(fallback.Descriptor().Fields().ByName("type_identifier"), protoreflect.ValueOfUint32(254))
				fallback.Set(fallback.Descriptor().Fields().ByName("value"), protoreflect.ValueOfBytes(make([]byte, 8)))
				_, bad := candidate.Encode(copyMsg, EncodeOptions{})
				var fault *Error
				if !errors.As(bad, &fault) || fault.Code != ErrUnsupportedRule {
					t.Errorf("unknown component %d must fail closed: %v", j, bad)
				}
				components.Set(j, protoreflect.ValueOfMessage(orig.ProtoReflect()))
			}
		}
		if i == 239 {
			t.Logf("ACCEPT fixed=%t", candidate.fixedDiscriminatedList(candidate.rules["R-PACKET-FILTER-COMPONENT-ELEMENT"], componentsProbe(m)))
		}
		if i == 323 {
			// Upstream free5gc/nas ff5ea673 message/pdu_session_establishment_accept_test.go:558-613.
			const expected = `{"extended_protocol_discriminator":46,"pdu_session_identity":5,"procedure_transaction_identity":1,"message_type":194,"selected_pdu_session_type":{"pdu_session_type_value":1},"selected_ssc_mode":{"ssc_mode_value":1},"authorized_qos_rules":{"qos_rules":[{"qos_rule_identifier":1,"length_of_qos_rule":6,"rule_operation_code":1,"dqr":true,"number_of_packet_filters":1,"packet_filters":{"packet_filters":[{"direction":3,"identifier":1,"length_of_packet_filter_contents":1,"components":[{"match_all":{}}]}]},"qos_rule_precedence":255,"segregation":false,"qos_flow_identifier":9}]},"session_ambr":{"unit_for_session_ambr_for_downlink":6,"session_ambr_for_downlink":100,"unit_for_session_ambr_for_uplink":6,"session_ambr_for_uplink":200},"pdu_address":{"pdu_session_type_value":1,"pdu_address_ipv4":{"ipv4_address":"CjwAAQ=="}},"s_nssai":{"sst":1,"sd":66051},"authorized_qos_flow_descriptions":{"qos_flow_descriptions":[{"qos_flow_identifier":9,"operation_code":1,"e_bit":true,"number_of_parameters":1,"parameters":[{"identifier":1,"length":1,"five_qi":{"value":9}}]}]},"dnn":{"value":"CGludGVybmV0"}}`
			want := dynamicpb.NewMessage(m.Descriptor())
			if e := protojson.Unmarshal([]byte(expected), want); e != nil {
				t.Fatal(e)
			}
			if !proto.Equal(want, dec.Message) {
				t.Errorf("row 323 mismatch %v", dec.Message)
			}
			got, e := candidate.Encode(want, EncodeOptions{})
			if e != nil || !bytes.Equal(wire, got) {
				t.Errorf("row323 independent encode: %x %v", got, e)
			}
		}
		fields := 0
		for path, want := range ref.Values {
			got, e := goldenScalars(m, path)
			if e != nil || !slices.Equal(got, want) {
				t.Errorf("row %d %s got %v want %v err=%v", i, path, got, want, e)
			}
			fields += len(want)
		}
		out, e := candidate.Encode(dec.Message, EncodeOptions{})
		if e != nil {
			t.Errorf("ACCEPT row=%d encode %v", i, e)
			continue
		}
		same := bytes.Equal(out, wire)
		again, e := candidate.Decode(out, DecodeOptions{})
		if e != nil || !proto.Equal(dec.Message, again.Message) {
			t.Errorf("row %d semantic mismatch %v", i, e)
		}
		t.Logf("ACCEPT row=%d derived=%t independentScalars=%d bytesEqual=%t", i, address, fields, same)
		if !address {
			good++
			nfields += fields
		}
	}
	t.Logf("ACCEPT_SUMMARY originalDecoded=%d originalScalars=%d rejectedMissingAddress=%d", good, nfields, missing)
	if good != 4 || missing != 5 {
		t.Error("unexpected coverage")
	}

	// Keep all 408 original rows in the differential, including negative fixtures.
	type outcome struct{ stage, detail string }
	replay := func(s *Schema, b []byte) outcome {
		d, e := s.Decode(bytes.Clone(b), DecodeOptions{})
		if e != nil {
			return outcome{"decode", e.Error()}
		}
		out, e := s.Encode(d.Message, EncodeOptions{})
		if e != nil {
			return outcome{"encode", e.Error()}
		}
		if bytes.Equal(out, b) {
			return outcome{"match", ""}
		}
		return outcome{"diff", hex.EncodeToString(out)}
	}
	before, after := map[string]int{}, map[string]int{}
	var changed []int
	for i, r := range rows[1:] {
		wire, e := hex.DecodeString(r[8])
		if e != nil {
			t.Fatal(e)
		}
		a, b := replay(base, wire), replay(candidate, wire)
		before[a.stage]++
		after[b.stage]++
		if a != b {
			changed = append(changed, i+1)
		}
	}
	t.Logf("QFD_DIFF before=%v after=%v changed=%v", before, after, changed)
	if !slices.Equal(changed, []int{239, 310, 322, 323}) {
		t.Error("unexpected impact outside QFD rows")
	}
}

func componentsProbe(m protoreflect.Message) protoreflect.List {
	field := func(m protoreflect.Message, key protoreflect.Name) protoreflect.Value {
		return m.Get(m.Descriptor().Fields().ByName(key))
	}
	rules := field(field(m, "authorized_qos_rules").Message(), "qos_rules").List()
	filters := field(field(rules.Get(1).Message(), "packet_filters").Message(), "packet_filters").List()
	return field(filters.Get(0).Message(), "components").List()
}
