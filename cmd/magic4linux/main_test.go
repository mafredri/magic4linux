package main

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func payload(x, y int32) []byte {
	var b bytes.Buffer
	b.Write([]byte{1, 0})
	_ = binary.Write(&b, binary.LittleEndian, []int32{x, y})
	b.Write(make([]byte, 40)) // gyroscope, acceleration, quaternion
	return b.Bytes()
}

func TestCoordinate(t *testing.T) {
	cases := []struct{ x, y, wx, wy int32 }{
		{960, 540, 960, 540},
		{-5, 2000, 0, 1080}, // pointer off the edge is held at the edge
	}
	for _, c := range cases {
		x, y, ok := coordinate(payload(c.x, c.y))
		if !ok || x != c.wx || y != c.wy {
			t.Errorf("coordinate(%d,%d) = %d,%d,%v want %d,%d", c.x, c.y, x, y, ok, c.wx, c.wy)
		}
	}
	if _, _, ok := coordinate([]byte{1}); ok {
		t.Error("short payload accepted")
	}
}

func TestGlitch(t *testing.T) {
	if !glitch(0, 625) || !glitch(0, 0) || glitch(1, 625) || glitch(732, 737) {
		t.Error("glitch filter wrong")
	}
}
