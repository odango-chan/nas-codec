package nascodec

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

// TestRestoredSamplesCorpusIntegrity guards the provenance-critical identity of
// the restored R4 sample table. It is test/tooling evidence only; the Codec
// Runtime itself does not use SHA-256 for descriptor identity or decoding.
func TestRestoredSamplesCorpusIntegrity(t *testing.T) {
	if _, err := os.Stat("testdata/corpus/samples.csv"); os.IsNotExist(err) {
		if _, err := os.Stat("testdata/corpus/contexts.csv"); os.IsNotExist(err) {
			t.Skip("external R4 corpus absent; see testdata/corpus/README.md")
		}
	}
	const (
		path      = "testdata/corpus/samples.csv"
		wantBytes = 125674
		wantSHA   = "4463ecfe22174d92178b828a645d101f1d467449f9713db0fdba5c03c867b8cb"
	)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read restored samples: %v", err)
	}
	if len(data) != wantBytes {
		t.Fatalf("samples.csv bytes = %d, want %d", len(data), wantBytes)
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != wantSHA {
		t.Fatalf("samples.csv SHA-256 = %s, want %s", got, wantSHA)
	}

	r := csv.NewReader(bytes.NewReader(data))
	header, err := r.Read()
	if err != nil {
		t.Fatalf("read samples header: %v", err)
	}
	column := make(map[string]int, len(header))
	for i, name := range header {
		column[name] = i
	}
	for _, name := range []string{"plain_hex", "plain_sha256", "source", "review", "file", "line"} {
		if _, ok := column[name]; !ok {
			t.Fatalf("samples.csv is missing required column %q", name)
		}
	}

	rows, err := r.ReadAll()
	if err != nil {
		t.Fatalf("read samples rows: %v", err)
	}
	if len(rows) != 408 {
		t.Fatalf("samples.csv rows = %d, want 408", len(rows))
	}

	sourceCounts := map[string]int{}
	unique := map[string]struct{}{}
	candidateUnique := map[string]struct{}{}
	checkRows := 0
	for i, row := range rows {
		plainHex := row[column["plain_hex"]]
		plain, err := hex.DecodeString(plainHex)
		if err != nil {
			t.Fatalf("row %d plain_hex: %v", i+2, err)
		}
		rowSum := sha256.Sum256(plain)
		got := hex.EncodeToString(rowSum[:])
		if got != row[column["plain_sha256"]] {
			t.Fatalf("row %d plain_sha256 mismatch: got %s, want %s", i+2, got, row[column["plain_sha256"]])
		}
		source := row[column["source"]]
		if source == "" {
			t.Fatalf("row %d has empty source", i+2)
		}
		sourceCounts[source]++
		unique[got] = struct{}{}
		if row[column["review"]] == "CHECK" {
			checkRows++
		} else {
			candidateUnique[got] = struct{}{}
		}
	}

	wantSources := map[string]int{"OxiRush": 238, "free5gc": 151, "hzane": 19}
	if len(sourceCounts) != len(wantSources) {
		t.Fatalf("source count map = %v, want %v", sourceCounts, wantSources)
	}
	for source, want := range wantSources {
		if sourceCounts[source] != want {
			t.Errorf("source %q rows = %d, want %d", source, sourceCounts[source], want)
		}
	}
	if checkRows != 17 {
		t.Errorf("CHECK rows = %d, want 17", checkRows)
	}
	if len(unique) != 299 {
		t.Errorf("unique plain_sha256 = %d, want 299", len(unique))
	}
	if len(candidateUnique) != 283 {
		t.Errorf("candidate unique plain_sha256 = %d, want 283", len(candidateUnique))
	}

	manifestData, err := os.ReadFile("testdata/corpus/manifest.json")
	if err != nil {
		t.Fatalf("read corpus manifest: %v", err)
	}
	var manifest struct {
		Bytes           int    `json:"bytes"`
		SHA256          string `json:"sha256"`
		Rows            int    `json:"rows"`
		CandidateRows   int    `json:"candidate_rows"`
		CheckRows       int    `json:"check_rows"`
		UniquePlainSHA  int    `json:"unique_plain_sha256"`
		CandidateUnique int    `json:"candidate_unique"`
		CheckUnique     int    `json:"check_unique"`
		Sources         []struct {
			Name              string `json:"name"`
			Rows              int    `json:"rows"`
			LicenseFile       string `json:"license_file"`
			LicenseFileSHA256 string `json:"license_file_sha256"`
		} `json:"sources"`
		Contexts struct {
			Status       string `json:"status"`
			RequiredRows int    `json:"required_rows"`
			SHA256       string `json:"sha256"`
		} `json:"contexts"`
	}
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		t.Fatalf("parse corpus manifest: %v", err)
	}
	if manifest.Bytes != wantBytes || manifest.SHA256 != wantSHA || manifest.Rows != 408 ||
		manifest.CandidateRows != 391 || manifest.CheckRows != 17 ||
		manifest.UniquePlainSHA != 299 || manifest.CandidateUnique != 283 || manifest.CheckUnique != 16 {
		t.Fatalf("corpus manifest counts/identity do not match restored samples: %+v", manifest)
	}
	manifestSources := map[string]int{}
	for _, source := range manifest.Sources {
		manifestSources[source.Name] = source.Rows
		if source.LicenseFile == "" || source.LicenseFileSHA256 == "" {
			t.Errorf("manifest source %q has no pinned license file", source.Name)
			continue
		}
		licenseData, err := os.ReadFile(source.LicenseFile)
		if err != nil {
			t.Errorf("manifest source %q license file: %v", source.Name, err)
			continue
		}
		licenseSum := sha256.Sum256(licenseData)
		if got := hex.EncodeToString(licenseSum[:]); got != source.LicenseFileSHA256 {
			t.Errorf("manifest source %q license SHA-256 = %s, want %s", source.Name, got, source.LicenseFileSHA256)
		}
	}
	for source, want := range wantSources {
		if manifestSources[source] != want {
			t.Errorf("manifest source %q rows = %d, want %d", source, manifestSources[source], want)
		}
	}
	if manifest.Contexts.Status != "restored" || manifest.Contexts.RequiredRows != 848 ||
		manifest.Contexts.SHA256 != "0a4aad9eb51b921a16304d626593db8eaf368366d5e4a807a2fd8d2cbddc6f95" {
		t.Fatalf("corpus manifest context boundary changed unexpectedly: %+v", manifest.Contexts)
	}
	contextData, err := os.ReadFile("testdata/corpus/contexts.csv")
	if err != nil {
		t.Fatal(err)
	}
	contextSum := sha256.Sum256(contextData)
	if hex.EncodeToString(contextSum[:]) != manifest.Contexts.SHA256 {
		t.Fatal("contexts.csv differs from the locked R4 input")
	}
}
