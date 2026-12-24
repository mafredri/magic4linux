package m4p

import "testing"

func TestDecodeOldAndNewTVApp(t *testing.T) {
	// The original TV app (1.0) and the updated one must both decode; the
	// decoder rejects unknown fields, so new fields must be declared.
	cases := []struct {
		name, in string
		check    func(Message) bool
	}{
		{"old input", `{"t":"input","parameters":{"keyCode":403,"isDown":true}}`,
			func(m Message) bool { return m.Input.Parameters.KeyCode == 403 && m.Input.Parameters.IsDown }},
		{"new input", `{"t":"input","parameters":{"keyCode":13,"isDown":true,"cursorVisible":true}}`,
			func(m Message) bool { return m.Input.Parameters.CursorVisible }},
		{"old wheel", `{"t":"wheel","wheel":{"x":1,"y":2,"delta":-120}}`,
			func(m Message) bool { return m.Wheel.Delta == -120 }},
		{"new wheel", `{"t":"wheel","wheel":{"x":1,"y":2,"delta":0,"deltaY":100}}`,
			func(m Message) bool { return m.Wheel.DeltaY == 100 }},
		{"new mouse", `{"t":"mouse","mouse":{"type":"mousedown","button":2,"x":5,"y":6}}`,
			func(m Message) bool { return m.Mouse.Type == "mousedown" && m.Mouse.Button == 2 }},
		{"advert", `{"t":"magic4pc_ad","version":1,"model":"TEST-MODEL","port":42831,"mac":"00:11:22:33:44:55"}`,
			func(m Message) bool { return m.DeviceInfo != nil && m.DeviceInfo.Port == 42831 }},
	}
	for _, c := range cases {
		m, err := decode([]byte(c.in))
		if err != nil || !c.check(m) {
			t.Errorf("%s: err=%v msg=%+v", c.name, err, m)
		}
	}
	if _, err := decode([]byte(`{"t":"input","surprise":1}`)); err == nil {
		t.Error("unknown field accepted")
	}
}
