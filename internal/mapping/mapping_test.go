package mapping

import (
	"testing"

	"github.com/bendahl/uinput"
)

func TestForKey(t *testing.T) {
	cases := []struct {
		name    string
		code    int
		pointer bool
		want    Action
	}{
		{"OK with pointer showing is left to the click", RemoteOK, true, Action{}},
		{"OK with pointer hidden is Enter", RemoteOK, false, Action{Key, uinput.KeyEnter}},
		{"red is right click", RemoteRed, true, Action{RightButton, 0}},
		{"green opens launcher", RemoteGreen, false, Action{Key, uinput.KeyLeftmeta}},
		{"blue is Escape", RemoteBlue, false, Action{Key, uinput.KeyEsc}},
		{"0", Remote0, false, Action{Key, uinput.Key0}},
		{"1", Remote0 + 1, false, Action{Key, uinput.Key1}},
		{"9", Remote9, false, Action{Key, uinput.Key9}},
		{"left arrow", RemoteLeft, true, Action{Key, uinput.KeyLeft}},
		{"play", RemotePlay, false, Action{Key, uinput.KeyPlaypause}},
		{"unknown code is ignored", 1, false, Action{}},
		{"volume keys never arrive but would be ignored", 447, false, Action{}},
		{"raw evdev code is not passed through", uinput.KeyLeftctrl, false, Action{}},
	}
	for _, c := range cases {
		if got := ForKey(c.code, c.pointer); got != c.want {
			t.Errorf("%s: ForKey(%d, %v) = %+v, want %+v", c.name, c.code, c.pointer, got, c.want)
		}
	}
}

func TestDigitsAreContiguous(t *testing.T) {
	// uinput.Key1..Key9 must be consecutive for ForKey's arithmetic.
	if uinput.Key9-uinput.Key1 != 8 {
		t.Fatalf("Key1..Key9 not consecutive")
	}
}

func TestWheelSteps(t *testing.T) {
	cases := []struct {
		wheelDelta, deltaY float64
		want               int32
	}{
		{120, 0, 1}, {-120, 0, -1}, // old browsers: one notch, not 120
		{0, 100, -1}, {0, -53, 1}, // newer browsers: deltaY only, down is positive
		{120, -100, 1}, // wheelDelta wins when both are present
		{0, 0, 0},
	}
	for _, c := range cases {
		if got := WheelSteps(c.wheelDelta, c.deltaY); got != c.want {
			t.Errorf("WheelSteps(%v, %v) = %d, want %d", c.wheelDelta, c.deltaY, got, c.want)
		}
	}
}
