package nascodec

import (
	"bytes"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"os"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

// TestPlacementCorpusOracle uses the PR52 descriptor selected by the existing CI job.
// The object literals are transcribed from free5gc/nas@ff5ea67383b7b5841247aab712889890b4c67d55
// message tests. CSV columns file,line identify the upstream byte literal for each row.
// Rows 259 and 278 use marshal fixtures only: the unmarshal examples disagree on type.
// No runtime dependency on free5gc. Never feed decoded data to the encode assertion.
func TestPlacementCorpusOracle(t *testing.T) {
	path := os.Getenv("NAS_PLACEMENT_DESCRIPTOR")
	if path == "" {
		t.Skip("set NAS_PLACEMENT_DESCRIPTOR to the PR52 descriptor")
	}
	pb, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Load(pb)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open("testdata/corpus/samples.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil || len(rows) != 409 {
		t.Fatalf("corpus rows including header=%d err=%v", len(rows), err)
	}
	fixtures := []struct {
		input, output      int
		name, wire, object string
	}{
		{259, 259, "FiveGmmStatus", "7e006403", `{"extended_protocol_discriminator":126,"message_type":100,"five_gmm_cause":{"cause_value":3}}`},
		{260, 261, "FiveGsmStatus", "2e0101d632", `{"extended_protocol_discriminator":46,"pdu_session_identity":1,"procedure_transaction_identity":1,"message_type":214,"five_gsm_cause":{"cause":50}}`},
		{262, 264, "AuthenticationFailure", "7e005947", `{"extended_protocol_discriminator":126,"message_type":89,"five_gmm_cause":{"cause_value":71}}`},
		{263, 265, "AuthenticationFailure", "7e005947300e0b326466fbc08000849e28495fb1", `{"extended_protocol_discriminator":126,"message_type":89,"five_gmm_cause":{"cause_value":71},"authentication_failure_parameter":{"value":"CzJkZvvAgACEnihJX7E="}}`},
		{278, 278, "ConfigurationUpdateComplete", "7e0055", `{"extended_protocol_discriminator":126,"message_type":85}`},
		{279, 280, "DeregistrationAcceptUeOriginating", "7e0046", `{"extended_protocol_discriminator":126,"message_type":70}`},
		{281, 282, "DeregistrationAcceptUeTerminated", "7e0048", `{"extended_protocol_discriminator":126,"message_type":72}`},
		{291, 292, "IdentityRequest", "7e005b01", `{"extended_protocol_discriminator":126,"message_type":91,"identity_type":{"type_ofidentity":1}}`},
		{301, 305, "NotificationResponse", "7e0066", `{"extended_protocol_discriminator":126,"message_type":102}`},
		{306, 308, "Notification", "7e006500", `{"extended_protocol_discriminator":126,"message_type":101,"access_type":{"access_type":0}}`},
		{307, 309, "Notification", "7e006501", `{"extended_protocol_discriminator":126,"message_type":101,"access_type":{"access_type":1}}`},
		{332, 335, "PduSessionModificationCommand", "2e0501cb", `{"extended_protocol_discriminator":46,"pdu_session_identity":5,"procedure_transaction_identity":1,"message_type":203}`},
		{342, 345, "PduSessionModificationRequest", "2e0501c9", `{"extended_protocol_discriminator":46,"pdu_session_identity":5,"procedure_transaction_identity":1,"message_type":201}`},
		{348, 350, "PduSessionReleaseComplete", "2e01bfd4", `{"extended_protocol_discriminator":46,"pdu_session_identity":1,"procedure_transaction_identity":191,"message_type":212}`},
		{372, 373, "RegistrationComplete", "7e0043", `{"extended_protocol_discriminator":126,"message_type":67}`},
		{396, 397, "SecurityModeReject", "7e005f47", `{"extended_protocol_discriminator":126,"message_type":95,"five_gmm_cause":{"cause_value":71}}`},
		{266, 267, "AuthenticationReject", "7e005878000401020304", `{"extended_protocol_discriminator":126,"message_type":88,"eap_message":{"value":"AQIDBA=="}}`},
		{272, 273, "AuthenticationResponse", "7e00572d109b561f8c6172c3a88fa0c241c21ec13678000401020304", `{"extended_protocol_discriminator":126,"message_type":87,"authentication_response_parameter":{"value":"m1YfjGFyw6iPoMJBwh7BNg=="},"eap_message":{"value":"AQIDBA=="}}`},
		{354, 356, "PduSessionReleaseRequest", "2e01bfd15924", `{"extended_protocol_discriminator":46,"message_type":209,"pdu_session_identity":1,"procedure_transaction_identity":191,"five_gsm_cause":{"cause":36}}`},
		{374, 375, "RegistrationReject", "7e0044475f010616012c78000401020304", `{"extended_protocol_discriminator":126,"message_type":68,"five_gmm_cause":{"cause_value":71},"t3346_value":{"value":"Bg=="},"t3502_value":{"value":"LA=="},"eap_message":{"value":"AQIDBA=="}}`},
		{403, 404, "ServiceReject", "7e004d47500202aa5f012c780004010203046b012c", `{"extended_protocol_discriminator":126,"message_type":77,"five_gmm_cause":{"cause_value":71},"pdu_session_status":{"psi_1":true,"psi_9":true,"psi_11":true,"psi_13":true,"psi_15":true},"t3346_value":{"value":"LA=="},"eap_message":{"value":"AQIDBA=="},"t3448_value":{"value":"LA=="}}`},
	}
	for _, tc := range fixtures {
		t.Run(tc.name+"_"+rows[tc.input][1], func(t *testing.T) {
			for _, idx := range []int{tc.input, tc.output} {
				if rows[idx][8] != tc.wire || rows[idx][11] != "free5gc" || rows[idx][7] != tc.name {
					t.Fatalf("fixture drift row %d", idx)
				}
			}
			mt, ok := s.MessageByFullName(protoreflect.FullName("ca.protocol.nas.v1." + tc.name))
			if !ok {
				t.Fatal("message missing")
			}
			want := dynamicpb.NewMessage(mt.Desc)
			if err := protojson.Unmarshal([]byte(tc.object), want); err != nil {
				t.Fatal(err)
			}
			wire, err := hex.DecodeString(tc.wire)
			if err != nil {
				t.Fatal(err)
			}
			dec, err := s.Decode(bytes.Clone(wire), DecodeOptions{})
			if err != nil {
				t.Errorf("row %d decode: %v", tc.input, err)
			} else if !proto.Equal(dec.Message, want) {
				t.Errorf("row %d object mismatch: got %v want %v", tc.input, dec.Message, want)
			}
			got, err := s.Encode(want, EncodeOptions{})
			if err != nil || !bytes.Equal(got, wire) {
				t.Errorf("row %d independent encode: %x want %x err=%v", tc.output, got, wire, err)
			}
		})
	}

	// A separate, partial oracle. A decode failure is unexamined, never a field pass.
	// Extract offsets directly, without consulting the codec's descriptor or bit helpers.
	auth, smc := 0, 0
	checked, blocked, reg, regBlocked := 0, 0, 0, 0
	for i, r := range rows[1:] {
		row := i + 1
		wire, err := hex.DecodeString(r[8])
		if err != nil {
			t.Fatal(err)
		}
		dec, err := s.Decode(bytes.Clone(wire), DecodeOptions{})
		if err != nil {
			blocked++
			if r[7] == "RegistrationRequest" {
				regBlocked++
			}
			continue
		}
		m := dec.Message.ProtoReflect()
		if len(wire) < 3 {
			t.Fatalf("row %d accepted short header", row)
		}
		check := func(msg protoreflect.Message, key string, want uint64) {
			fd := msg.Descriptor().Fields().ByName(protoreflect.Name(key))
			if fd == nil {
				t.Fatalf("row %d missing %s", row, key)
			}
			v := msg.Get(fd)
			var val uint64
			switch fd.Kind() {
			case protoreflect.EnumKind:
				val = uint64(v.Enum())
			case protoreflect.BoolKind:
				if v.Bool() {
					val = 1
				}
			default:
				val = v.Uint()
			}
			if val != want {
				t.Errorf("row %d %s got %d want %d", row, fd.FullName(), val, want)
			}
		}
		check(m, "extended_protocol_discriminator", uint64(wire[0]))
		switch wire[0] {
		case 0x7e:
			check(m, "security_header_type", uint64(wire[1]&15))
			check(m, "spare_half_octet", uint64(wire[1]>>4))
			check(m, "message_type", uint64(wire[2]))
		case 0x2e:
			if len(wire) < 4 {
				t.Fatalf("row %d accepted short SM header", row)
			}
			check(m, "pdu_session_identity", uint64(wire[1]))
			check(m, "procedure_transaction_identity", uint64(wire[2]))
			check(m, "message_type", uint64(wire[3]))
		default:
			t.Fatalf("row %d unexpected family", row)
		}
		checked++
		// Hand-written layout oracles for two observed OxiRush captured.tsv shapes.
		// Compare plaintext only. These are independent offsets, not upstream field labels.
		if r[0] == "captured.tsv" && wire[0] == 0x7e && (wire[2] == 0x56 || wire[2] == 0x5d) {
			var name, object string
			if wire[2] == 0x56 {
				if len(wire) != 42 || wire[3] > 6 || !bytes.Equal(wire[4:8], []byte{2, 0, 0, 0x21}) || wire[24] != 0x20 || wire[25] != 16 {
					t.Fatalf("unexpected authentication layout row %d", row)
				}
				name = "AuthenticationRequest"
				object = fmt.Sprintf(`{"extended_protocol_discriminator":126,"message_type":86,"ng_ksi":{"nas_key_set_identifier":%d},"abba":{"value":"AAA="},"authentication_parameter_rand":{"value":"%s"},"authentication_parameter_autn":{"value":"%s"}}`, wire[3], base64.StdEncoding.EncodeToString(wire[8:24]), base64.StdEncoding.EncodeToString(wire[26:42]))
				auth++
			} else {
				if len(wire) != 12 || wire[3] != 0x22 || wire[4] > 6 || !bytes.Equal(wire[5:], []byte{2, 32, 32, 0xe1, 0x36, 1, 2}) {
					t.Fatalf("unexpected security mode layout row %d", row)
				}
				name = "SecurityModeCommand"
				object = fmt.Sprintf(`{"extended_protocol_discriminator":126,"message_type":93,"selected_nas_security_algorithms":{"type_of_integrity_protection_algorithm":2,"type_of_ciphering_algorithm":2},"ng_ksi":{"nas_key_set_identifier":%d},"replayed_ue_security_capabilities":{"n_128_five_g_ea2":true,"n_128_five_g_ia2":true},"imeisv_request":{"value":"AQ=="},"additional_five_g_security_information":{"rinmr":true}}`, wire[4])
				smc++
			}
			mt, ok := s.MessageByFullName(protoreflect.FullName("ca.protocol.nas.v1." + name))
			if !ok {
				t.Fatal(name)
			}
			want := dynamicpb.NewMessage(mt.Desc)
			if err := protojson.Unmarshal([]byte(object), want); err != nil {
				t.Fatal(err)
			}
			if !proto.Equal(want, dec.Message) {
				t.Errorf("capture %d %s object mismatch; fields differing:", row, name)
				for i := 0; i < mt.Desc.Fields().Len(); i++ {
					fd := mt.Desc.Fields().Get(i)
					if !want.Get(fd).Equal(m.Get(fd)) || want.Has(fd) != m.Has(fd) {
						t.Errorf("row %d field %s", row, fd.Name())
					}
				}
			}
			got, e := s.Encode(want, EncodeOptions{})
			if e != nil || !bytes.Equal(wire, got) {
				t.Errorf("capture %d %s independent encode mismatch: %v", row, name, e)
			}
		}
		if wire[0] == 0x7e && wire[2] == 0x41 {
			if len(wire) < 4 || m.Descriptor().Name() != "RegistrationRequest" {
				t.Fatalf("row %d registration dispatch", row)
			}
			oct := uint64(wire[3])
			child := func(key string) protoreflect.Message {
				fd := m.Descriptor().Fields().ByName(protoreflect.Name(key))
				if fd == nil || !m.Has(fd) {
					t.Fatalf("row %d absent %s", row, key)
				}
				return m.Get(fd).Message()
			}
			rt := child("five_gs_registration_type")
			ksi := child("ng_ksi")
			check(rt, "five_gs_registration_type_value", oct&7)
			check(rt, "for", (oct>>3)&1)
			check(ksi, "nas_key_set_identifier", (oct>>4)&7)
			check(ksi, "tsc", oct>>7)
			reg++
		}
	}
	if auth != 33 || smc != 29 {
		t.Errorf("capture coverage: %d %d", auth, smc)
	}
	t.Logf("CAPTURE objects: auth=%d smc=%d", auth, smc)
	t.Logf("ORACLE 408 rows: headers=%d unchecked=%d registration=%d registration_unchecked=%d full_vectors=%d", checked, blocked, reg, regBlocked, len(fixtures))
	if checked < 367 || reg < 20 {
		t.Errorf("field coverage below pinned baseline: headers=%d registration=%d", checked, reg)
	}
}
