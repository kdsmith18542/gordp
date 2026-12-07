package t128

import "testing"

func TestWheelRotationEncoding(t *testing.T) {
	cases := []struct {
		delta int16
		want  uint16
	}{
		{120, 0x0078},
		{-120, 0x0188}, // 9-bit two's complement; bit 8 is PTRFLAGS_WHEEL_NEGATIVE
		{-1, 0x01FF},
		{0, 0x0000},
		{255, 0x00FF},
		{300, 0x00FF}, // clamped, sign bit must stay clear
		{-255, 0x0101},
		{-300, 0x0101},   // clamped
		{-32768, 0x0101}, // no int16 overflow
		{32767, 0x00FF},
	}
	for _, c := range cases {
		got := NewFastPathMouseWheelEvent(c.delta, 0, 0).PointerFlags
		if want := PTRFLAGS_WHEEL | c.want; got != want {
			t.Errorf("wheel %d: flags %#04x, want %#04x", c.delta, got, want)
		}
		got = NewFastPathMouseHorizontalWheelEvent(c.delta, 0, 0).PointerFlags
		if want := PTRFLAGS_HWHEEL | c.want; got != want {
			t.Errorf("hwheel %d: flags %#04x, want %#04x", c.delta, got, want)
		}
		if dec := DecodeWheelRotation(PTRFLAGS_WHEEL | c.want); c.delta >= -255 && c.delta <= 255 && dec != c.delta {
			t.Errorf("decode %#04x = %d, want %d", c.want, dec, c.delta)
		}
		if (c.delta < 0) != (c.want&PTRFLAGS_WHEEL_NEGATIVE != 0) {
			t.Errorf("delta %d: sign bit mismatch", c.delta)
		}
	}
}
