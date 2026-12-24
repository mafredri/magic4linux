// Command magic4linux turns the LG Magic Remote into a mouse and keyboard on
// this Linux PC, using the magic4pc app running on the TV.
package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/bendahl/uinput"

	"github.com/mafredri/magic4linux/internal/mapping"
	"github.com/mafredri/magic4linux/internal/vdev"
	"github.com/mafredri/magic4linux/m4p"
)

const (
	broadcastPort = 42830
	// The TV app reports pointer positions in its own 1920x1080 space; the
	// virtual touchpad maps that onto the whole desktop.
	tvWidth, tvHeight = 1920, 1080
)

func main() {
	tv := flag.String("tv", "", "only accept the TV at this IP address (recommended)")
	debug := flag.Bool("debug", false, "log every message from the TV, including button presses")
	flag.Parse()

	var only net.IP
	if *tv != "" {
		if only = net.ParseIP(*tv); only == nil {
			log.Fatalf("-tv %q is not an IP address", *tv)
		}
	} else {
		log.Printf("no -tv given: the first TV that announces itself on the network is accepted")
	}
	m4p.Debug = *debug

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, only); err != nil {
		log.Fatal(err)
	}
}

type devices struct {
	kbd uinput.Keyboard
	ptr *vdev.Pointer // absolute pointer: position, buttons and wheel on one device
}

func run(ctx context.Context, only net.IP) error {
	var d devices
	var err error
	if d.kbd, err = uinput.CreateKeyboard("/dev/uinput", []byte("magic4linux-keyboard")); err != nil {
		return fmt.Errorf("create virtual keyboard (is /dev/uinput writable by you?): %w", err)
	}
	defer d.kbd.Close()
	if d.ptr, err = vdev.NewPointer("magic4linux-pointer", tvWidth, tvHeight); err != nil {
		return fmt.Errorf("create virtual pointer: %w", err)
	}
	defer d.ptr.Close()

	disc, err := m4p.NewDiscoverer(broadcastPort, only)
	if err != nil {
		return err
	}
	defer disc.Close()

	log.Printf("waiting for the magic4pc app on the TV")
	for {
		select {
		case <-ctx.Done():
			return nil
		case dev := <-disc.NextDevice():
			if err := connect(ctx, dev, d); err != nil && ctx.Err() == nil {
				log.Printf("disconnected: %v", err)
			}
		}
	}
}

// held tracks what is pressed, so a dropped connection never leaves a key or
// button stuck down on the PC.
type held struct {
	keys    map[int]bool
	buttons map[mapping.Kind]bool
}

func (h *held) releaseAll(d devices) {
	for k := range h.keys {
		_ = d.kbd.KeyUp(k)
	}
	for b := range h.buttons {
		_ = button(d, b, false)
	}
	h.keys, h.buttons = map[int]bool{}, map[mapping.Kind]bool{}
}

func button(d devices, kind mapping.Kind, down bool) error {
	switch kind {
	case mapping.LeftButton:
		return d.ptr.Button(vdev.BtnLeft, down)
	case mapping.RightButton:
		return d.ptr.Button(vdev.BtnRight, down)
	case mapping.MiddleButton:
		return d.ptr.Button(vdev.BtnMid, down)
	}
	return nil
}

func (h *held) apply(d devices, a mapping.Action, down bool) error {
	switch a.Kind {
	case mapping.None:
		return nil
	case mapping.Key:
		if down {
			h.keys[a.Key] = true
			return d.kbd.KeyDown(a.Key)
		}
		delete(h.keys, a.Key)
		return d.kbd.KeyUp(a.Key)
	default:
		if down {
			h.buttons[a.Kind] = true
		} else {
			delete(h.buttons, a.Kind)
		}
		return button(d, a.Kind, down)
	}
}

func connect(ctx context.Context, dev m4p.DeviceInfo, d devices) error {
	addr := fmt.Sprintf("%s:%d", dev.IPAddr, dev.Port)
	log.Printf("connecting to %s (%s)", addr, dev.Model)
	client, err := m4p.Dial(ctx, addr)
	if err != nil {
		return err
	}
	defer client.Close()
	log.Printf("connected")

	h := &held{}
	h.releaseAll(d)
	defer h.releaseAll(d)

	for {
		m, err := client.Recv(ctx)
		if err != nil {
			return err
		}
		switch m.Type {
		case m4p.InputMessage:
			p := m.Input.Parameters
			if err := h.apply(d, mapping.ForKey(p.KeyCode, p.CursorVisible), p.IsDown); err != nil {
				log.Printf("key %d: %v", p.KeyCode, err)
			}

		case m4p.MouseMessage:
			kind := mapping.LeftButton
			switch m.Mouse.Button {
			case 1:
				kind = mapping.MiddleButton
			case 2:
				kind = mapping.RightButton
			}
			switch m.Mouse.Type {
			case "mousedown":
				err = h.apply(d, mapping.Action{Kind: kind}, true)
			case "mouseup":
				err = h.apply(d, mapping.Action{Kind: kind}, false)
			}
			if err != nil {
				log.Printf("mouse: %v", err)
			}

		case m4p.WheelMessage:
			if steps := mapping.WheelSteps(m.Wheel.Delta, m.Wheel.DeltaY); steps != 0 {
				if err := d.ptr.Wheel(steps); err != nil {
					log.Printf("wheel: %v", err)
				}
			}

		case m4p.RemoteUpdateMessage:
			x, y, ok := coordinate(m.RemoteUpdate.Payload)
			if ok && !glitch(x, y) {
				_ = d.ptr.MoveTo(x, y)
			}
		}
	}
}

// coordinate reads the pointer position from a remote_update payload, which
// starts with returnValue (1 byte), deviceId (1 byte), then x and y (int32
// little-endian), in the default filter order the client asks for.
func coordinate(payload []byte) (x, y int32, ok bool) {
	r := bytes.NewReader(payload)
	var returnValue, deviceID uint8
	var c [2]int32
	if binary.Read(r, binary.LittleEndian, &returnValue) != nil ||
		binary.Read(r, binary.LittleEndian, &deviceID) != nil ||
		binary.Read(r, binary.LittleEndian, c[:]) != nil {
		return 0, 0, false
	}
	return clamp(c[0], tvWidth), clamp(c[1], tvHeight), true
}

// glitch reports the sensor's occasional x=0 readings (seen on the real TV:
// 0,0 / 0,99 / 0,625 / 0,769 between normal values), which would snap the
// pointer to the left edge. A real pointer at the very left edge is still
// reached at x=1.
func glitch(x, y int32) bool { return x == 0 }

func clamp(v, max int32) int32 {
	if v < 0 {
		return 0
	}
	if v > max {
		return max
	}
	return v
}
