package nascodec

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"
)

// TestCorpusRecoveryPlainNASDiagnostic replays the recovered, byte-deduplicated
// corpus against the pinned external formal DescriptorSet. Decode failures are
// reported, not treated as test failures: this is an inventory of current
// schema/runtime coverage and caller-context requirements, not an acceptance
// gate. The file-integrity and uniqueness checks are gating.
func TestCorpusRecoveryPlainNASDiagnostic(t *testing.T) {
	if os.Getenv("NAS_CODEC_RUN_CORPUS_DIAGNOSTIC") != "1" {
		t.Skip("set NAS_CODEC_RUN_CORPUS_DIAGNOSTIC=1 to run the corpus replay diagnostic")
	}
	schema := loadExternalFullDescriptor(t)
	if schema == nil {
		t.Skip("NAS_CODEC_FULL_DESCRIPTOR is not set; full descriptor is external")
	}

	file, err := os.Open("testdata/corpus-recovery/nas-corpus-verified-unique.tsv")
	if err != nil {
		t.Fatalf("open recovered corpus: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
	lineNo := 0
	seen := make(map[string]struct{})
	records, decodeOK, decodeFailed := 0, 0, 0
	encodeOK, encodeFailed, roundTripMismatch := 0, 0, 0
	decodeErrors := make(map[string]int)
	encodeErrors := make(map[string]int)

	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		if lineNo == 1 {
			continue // header
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 6 {
			t.Fatalf("line %d: got %d columns, want 6", lineNo, len(cols))
		}
		id, wireHex := cols[0], strings.ToLower(cols[2])
		if id == "" || wireHex == "" || len(wireHex)%2 != 0 {
			t.Fatalf("line %d: missing ID or malformed wire hex", lineNo)
		}
		if _, exists := seen[wireHex]; exists {
			t.Fatalf("line %d: duplicate full wire message %s", lineNo, id)
		}
		seen[wireHex] = struct{}{}
		wire, err := hex.DecodeString(wireHex)
		if err != nil {
			t.Fatalf("line %d: invalid wire hex for %s: %v", lineNo, id, err)
		}
		records++

		decoded, err := schema.Decode(wire, DecodeOptions{})
		if err != nil {
			decodeFailed++
			key := fmt.Sprintf("%T: %v", err, err)
			decodeErrors[key]++
			t.Logf("DECODE_FAIL id=%s variants=%s sources=%s err=%v", id, cols[1], cols[4], err)
			continue
		}
		decodeOK++
		encoded, err := schema.Encode(decoded.Message, EncodeOptions{})
		if err != nil {
			encodeFailed++
			key := fmt.Sprintf("%T: %v", err, err)
			encodeErrors[key]++
			t.Logf("ENCODE_FAIL id=%s type=%s sources=%s err=%v", id, decoded.MessageType.Meta.Name, cols[4], err)
			continue
		}
		encodeOK++
		if !bytes.Equal(encoded, wire) {
			roundTripMismatch++
			t.Logf("ROUNDTRIP_MISMATCH id=%s type=%s input=%x output=%x", id, decoded.MessageType.Meta.Name, wire, encoded)
		}
	}

	if err := scanner.Err(); err != nil {
		t.Fatalf("read recovered corpus: %v", err)
	}
	if records != 168 {
		t.Fatalf("recovered corpus records = %d, want 168", records)
	}
	if len(seen) != records {
		t.Fatalf("unique wire messages = %d, records = %d", len(seen), records)
	}
	t.Logf("CORPUS_SUMMARY records=%d decode_ok=%d decode_failed=%d encode_ok=%d encode_failed=%d roundtrip_mismatch=%d",
		records, decodeOK, decodeFailed, encodeOK, encodeFailed, roundTripMismatch)
	t.Logf("DECODE_ERROR_GROUPS=%v", decodeErrors)
	t.Logf("ENCODE_ERROR_GROUPS=%v", encodeErrors)
}
