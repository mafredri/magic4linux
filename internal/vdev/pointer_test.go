package vdev

import (
	"encoding/binary"
	"testing"
)

func TestUserDev(t *testing.T) {
	b := UserDev("magic4linux-pointer", 1920, 1080)
	if len(b) != 1116 {
		t.Fatalf("uinput_user_dev size %d, want 1116", len(b))
	}
	if string(b[:19]) != "magic4linux-pointer" || b[19] != 0 {
		t.Fatalf("name not NUL-terminated: %q", b[:20])
	}
	if binary.LittleEndian.Uint16(b[80:]) != busVirtual {
		t.Error("bus")
	}
	absmax := 92
	if x, y := binary.LittleEndian.Uint32(b[absmax:]), binary.LittleEndian.Uint32(b[absmax+4:]); x != 1919 || y != 1079 {
		t.Errorf("absmax %d,%d want 1919,1079", x, y)
	}
	long := UserDev(string(make([]byte, 200)), 10, 10)
	if long[79] != 0 {
		t.Error("long name overflows the 80-byte field")
	}
}

func TestEvent(t *testing.T) {
	e := Event(evAbs, absY, -1)
	if len(e) != 24 || binary.LittleEndian.Uint16(e[16:]) != evAbs || binary.LittleEndian.Uint16(e[18:]) != absY || int32(binary.LittleEndian.Uint32(e[20:])) != -1 {
		t.Fatalf("bad event %v", e)
	}
}

func TestClamp(t *testing.T) {
	for _, c := range [][3]int32{{-5, 1919, 0}, {5000, 1919, 1919}, {700, 1919, 700}} {
		if got := clamp(c[0], c[1]); got != c[2] {
			t.Errorf("clamp(%d,%d)=%d want %d", c[0], c[1], got, c[2])
		}
	}
}
