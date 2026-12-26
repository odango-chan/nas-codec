package nascodec

import (
	"errors"
	"testing"
)

// TestDecodeOverlappingFramingAndInnerErrors records observable error precedence
// for two IE-value cases. Each overlap has a single-fault control that proves
// the inner error is independently reachable when the outer TLV length is valid.
// This is a synthetic fixture contract test, not a protocol conformance test.
func TestDecodeOverlappingFramingAndInnerErrors(t *testing.T) {
	schema := loadFixture(t)

	cases := []struct {
		name string
		wire string
		want ErrorCode
	}{
		{
			name: "value-range control",
			wire: "7e0601e12102acff",
			want: ErrValueRange,
		},
		{
			name: "truncated IE masks value-range validation",
			wire: "7e0601e12103acff",
			want: ErrTruncated,
		},
		{
			name: "unknown oneof control",
			wire: "7e0601e12503300100",
			want: ErrOneofSelection,
		},
		{
			name: "truncated IE masks oneof selection",
			wire: "7e0601e12504300100",
			want: ErrTruncated,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := schema.Decode(mustHex(t, tc.wire), DecodeOptions{})
			if err == nil {
				t.Fatal("decode unexpectedly succeeded")
			}
			if !IsCode(err, tc.want) {
				t.Fatalf("decode error = %v (code %s), want %s", err, CodeOf(err), tc.want)
			}
			var detail *Error
			if !errors.As(err, &detail) {
				t.Fatalf("decode error %T is not *Error", err)
			}
			t.Logf("code=%s offset=%d field=%q rule_id=%q message_type=%q",
				detail.Code, detail.Offset, detail.Field, detail.RuleID, detail.MessageTy)
		})
	}
}
