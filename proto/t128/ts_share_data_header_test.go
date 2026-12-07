package t128

import (
	"bytes"
	"testing"
)

// TestTsShareDataHeaderRoundTrip verifies that the share data header
// serializes only its fixed-size wire fields. Regression test: the
// header struct carries an unexported compressor pointer, and passing
// the whole struct to encoding/binary panicked with
// "some values are not fixed-sized".
func TestTsShareDataHeaderRoundTrip(t *testing.T) {
	orig := NewTsShareDataHeader()
	orig.SharedId = 0x11223344
	orig.Padding1 = 0xAB
	orig.StreamId = STREAM_MED
	orig.UncompressedLength = 0x0201
	orig.PDUType2 = PDUTYPE2_INPUT
	orig.CompressedType = 0x00
	orig.CompressedLength = 0x0403

	buf := new(bytes.Buffer)
	orig.Write(buf)

	// 4 (SharedId) + 1 + 1 + 2 + 1 + 1 + 2 = 12 wire bytes.
	if buf.Len() != 12 {
		t.Fatalf("expected 12 wire bytes, got %d", buf.Len())
	}

	var got TsShareDataHeader // zero value: compressor is nil
	got.Read(buf)

	if got.SharedId != orig.SharedId ||
		got.Padding1 != orig.Padding1 ||
		got.StreamId != orig.StreamId ||
		got.UncompressedLength != orig.UncompressedLength ||
		got.PDUType2 != orig.PDUType2 ||
		got.CompressedType != orig.CompressedType ||
		got.CompressedLength != orig.CompressedLength {
		t.Fatalf("round trip mismatch: got %+v, want wire fields of %+v", got.wire(), orig.wire())
	}
}

// TestTsShareDataHeaderCompressedRoundTrip verifies that a header read
// from the wire (compressor nil) can decompress its payload: the
// compressor must be lazily initialized instead of dereferencing nil.
func TestTsShareDataHeaderCompressedRoundTrip(t *testing.T) {
	payload := bytes.Repeat([]byte("gordp-share-data"), 64)

	sender := NewTsShareDataHeader()
	sender.SharedId = 7
	sender.StreamId = STREAM_LOW
	sender.PDUType2 = PDUTYPE2_UPDATE
	sender.UncompressedLength = uint16(len(payload))
	sender.SetCompression(true, PACKET_COMPR_TYPE_64K)

	dataBuf := new(bytes.Buffer)
	if err := sender.WriteCompressedData(dataBuf, payload); err != nil {
		t.Fatalf("WriteCompressedData: %v", err)
	}

	hdrBuf := new(bytes.Buffer)
	sender.Write(hdrBuf)

	var receiver TsShareDataHeader // zero value: compressor is nil
	receiver.Read(hdrBuf)
	if !receiver.IsCompressed() {
		t.Fatalf("expected compressed header after round trip, CompressedType=%#x", receiver.CompressedType)
	}

	got, err := receiver.ReadCompressedData(dataBuf)
	if err != nil {
		t.Fatalf("ReadCompressedData: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("decompressed payload mismatch: got %d bytes, want %d", len(got), len(payload))
	}
}
