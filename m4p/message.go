package m4p

import (
	"bytes"
	"encoding/json"
	"log"
)

type MessageType string

// MessageType enums.
const (
	Magic4PCAdMessage   MessageType = "magic4pc_ad"
	SubSensorMessage    MessageType = "sub_sensor"
	RemoteUpdateMessage MessageType = "remote_update"
	InputMessage        MessageType = "input"
	MouseMessage        MessageType = "mouse"
	WheelMessage        MessageType = "wheel"
	KeepAliveMessage    MessageType = "keepalive"
)

// Message format sent over the wire.
type Message struct {
	Type    MessageType `json:"t"`
	Version int         `json:"version"`
	*DeviceInfo
	*Register
	*RemoteUpdate
	*Input
	Mouse Mouse `json:"mouse"`
	Wheel Wheel `json:"wheel"`
}

// NewMessage initializes a message with the type and protocol version.
func NewMessage(typ MessageType) Message {
	return Message{
		Type:    typ,
		Version: protocolVersion,
	}
}

// DeviceInfo represents a magic4pc server.
type DeviceInfo struct {
	Model  string `json:"model"`
	IPAddr string `json:"-"`
	Port   int    `json:"port"`
	MAC    string `json:"mac"`
}

// Register payload for registering a new client on the server.
type Register struct {
	UpdateFrequency int      `json:"updateFreq"`
	Filter          []string `json:"filter"`
}

// Input event (key pressed).
type Input struct {
	Parameters struct {
		KeyCode int  `json:"keyCode"`
		IsDown  bool `json:"isDown"`
		// CursorVisible is sent by the updated TV app: true when the TV's
		// pointer was showing, so OK also arrives as a mouse click.
		CursorVisible bool `json:"cursorVisible"`
	} `json:"parameters"`
}

// RemoteUpdate event, sensor data from the magic remote.
type RemoteUpdate struct {
	// filters []string
	Payload []byte `json:"payload"`
}

type Coordinates struct {
	X int32 `json:"x"`
	Y int32 `json:"y"`
}

type Mouse struct {
	Type   string `json:"type"`   // mousedown, mouseup
	Button int    `json:"button"` // DOM button: 0 left, 1 middle, 2 right
	Coordinates
}

type Wheel struct {
	Delta  float64 `json:"delta"`  // wheelDelta: +-120 per notch, positive is up (may be 0 on newer webOS)
	DeltaY float64 `json:"deltaY"` // positive is down (sent by the updated TV app)
	Coordinates
}

// type (
// 	ReturnValue  uint8
// 	DeviceID     uint8
// 	Gyroscope    struct{ X, Y, Z float32 }
// 	Acceleration struct{ X, Y, Z float32 }
// 	Quaternion   struct{ Q0, Q1, Q2, Q3 float32 }
// )

// func (ru RemoteUpdate) Coordinates() Coordinates {
// 	return Coordinates{}
// }

// func (ru RemoteUpdate) Acceleration() Acceleration {
// 	return Acceleration{}
// }

func decode(b []byte) (Message, error) {
	var m Message
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		log.Printf("m4p: decode: bad data (%d bytes): %v", len(b), err)
		return Message{}, err
	}

	return m, nil
}
