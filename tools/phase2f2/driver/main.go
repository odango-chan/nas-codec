package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"

	"google.golang.org/protobuf/proto"

	n "github.com/odango-chan/nas-codec"
)

type cas struct {
	Row     int             `json:"row"`
	Hex     string          `json:"hex"`
	Context map[string]bool `json:"context"`
}

type errInfo struct {
	Code        string `json:"code"`
	NonEngine   bool   `json:"non_engine,omitempty"`
	Offset      int    `json:"offset"`
	Field       string `json:"field,omitempty"`
	Rule        string `json:"rule,omitempty"`
	ContextKey  string `json:"context_key,omitempty"`
	MessageType string `json:"message_type,omitempty"`
	Text        string `json:"text"`
}

func info(err error) *errInfo {
	if err == nil {
		return nil
	}
	var e *n.Error
	if !errors.As(err, &e) {
		return &errInfo{Code: "NON_ENGINE", NonEngine: true, Offset: -1, Text: err.Error()}
	}
	return &errInfo{
		Code: string(e.Code), Offset: e.Offset, Field: e.Field, Rule: e.RuleID,
		ContextKey: e.ContextKey, MessageType: e.MessageTy, Text: e.Error(),
	}
}

func sameErr(a, b error) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *info(a) == *info(b)
}

type result struct {
	Row                int      `json:"row"`
	Status             string   `json:"status"`
	DecodeErr          *errInfo `json:"decode_error,omitempty"`
	EncodeErr          *errInfo `json:"encode_error,omitempty"`
	EncodeHex          string   `json:"encode_hex,omitempty"`
	ParseOK            bool     `json:"parse_ok"`
	ParseErr           *errInfo `json:"parse_error,omitempty"`
	ValidateRan        bool     `json:"validate_ran"`
	ValidateErr        *errInfo `json:"validate_error,omitempty"`
	ParseDecodeEquiv   bool     `json:"parse_decode_equivalent"`
	ParseDecodeMsgSame bool     `json:"parse_decode_message_same"`
	ParseDecodeWire    bool     `json:"parse_decode_wire_same"`
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	if len(os.Args) != 3 {
		panic("usage: driver <descriptor.pb> <expected-sha256>")
	}
	pb, err := os.ReadFile(os.Args[1])
	check(err)
	s, err := n.Load(pb, n.LoadOptions{ExpectedSHA256: os.Args[2]})
	check(err)
	var cases []cas
	check(json.NewDecoder(os.Stdin).Decode(&cases))
	out := json.NewEncoder(os.Stdout)
	for _, c := range cases {
		b, err := hex.DecodeString(c.Hex)
		check(err)
		res := result{Row: c.Row, Status: "MATCH"}

		parsed, perr := s.Parse(bytes.Clone(b), n.DecodeOptions{Context: c.Context})
		res.ParseOK = perr == nil
		res.ParseErr = info(perr)
		var verr error
		if perr == nil {
			res.ValidateRan = true
			verr = s.Validate(parsed, n.DecodeOptions{})
			res.ValidateErr = info(verr)
		}

		d, derr := s.Decode(bytes.Clone(b), n.DecodeOptions{Context: c.Context})
		if derr != nil {
			res.Status = "DECODE"
			res.DecodeErr = info(derr)
		} else {
			a, eerr := s.Encode(d.Message, n.EncodeOptions{Context: c.Context})
			if eerr != nil {
				res.Status = "ENCODE"
				res.EncodeErr = info(eerr)
			} else {
				res.EncodeHex = hex.EncodeToString(a)
				if !bytes.Equal(a, b) {
					res.Status = "DIFF"
				}
			}
		}

		switch {
		case perr != nil:
			res.ParseDecodeEquiv = derr != nil && sameErr(perr, derr) && d == nil
		case verr != nil:
			res.ParseDecodeEquiv = derr != nil && sameErr(verr, derr) && d == nil
		default:
			res.ParseDecodeEquiv = derr == nil && d != nil
		}
		if perr == nil && derr == nil {
			res.ParseDecodeMsgSame = proto.Equal(parsed.Message(), d.Message)
			res.ParseDecodeWire = bytes.Equal(parsed.Wire(), d.Wire)
		}
		check(out.Encode(res))
	}
}
