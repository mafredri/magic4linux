// Package vdev creates the virtual absolute pointer magic4linux uses on Linux.
//
// It is modelled on QEMU's usb-tablet: ABS_X/ABS_Y, left/right/middle buttons
// and a wheel on one device, with no BTN_TOUCH. libinput (and so KWin, Mutter
// and X) treats that as an absolute pointer: the cursor goes exactly where the
// TV's pointer is, and clicks and scrolling happen at that spot.
package vdev

import (
	"encoding/binary"
	"fmt"
	"os"
	"syscall"
	"time"
)

// Linux input constants (linux/input-event-codes.h, linux/uinput.h).
const (
	evSyn, evKey, evRel, evAbs = 0x00, 0x01, 0x02, 0x03
	synReport                  = 0
	absX, absY                 = 0x00, 0x01
	relWheel                   = 0x08
	BtnLeft, BtnRight, BtnMid  = 0x110, 0x111, 0x112
	uiSetEvbit                 = 0x40045564
	uiSetKeybit                = 0x40045565
	uiSetRelbit                = 0x40045566
	uiSetAbsbit                = 0x40045567
	uiDevCreate, uiDevDestroy  = 0x5501, 0x5502
	busVirtual                 = 0x06
	nameSize, absCount         = 80, 64
)

// Pointer is an absolute pointing device of the given width and height.
type Pointer struct {
	f    *os.File
	w, h int32
}

func ioctl(f *os.File, req, arg uintptr) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), req, arg); e != 0 {
		return e
	}
	return nil
}

// UserDev builds the legacy struct uinput_user_dev for the device: name,
// input_id, ff_effects_max, then absmax, absmin, absfuzz and absflat.
func UserDev(name string, w, h int32) []byte {
	b := make([]byte, nameSize+8+4+4*absCount*4)
	copy(b[:nameSize-1], name)
	o := nameSize
	binary.LittleEndian.PutUint16(b[o:], busVirtual)
	binary.LittleEndian.PutUint16(b[o+2:], 0x4d34) // "M4"
	binary.LittleEndian.PutUint16(b[o+4:], 0x5043) // "PC"
	binary.LittleEndian.PutUint16(b[o+6:], 1)
	absmax := nameSize + 8 + 4
	binary.LittleEndian.PutUint32(b[absmax+4*absX:], uint32(w-1))
	binary.LittleEndian.PutUint32(b[absmax+4*absY:], uint32(h-1))
	return b // absmin, absfuzz, absflat stay 0
}

// NewPointer creates the device. w and h are the coordinate space the TV uses.
func NewPointer(name string, w, h int32) (*Pointer, error) {
	f, err := os.OpenFile("/dev/uinput", os.O_WRONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, fmt.Errorf("open /dev/uinput: %w", err)
	}
	fail := func(what string, err error) (*Pointer, error) {
		f.Close()
		return nil, fmt.Errorf("uinput %s: %w", what, err)
	}
	for _, ev := range []uintptr{evSyn, evKey, evRel, evAbs} {
		if err := ioctl(f, uiSetEvbit, ev); err != nil {
			return fail("evbit", err)
		}
	}
	for _, k := range []uintptr{BtnLeft, BtnRight, BtnMid} {
		if err := ioctl(f, uiSetKeybit, k); err != nil {
			return fail("keybit", err)
		}
	}
	if err := ioctl(f, uiSetRelbit, relWheel); err != nil {
		return fail("relbit", err)
	}
	for _, a := range []uintptr{absX, absY} {
		if err := ioctl(f, uiSetAbsbit, a); err != nil {
			return fail("absbit", err)
		}
	}
	if _, err := f.Write(UserDev(name, w, h)); err != nil {
		return fail("setup", err)
	}
	if err := ioctl(f, uiDevCreate, 0); err != nil {
		return fail("create", err)
	}
	time.Sleep(200 * time.Millisecond) // let udev and the desktop pick it up
	return &Pointer{f: f, w: w, h: h}, nil
}

// Event encodes a struct input_event for 64-bit Linux (16-byte timeval).
func Event(typ, code uint16, value int32) []byte {
	b := make([]byte, 24)
	binary.LittleEndian.PutUint16(b[16:], typ)
	binary.LittleEndian.PutUint16(b[18:], code)
	binary.LittleEndian.PutUint32(b[20:], uint32(value))
	return b
}

func (p *Pointer) write(evs ...[]byte) error {
	var all []byte
	for _, e := range evs {
		all = append(all, e...)
	}
	all = append(all, Event(evSyn, synReport, 0)...)
	_, err := p.f.Write(all)
	return err
}

// MoveTo places the pointer, clamped to the device's area.
func (p *Pointer) MoveTo(x, y int32) error {
	x, y = clamp(x, p.w-1), clamp(y, p.h-1)
	return p.write(Event(evAbs, absX, x), Event(evAbs, absY, y))
}

// Button presses or releases BtnLeft, BtnRight or BtnMid.
func (p *Pointer) Button(code uint16, down bool) error {
	v := int32(0)
	if down {
		v = 1
	}
	return p.write(Event(evKey, code, v))
}

// Wheel scrolls; positive is up.
func (p *Pointer) Wheel(steps int32) error { return p.write(Event(evRel, relWheel, steps)) }

// Close removes the device.
func (p *Pointer) Close() error {
	_ = ioctl(p.f, uiDevDestroy, 0)
	return p.f.Close()
}

func clamp(v, max int32) int32 {
	if v < 0 {
		return 0
	}
	if v > max {
		return max
	}
	return v
}
