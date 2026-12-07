package core

import (
	"bytes"
	"encoding/binary"
	"io"
)

func ReadBytes(r io.Reader, length int) []byte {
	data := make([]byte, length)
	return ReadFull(r, data)
}

func ReadFull(r io.Reader, data []byte) []byte {
	for pos := 0; pos < len(data); {
		n, err := io.ReadFull(r, data[pos:])
		ThrowError(err)
		pos += n
	}
	return data
}

func WriteFull(w io.Writer, data []byte) {
	for pos := 0; pos < len(data); {
		n, err := w.Write(data[pos:])
		ThrowIf(err != nil && err != io.ErrShortWrite, err)
		pos += n
	}
}

func ReadBE[T any](r io.Reader, data T) T {
	ThrowError(binary.Read(r, binary.BigEndian, data))
	return data
}

func ReadLE[T any](r io.Reader, data T) T {
	ThrowError(binary.Read(r, binary.LittleEndian, data))
	return data
}

// ReadLEErr reads a fixed-size value in little-endian order and returns
// the read error instead of panicking. Unlike ReadLE (which returns the
// data pointer and panics on failure), the returned error is suitable
// for `if err := core.ReadLEErr(...); err != nil` checks.
func ReadLEErr[T any](r io.Reader, data T) error {
	return binary.Read(r, binary.LittleEndian, data)
}

// WriteLEErr writes a fixed-size value in little-endian order and
// returns the write error instead of panicking.
func WriteLEErr[T any](w io.Writer, data T) error {
	return binary.Write(w, binary.LittleEndian, data)
}

// ReadBEErr reads a fixed-size value in big-endian order and returns
// the read error instead of panicking.
func ReadBEErr[T any](r io.Reader, data T) error {
	return binary.Read(r, binary.BigEndian, data)
}

// WriteBEErr writes a fixed-size value in big-endian order and returns
// the write error instead of panicking.
func WriteBEErr[T any](w io.Writer, data T) error {
	return binary.Write(w, binary.BigEndian, data)
}

func WriteBE[T any](w io.Writer, data T) {
	ThrowError(binary.Write(w, binary.BigEndian, data))
}

func WriteLE[T any](w io.Writer, data T) {
	ThrowError(binary.Write(w, binary.LittleEndian, data))
}

func ToBE[T any](o T) []byte {
	buff := new(bytes.Buffer)
	WriteBE(buff, o)
	return buff.Bytes()
}

func ToLE[T any](o T) []byte {
	buff := new(bytes.Buffer)
	WriteLE(buff, o)
	return buff.Bytes()
}
