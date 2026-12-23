// Command replay_driver runs one nas-codec revision over the Phase 2-E cases.
// It is intentionally limited to the public Codec API, so the same driver can
// be compiled against PR #11 and PR #12 without any revision-specific code.
package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	n "github.com/odango-chan/nas-codec"
)

type caseInput struct {
	Hex     string          `json:"hex"`
	Context map[string]bool `json:"context"`
}

type result struct {
	State       string `json:"state"`
	Detail      string `json:"detail,omitempty"`
	ErrorCode   string `json:"error_code,omitempty"`
	ContextKey  string `json:"context_key,omitempty"`
	RuleID      string `json:"rule_id,omitempty"`
	Field       string `json:"field,omitempty"`
	MessageType string `json:"message_type,omitempty"`
	Offset      int    `json:"offset,omitempty"`
	EncodedHex  string `json:"encoded_hex,omitempty"`
}

func fill(err error, out *result) {
	var e *n.Error
	if errors.As(err, &e) {
		out.ErrorCode = string(e.Code)
		out.ContextKey = e.ContextKey
		out.RuleID = e.RuleID
		out.Field = e.Field
		out.MessageType = e.MessageTy
		out.Offset = e.Offset
	}
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: replay_driver <nas_schema.descriptor.pb>")
		os.Exit(2)
	}
	pb, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	s, err := n.Load(pb, n.LoadOptions{ExpectedSHA256: "0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6"})
	if err != nil {
		panic(err)
	}
	var cases []caseInput
	if err := json.NewDecoder(os.Stdin).Decode(&cases); err != nil {
		panic(err)
	}
	out := json.NewEncoder(os.Stdout)
	for _, c := range cases {
		wire, err := hex.DecodeString(c.Hex)
		if err != nil {
			panic(err)
		}
		var res result
		dec, decErr := s.Decode(bytes.Clone(wire), n.DecodeOptions{Context: c.Context})
		switch {
		case decErr != nil:
			res.State = "DECODE ERROR"
			res.Detail = decErr.Error()
			fill(decErr, &res)
		default:
			encoded, encErr := s.Encode(dec.Message, n.EncodeOptions{Context: c.Context})
			switch {
			case encErr != nil:
				res.State = "ENCODE ERROR"
				res.Detail = encErr.Error()
				fill(encErr, &res)
			case !bytes.Equal(encoded, wire):
				res.State = "DIFF"
				res.EncodedHex = hex.EncodeToString(encoded)
			default:
				res.State = "MATCH"
			}
		}
		if err := out.Encode(res); err != nil {
			panic(err)
		}
	}
}
