package nascodec

import (
	"bytes"
	"encoding/binary"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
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
				for _, id := range []uint32{3, 5, 10, 12, 13, 16, 17, 23} {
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
	// Keep outer IE framing intact while overstating the final container's length.
	bad, err := hex.DecodeString(rows[310][8])
	if err != nil {
		t.Fatal(err)
	}
	offset := bytes.Index(bad, []byte{0, 16, 2, 5, 0x4e})
	if offset < 0 {
		t.Fatal("MTU fixture changed")
	}
	bad[offset+2] = 3
	if _, err := s.Decode(bad, DecodeOptions{}); err == nil {
		t.Error("MTU payload crossed ePCO boundary")
	}
	// Compare only the ePCO submessage for other message families.
	checkPair := func(i int, wire []byte) {
		dec, e := s.Decode(bytes.Clone(wire), DecodeOptions{})
		if e != nil {
			t.Errorf("pair %d: %v", i, e)
			return
		}
		m := dec.Message.ProtoReflect()
		fd := m.Descriptor().Fields().ByName("extended_protocol_configuration_options")
		if fd == nil || !m.Has(fd) {
			t.Errorf("pair %d missing ePCO", i)
			return
		}
		got := m.Get(fd).Message()
		want := dynamicpb.NewMessage(got.Descriptor())
		sJSON := `{"additional_parameters":[{"container_identifier":13,"length":4,"unknown":{"contents":"CAgICA=="}},{"container_identifier":16,"length":2,"unknown":{"contents":"BXg="}}]}`
		if slices.Contains([]int{329, 343, 351, 357}, i) {
			sJSON = `{"additional_parameters":[{"container_identifier":13,"length":0,"unknown":{}},{"container_identifier":16,"length":0,"unknown":{}}]}`
		}
		// Fixed expectations from the original payloads and Wireshark PDML.
		// IPCP remains a protocol option. The first container ends that list.
		switch i {
		case 236:
			sJSON = `{"additional_parameters":[{"container_identifier":10,"length":0,"unknown":{}},{"container_identifier":13,"length":0,"unknown":{}}]}`
		case 247:
			sJSON = `{"additional_parameters":[{"container_identifier":10,"length":0,"unknown":{}},{"container_identifier":3,"length":0,"unknown":{}},{"container_identifier":13,"length":0,"unknown":{}}]}`
		case 328, 336, 340, 349, 355:
			sJSON = `{"protocol_options":[{"protocol_identifier":32801,"length":16,"contents":"AQAAEIEGAAAAAIMGAAAAAA=="}],"additional_parameters":[{"container_identifier":13,"length":0,"unknown":{}},{"container_identifier":10,"length":0,"unknown":{}},{"container_identifier":5,"length":0,"unknown":{}},{"container_identifier":16,"length":0,"unknown":{}},{"container_identifier":17,"length":0,"unknown":{}},{"container_identifier":23,"length":1,"unknown":{"contents":"AQ=="}},{"container_identifier":35,"length":0,"qos_rules_two_octet_length_support":{}},{"container_identifier":36,"length":0,"qos_flow_descriptions_two_octet_length_support":{}}]}`
		}
		if e := protojson.Unmarshal([]byte(sJSON), want); e != nil {
			t.Fatal(e)
		}
		if !proto.Equal(got.Interface(), want) {
			t.Errorf("pair %d: %v", i, got.Interface())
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
		if slices.Contains([]int{236, 247, 328, 336, 340, 349, 355, 324, 325, 329, 330, 333, 337, 338, 339, 343, 351, 352, 353, 357}, i+1) {
			checkPair(i+1, wire)
		}
		a, b, x := replay(qfd, wire)
		c, d, y := replay(s, wire)
		counts[c]++
		if c == "encode" {
			checkRegCapabilities(t, s, i+1, wire, d)
		}
		if c != "match" {
			t.Logf("REPLAY_ROW %d %s %s %s", i+1, c, r[7], d)
		}
		if slices.Contains([]int{310, 322, 324, 325, 329, 330, 333, 337, 338, 339, 343, 351, 352, 353, 357}, i+1) {
			checkEpcoNames(t, s, i+1, wire)
		}
		if a != c || b != d {
			t.Errorf("EPCO row %d outcome %s -> %s %s", i+1, a, c, d)
		}
		if x != y {
			changed = append(changed, i+1)
		}
	}
	t.Logf("EPCO outcomes=%v objectChanges=%v", counts, changed)
	if !slices.Equal(changed, []int{236, 247, 310, 322, 324, 325, 328, 329, 330, 333, 336, 337, 338, 339, 340, 343, 349, 351, 352, 353, 355, 357}) {
		t.Fatal("missing expected corrections")
	}
}

// Independent test view, not a change to the public message schema.
// TS 24.501: direction comes from the 5GSM message, never the payload length.
func checkEpcoNames(t *testing.T, s *Schema, row int, b []byte) {
	t.Helper()
	d, e := s.Decode(bytes.Clone(b), DecodeOptions{})
	if e != nil {
		t.Fatal(e)
	}
	get := func(m protoreflect.Message, n protoreflect.Name) protoreflect.Value {
		return m.Get(m.Descriptor().Fields().ByName(n))
	}
	m := d.Message.ProtoReflect()
	params := get(get(m, "extended_protocol_configuration_options").Message(), "additional_parameters").List()
	if params.Len() != 2 {
		t.Fatalf("row %d DNS/MTU count", row)
	}
	value := func(i int, id uint64) []byte {
		p := params.Get(i).Message()
		if get(p, "container_identifier").Uint() != id {
			t.Fatalf("row %d unexpected id", row)
		}
		return get(get(p, "unknown").Message(), "contents").Bytes()
	}
	dns, mtu := value(0, 13), value(1, 16)
	switch m.Descriptor().Name() {
	case "PduSessionModificationCommandReject", "PduSessionModificationComplete", "PduSessionModificationRequest", "PduSessionReleaseComplete", "PduSessionReleaseRequest":
		// free5gc/nas ff5ea673 message/pdu_session_modification_complete_test.go:75
		// uses FromNw in an uplink message. Keep it as a conflicting source fixture.
		if row == 337 {
			if m.Descriptor().Name() != "PduSessionModificationComplete" || !bytes.Equal(dns, []byte{8, 8, 8, 8}) || !bytes.Equal(mtu, []byte{5, 120}) {
				t.Fatal("direction-conflict fixture changed")
			}
			t.Logf("EPCO_NAME row=%d source_direction_conflict", row)
			return
		}
		if len(dns) != 0 || len(mtu) != 0 {
			t.Fatalf("row %d unexpected request data", row)
		}
		t.Logf("EPCO_NAME row=%d dns_server_ipv4_address_request ipv4_link_mtu_request", row)
	case "PduSessionEstablishmentAccept", "PduSessionEstablishmentReject", "PduSessionModificationCommand", "PduSessionModificationReject", "PduSessionReleaseReject":
		expected := uint16(1400)
		if row == 310 {
			expected = 1358
		}
		if !bytes.Equal(dns, []byte{8, 8, 8, 8}) || len(mtu) != 2 || binary.BigEndian.Uint16(mtu) != expected {
			t.Fatalf("row %d DNS/MTU mismatch", row)
		}
		t.Logf("EPCO_NAME row=%d dns_server_ipv4_address=8.8.8.8 ipv4_link_mtu=%d", row, expected)
	default:
		t.Fatalf("row %d unknown direction %s", row, m.Descriptor().Name())
	}
}

// Raw IE presence cross-checked against original samples (including type 1 IE).
// These derived controls test ordering of failures, not a production repair.
func checkRegCapabilities(t *testing.T, s *Schema, row int, wire []byte, first string) {
	t.Helper()
	hasMM := slices.Contains([]int{377, 386}, row)
	hasSec := slices.Contains([]int{111, 124, 130, 225, 376, 385}, row)
	const mmRule = "R-REGREQ-FIVE-GMM-CAPABILITY"
	const secRule = "R-REGREQ-UE-SECURITY-CAPABILITY"
	check := func(b []byte, mm, sec bool) ([]byte, error) {
		d, e := s.Decode(bytes.Clone(b), DecodeOptions{})
		if e != nil {
			t.Fatalf("REG %d decode %v", row, e)
		}
		m := d.Message.ProtoReflect()
		for n, v := range map[protoreflect.Name]bool{"five_gmm_capability": mm, "ue_security_capability": sec} {
			fd := m.Descriptor().Fields().ByName(n)
			if fd == nil || m.Has(fd) != v {
				t.Fatalf("REG %d unexpected presence %s expected %t", row, n, v)
			}
		}
		return s.Encode(d.Message, EncodeOptions{})
	}
	expect := mmRule
	if hasMM {
		expect = secRule
	}
	if !strings.Contains(first, expect) {
		t.Fatalf("REG %d first error %s", row, first)
	}
	check(wire, hasMM, hasSec)
	end := 6 + int(binary.BigEndian.Uint16(wire[4:6]))
	insert := func(ies ...byte) []byte { return append(append(bytes.Clone(wire[:end]), ies...), wire[end:]...) }
	var add []byte
	if !hasMM {
		add = []byte{0x10, 1, 0}
		if !hasSec {
			_, e := check(insert(add...), true, false)
			if e == nil || !strings.Contains(e.Error(), secRule) {
				t.Errorf("REG %d second error %v", row, e)
			}
		}
	}
	if !hasSec {
		add = append(add, 0x2e, 2, 0x20, 0x20)
	}
	out, e := check(insert(add...), true, true)
	if e != nil {
		t.Errorf("REG %d supplemented: %v", row, e)
		return
	}
	again, err := check(out, true, true)
	if err != nil || !bytes.Equal(again, out) {
		t.Errorf("REG %d unstable control %v", row, err)
	}
	t.Logf("REG_CONTROL row=%d type=%d mm=%t sec=%t", row, wire[3]&7, hasMM, hasSec)
	if row == 111 {
		// Same mandatory prefix, no optional fields. Only the low three bits change.
		for _, typ := range []byte{1, 2, 3} {
			b := bytes.Clone(wire[:end])
			b[3] = b[3]&0xf8 | typ
			o, err := check(b, false, false)
			if typ == 3 {
				if err != nil || !bytes.Equal(b, o) {
					t.Errorf("REG periodic %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), mmRule) {
				t.Errorf("REG type %d %v", typ, err)
			}
		}
	}
}
