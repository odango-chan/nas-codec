//go:build phase2ediag

package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	n "github.com/odango-chan/nas-codec"
	"google.golang.org/protobuf/proto"
)

const defaultDescriptorSHA = "0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6"

type errorInfo struct {
	Code        string `json:"code,omitempty"`
	ContextKey  string `json:"context_key,omitempty"`
	RuleID      string `json:"rule_id,omitempty"`
	Field       string `json:"field,omitempty"`
	MessageType string `json:"message_type,omitempty"`
}

type opResult struct {
	OK        bool            `json:"ok"`
	Error     string          `json:"error,omitempty"`
	ErrorInfo *errorInfo      `json:"error_info,omitempty"`
	Trace     *n.Phase2ETrace `json:"trace,omitempty"`
}

type researchResult struct {
	OK                 bool            `json:"ok"`
	Error              string          `json:"error,omitempty"`
	WireComplete       bool            `json:"wire_complete"`
	ValidationComplete bool            `json:"validation_complete"`
	Recoverable        bool            `json:"recoverable"`
	OtherError         string          `json:"other_error,omitempty"`
	ProtoBytes         int             `json:"protobuf_bytes,omitempty"`
	ProtoSHA256        string          `json:"protobuf_sha256,omitempty"`
	Trace              *n.Phase2ETrace `json:"trace,omitempty"`
}

type caseResult struct {
	Row         int             `json:"row"`
	SampleID    int             `json:"sample_id"`
	SHA256      string          `json:"sha256"`
	Message     string          `json:"message"`
	Mode        string          `json:"mode"`
	Context     map[string]bool `json:"context"`
	Decode      opResult        `json:"decode"`
	Encode      *opResult       `json:"encode,omitempty"`
	Research    *researchResult `json:"research,omitempty"`
	EncodeMatch bool            `json:"encode_match,omitempty"`
}

func info(err error) *errorInfo {
	if err == nil {
		return nil
	}
	out := &errorInfo{}
	var e *n.Error
	if errors.As(err, &e) {
		out.Code = string(e.Code)
		out.ContextKey = e.ContextKey
		out.RuleID = e.RuleID
		out.Field = e.Field
		out.MessageType = e.MessageTy
	}
	return out
}

func readRows(path string) ([]map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(bufio.NewReader(f))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, err
	}
	var rows []map[string]string
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		row := map[string]string{}
		for i, name := range header {
			if i < len(rec) {
				row[name] = rec[i]
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func atoi(s string) (int, error) {
	var v int
	_, err := fmt.Sscanf(s, "%d", &v)
	return v, err
}

func main() {
	descriptor := flag.String("descriptor", "", "pinned nas_schema.descriptor.pb")
	samplesPath := flag.String("samples", "", "external samples.csv")
	contextsPath := flag.String("contexts", "", "external contexts.csv")
	mode := flag.String("mode", "empty", "empty (408 empty-context rows) or all (848 historical rows)")
	limit := flag.Int("limit", 0, "max cases (0 = all)")
	static := flag.Bool("static", false, "emit the schema-wide context-key dependency classification")
	flag.Parse()
	if *descriptor == "" {
		flag.Usage()
		os.Exit(2)
	}
	pb, err := os.ReadFile(*descriptor)
	if err != nil {
		panic(err)
	}
	if *samplesPath == "" || *contextsPath == "" {
		if !*static {
			flag.Usage()
			os.Exit(2)
		}
	}
	s, err := n.Load(pb, n.LoadOptions{ExpectedSHA256: defaultDescriptorSHA})
	if err != nil {
		panic(err)
	}
	if *static {
		if err := json.NewEncoder(os.Stdout).Encode(n.Phase2EStaticContextKeys(s)); err != nil {
			panic(err)
		}
		return
	}
	samples, err := readRows(*samplesPath)
	if err != nil {
		panic(err)
	}
	contexts, err := readRows(*contextsPath)
	if err != nil {
		panic(err)
	}
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	enc := json.NewEncoder(w)
	count := 0
	for rowIndex, c := range contexts {
		ctx := map[string]bool{}
		if raw := c["context"]; raw != "" {
			if err := json.Unmarshal([]byte(raw), &ctx); err != nil {
				panic(fmt.Errorf("row %d context: %w", rowIndex, err))
			}
		}
		if *mode == "empty" && len(ctx) != 0 {
			continue
		}
		sid, err := atoi(c["id"])
		if err != nil {
			panic(err)
		}
		if sid < 1 || sid > len(samples) {
			panic(fmt.Errorf("row %d sample id %d out of range", rowIndex, sid))
		}
		sample := samples[sid-1]
		wire, err := hex.DecodeString(sample["plain_hex"])
		if err != nil {
			panic(err)
		}
		cr := caseResult{
			Row:      rowIndex + 1,
			SampleID: sid,
			SHA256:   sample["plain_sha256"],
			Message:  sample["inventory_name"],
			Mode:     "candidate",
			Context:  ctx,
		}
		if len(ctx) == 0 {
			cr.Mode = "empty"
		}
		dec, decErr, decTrace := n.DecodePhase2E(s, wire, n.DecodeOptions{Context: ctx})
		cr.Decode = opResult{OK: decErr == nil, Error: errString(decErr), ErrorInfo: info(decErr), Trace: decTrace}
		if decErr == nil {
			out, encErr, encTrace := n.EncodePhase2E(s, dec.Message, n.EncodeOptions{Context: ctx})
			cr.Encode = &opResult{OK: encErr == nil, Error: errString(encErr), ErrorInfo: info(encErr), Trace: encTrace}
			if encErr == nil {
				cr.EncodeMatch = string(out) == string(wire)
			}
		}
		res, resErr := n.DecodePhase2EResearch(s, wire, n.DecodeOptions{Context: ctx})
		rr := &researchResult{OK: resErr == nil, Error: errString(resErr)}
		if res != nil {
			rr.WireComplete = res.WireComplete
			rr.ValidationComplete = res.ValidationComplete
			rr.Recoverable = res.Recoverable
			rr.OtherError = res.OtherError
			rr.Trace = res.Trace
			if res.Decoded != nil {
				raw, err := proto.Marshal(res.Decoded.Message)
				if err != nil {
					rr.OtherError = appendSep(rr.OtherError, "protobuf marshal: "+err.Error())
				} else {
					sum := sha256.Sum256(raw)
					rr.ProtoBytes = len(raw)
					rr.ProtoSHA256 = hex.EncodeToString(sum[:])
				}
			}
		}
		cr.Research = rr
		if err := enc.Encode(cr); err != nil {
			panic(err)
		}
		count++
		if *limit > 0 && count >= *limit {
			break
		}
	}
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func appendSep(a, b string) string {
	if a == "" {
		return b
	}
	return a + "; " + b
}
