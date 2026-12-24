// Package mapping turns Magic Remote input from the TV into Linux input
// actions. It holds no state and touches no devices, so it can be tested
// anywhere.
package mapping

import "github.com/bendahl/uinput"

// Kind of action a remote button produces on the PC.
type Kind int

const (
	None         Kind = iota // ignore the button
	Key                      // press or release Linux key Action.Key
	LeftButton               // left mouse button
	RightButton              // right mouse button
	MiddleButton             // middle mouse button
)

// Action for one remote button.
type Action struct {
	Kind Kind
	Key  int // Linux key code when Kind is Key
}

// webOS key codes (DOM keyCode values) sent by the TV app.
const (
	RemoteOK          = 13
	RemoteChannelUp   = 33
	RemoteChannelDown = 34
	RemoteLeft        = 37
	RemoteUp          = 38
	RemoteRight       = 39
	RemoteDown        = 40
	Remote0           = 48
	Remote9           = 57
	RemotePause       = 19
	RemoteRed         = 403
	RemoteGreen       = 404
	RemoteYellow      = 405
	RemoteBlue        = 406
	RemoteStop        = 413
	RemotePlay        = 415
	RemoteRewind      = 412
	RemoteFastForward = 417
	RemoteBack        = 461
)

var table = map[int]Action{
	RemoteOK:          {Key, uinput.KeyEnter}, // only reaches here when the pointer is hidden; see ForKey
	RemoteChannelUp:   {Key, uinput.KeyPageup},
	RemoteChannelDown: {Key, uinput.KeyPagedown},
	RemoteLeft:        {Key, uinput.KeyLeft},
	RemoteUp:          {Key, uinput.KeyUp},
	RemoteRight:       {Key, uinput.KeyRight},
	RemoteDown:        {Key, uinput.KeyDown},
	RemoteRed:         {RightButton, 0},
	RemoteGreen:       {Key, uinput.KeyLeftmeta}, // opens the desktop's app launcher
	RemoteYellow:      {Key, uinput.KeyEnter},
	RemoteBlue:        {Key, uinput.KeyEsc},
	RemoteBack:        {Key, uinput.KeyBackspace},
	RemotePlay:        {Key, uinput.KeyPlaypause},
	RemotePause:       {Key, uinput.KeyPlaypause},
	RemoteStop:        {Key, uinput.KeyStopcd},
	RemoteRewind:      {Key, uinput.KeyRewind},
	RemoteFastForward: {Key, uinput.KeyFastforward},
}

// ForKey returns what a remote button does. Unknown codes do nothing, so a
// sender cannot type arbitrary keys. cursorVisible is true when the TV's
// pointer was showing: OK then arrives as a mouse click as well, so its key
// press is dropped to avoid a click plus an Enter.
func ForKey(code int, cursorVisible bool) Action {
	if code == RemoteOK && cursorVisible {
		return Action{}
	}
	if code >= Remote0 && code <= Remote9 {
		if code == Remote0 {
			return Action{Key, uinput.Key0}
		}
		return Action{Key, uinput.Key1 + (code - Remote0 - 1)}
	}
	return table[code]
}

// WheelSteps turns one wheel event into scroll steps: positive scrolls up.
// The TV may report wheelDelta (+-120 per notch, positive is up) or, on
// newer browsers, only deltaY (positive is down). Either way one event is
// one notch, so the result is -1, 0 or 1.
func WheelSteps(wheelDelta, deltaY float64) int32 {
	switch {
	case wheelDelta > 0:
		return 1
	case wheelDelta < 0:
		return -1
	case deltaY > 0:
		return -1
	case deltaY < 0:
		return 1
	}
	return 0
}
