// Command m4pdump connects to the magic4pc TV app and prints what it sends,
// with the action magic4linux would take, without creating any input
// devices. Use it to check the TV side and the network before magic4linux.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mafredri/magic4linux/internal/mapping"
	"github.com/mafredri/magic4linux/m4p"
)

func main() {
	tv := flag.String("tv", "", "only accept the TV at this IP address")
	port := flag.Int("port", 42830, "UDP port the TV announces itself on")
	n := flag.Int("n", 0, "exit after printing this many lines of input, mouse, wheel or pointer (0: run until stopped)")
	timeout := flag.Duration("timeout", 0, "give up after this long (0: no limit)")
	flag.Parse()

	var only net.IP
	if *tv != "" {
		only = net.ParseIP(*tv)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if *timeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, *timeout)
		defer cancel()
	}
	d, err := m4p.NewDiscoverer(*port, only)
	if err != nil {
		log.Fatal(err)
	}
	defer d.Close()
	fmt.Println("waiting for TV advert")
	var dev m4p.DeviceInfo
	select {
	case dev = <-d.NextDevice():
	case <-ctx.Done():
		log.Fatal("no TV found")
	}
	fmt.Printf("found %s at %s:%d\n", dev.Model, dev.IPAddr, dev.Port)
	c, err := m4p.Dial(ctx, fmt.Sprintf("%s:%d", dev.IPAddr, dev.Port))
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()
	count, pointers := 0, 0
	var last time.Time
	for *n == 0 || count < *n {
		m, err := c.Recv(ctx)
		if err != nil {
			fmt.Println("stopped:", err)
			return
		}
		switch m.Type {
		case m4p.InputMessage:
			p := m.Input.Parameters
			fmt.Printf("key %d down=%v pointer=%v -> %+v\n", p.KeyCode, p.IsDown, p.CursorVisible, mapping.ForKey(p.KeyCode, p.CursorVisible))
		case m4p.MouseMessage:
			fmt.Printf("mouse %s button=%d at %d,%d\n", m.Mouse.Type, m.Mouse.Button, m.Mouse.X, m.Mouse.Y)
		case m4p.WheelMessage:
			fmt.Printf("wheel delta=%v deltaY=%v -> %d step(s)\n", m.Wheel.Delta, m.Wheel.DeltaY, mapping.WheelSteps(m.Wheel.Delta, m.Wheel.DeltaY))
		case m4p.RemoteUpdateMessage:
			// Printed at most five times a second; only printed lines count towards -n.
			pointers++
			p := m.RemoteUpdate.Payload
			if len(p) < 10 || time.Since(last) < 200*time.Millisecond {
				continue
			}
			x := int32(p[2]) | int32(p[3])<<8 | int32(p[4])<<16 | int32(p[5])<<24
			y := int32(p[6]) | int32(p[7])<<8 | int32(p[8])<<16 | int32(p[9])<<24
			fmt.Printf("pointer %d,%d (%d updates so far)\n", x, y, pointers)
			last = time.Now()
		default:
			continue
		}
		count++
	}
}
