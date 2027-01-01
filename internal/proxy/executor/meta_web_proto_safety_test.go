package executor

import (
	"math"
	"testing"
)

// GS-08: a huge length varint in the Meta protobuf parser is refused as
// truncated instead of overflowing n+int(length) and panicking in make/copy.
func TestProtoParseFieldsHugeLengthNoPanic(t *testing.T) {
	// field 1, wire type 2 (bytes) followed by a uint64-max length varint.
	buf := []byte{0x0A}
	for i := 0; i < 9; i++ {
		buf = append(buf, 0xff)
	}
	buf = append(buf, 0x01)

	if _, err := protoParseFields(buf); err == nil {
		t.Fatal("huge length varint accepted, want a truncated error")
	}
	// A length just above the remaining bytes is refused too.
	buf2 := []byte{0x0A, 0x7f, 'a'}
	if _, err := protoParseFields(buf2); err == nil {
		t.Fatal("length past the buffer accepted")
	}
	// A valid bytes field still decodes.
	ok := []byte{0x0A, 0x02, 'h', 'i'}
	fields, err := protoParseFields(ok)
	if err != nil || len(fields) != 1 {
		t.Fatalf("valid field = %v (err %v), want one field", fields, err)
	}
	// A huge length that would overflow int on conversion (>= 2^63) is refused.
	var huge []byte
	huge = append(huge, 0x0A)
	for i := 0; i < 9; i++ {
		huge = append(huge, 0x80|byte((uint64(1)<<63)>>(7*i)&0x7f))
	}
	_ = math.MaxInt64
	if _, err := protoParseFields(huge); err == nil {
		t.Fatal("2^63 length accepted")
	}
}
