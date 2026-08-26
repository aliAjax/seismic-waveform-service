package miniseed

import "testing"

// A block shorter than the 48-byte fixed header must be rejected with an
// error, not panic with an index-out-of-range stack.
func TestDecodeShortBlockNoPanic(t *testing.T) {
	d := NewDecoder()
	_, _, err := d.Decode([]byte{1, 2, 3, 4, 5})
	if err == nil {
		t.Fatal("expected error for short block")
	}
}

// A header declaring more bytes than the payload holds must be rejected with
// an error, not panic while slicing the sample body.
func TestDecodeHeaderBytesOverflowNoPanic(t *testing.T) {
	d := NewDecoder()
	buf := make([]byte, 58)
	buf[20], buf[21] = 0x07, 0xEA // year 2026
	buf[22], buf[23] = 0x00, 0xC8 // doy 200
	buf[30], buf[31] = 0x00, 0x01 // sample count = 1
	buf[32], buf[33] = 0x00, 0x64 // rate factor = 100
	buf[34], buf[35] = 0x00, 0x01 // rate multiplier = 1
	buf[39] = 3
	buf[44], buf[45] = 0x00, 200 // header bytes = 200 > len(data)
	_, _, err := d.Decode(buf)
	if err == nil {
		t.Fatal("expected error for oversized header bytes")
	}
}

// A header with a valid size but too few sample bytes must be rejected with
// an error, not panic while decoding the sample payload.
func TestDecodeTruncatedPayloadNoPanic(t *testing.T) {
	d := NewDecoder()
	buf := make([]byte, 58)
	buf[20], buf[21] = 0x07, 0xEA
	buf[22], buf[23] = 0x00, 0xC8
	buf[30], buf[31] = 0x00, 100 // sample count = 100 (needs 200 body bytes)
	buf[32], buf[33] = 0x00, 0x64
	buf[34], buf[35] = 0x00, 0x01
	buf[39] = 3
	buf[44], buf[45] = 0x00, 48 // header bytes = 48 (only 10 body bytes available)
	_, _, err := d.Decode(buf)
	if err == nil {
		t.Fatal("expected error for truncated payload")
	}
}
