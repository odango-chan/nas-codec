package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"

	n "github.com/odango-chan/nas-codec"
	"google.golang.org/protobuf/proto"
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

type result struct {
	Row                    int      `json:"row"`
	Status                 string   `json:"status"`
	DecodeOK               bool     `json:"decode_ok"`
	DecodeErr              *errInfo `json:"decode_error,omitempty"`
	EncodeErr              *errInfo `json:"encode_error,omitempty"`
	EncodeHex              string   `json:"encode_hex,omitempty"`
	RoundTripEqual         bool     `json:"round_trip_equal"`
	SemanticRoundTripEqual bool     `json:"semantic_round_trip_equal"`
	SemanticRoundTripError *errInfo `json:"semantic_round_trip_error,omitempty"`
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	if len(os.Args) != 2 {
		panic("usage: driver <descriptor.pb>")
	}
	pb, err := os.ReadFile(os.Args[1])
	check(err)
	s, err := n.Load(pb)
	check(err)
	var cases []cas
	check(json.NewDecoder(os.Stdin).Decode(&cases))
	out := json.NewEncoder(os.Stdout)
	for _, c := range cases {
		wire, err := hex.DecodeString(c.Hex)
		check(err)
		res := result{Row: c.Row, Status: "MATCH"}
		decoded, derr := s.Decode(bytes.Clone(wire), n.DecodeOptions{Context: c.Context})
		if derr != nil {
			res.Status = "DECODE"
			res.DecodeErr = info(derr)
		} else {
			res.DecodeOK = true
			encoded, eerr := s.Encode(decoded.Message, n.EncodeOptions{Context: c.Context})
			if eerr != nil {
				res.Status = "ENCODE"
				res.EncodeErr = info(eerr)
			} else {
				res.EncodeHex = hex.EncodeToString(encoded)
				res.RoundTripEqual = bytes.Equal(encoded, wire)
				redecoded, rerr := s.Decode(bytes.Clone(encoded), n.DecodeOptions{Context: c.Context})
				if rerr != nil {
					res.SemanticRoundTripError = info(rerr)
				} else {
					res.SemanticRoundTripEqual = proto.Equal(decoded.Message, redecoded.Message)
				}
				if !res.RoundTripEqual {
					res.Status = "DIFF"
				}
			}
		}
		check(out.Encode(res))
	}
}
