# magic4linux

Allows you to use the magic remote on your webOS LG TV as a keyboard/mouse for your ~~PC~~ Linux machine.

This is a Linux implementation of the [Wouterdek/magic4pc](https://github.com/Wouterdek/magic4pc) client.

A virtual keyboard and mouse is created via the `/dev/uinput` interface, as provided by the [bendahl/uinput](https://github.com/bendahl/uinput) library. For non-root usage, please add udev rules as instructed in the [`uinput`](https://github.com/bendahl/uinput#uinput-----) documentation.

## Installation

```shell
go install github.com/mafredri/magic4linux/cmd/magic4linux
```

## Usage

There are no options yet.

```shell
magic4linux
```

## Building for other platforms

```shell
git clone https://github.com/mafredri/magic4linux
cd magic4linux/cmd/magic4linux
GOOS=linux GOARCH=arm64 go build
```

## Changes for webOS 10 (TV app 1.2.5)

- **Clicks work.** Buttons and the wheel go through a normal virtual mouse.
  Desktops ignore button presses on the absolute "touchpad" device, which
  is now used only to place the pointer.
- **OK is one click, not click plus Enter.** With the updated TV app, OK
  while the pointer is showing is only a click. With the pointer hidden
  (arrow keys), OK is Enter.
- **One scroll step per wheel notch** (it was 120), and scrolling works when
  the TV only reports `deltaY`.
- **Only known remote buttons do anything.** Unknown key codes used to be
  passed straight to the kernel, so anything on the network could type any
  key.
- **`-tv <ip>`** accepts only your TV. Without it, the first device that
  announces itself is trusted.
- **No keylog.** Button presses are no longer logged unless `-debug` is set.
- **Keys and buttons are released if the connection drops**, so nothing
  stays stuck down.
- **Errors instead of panics.** A busy port or missing `/dev/uinput` now
  gives an error message.

### Buttons

| Remote | PC |
|---|---|
| Point and OK / wheel click | Move and left click |
| Red | Right click |
| Green | Super (app launcher) |
| Yellow | Enter |
| Blue | Escape |
| Back | Backspace |
| Arrows, 0-9, Ch +/- | Arrows, 0-9, Page Up/Down |
| Play, Pause, Stop, Rewind, Fast forward | Media keys |
| Wheel | Scroll |

Edit `internal/mapping/mapping.go` to change these.

### Checking the connection first

`go build ./cmd/m4pdump && ./m4pdump -tv <tv-ip>` prints what the TV sends and what
magic4linux would do with it, without creating any input devices.

### Compatibility

This client works with the original TV app and the updated one (magic4pc TV app
1.2.5, offered as a separate pull request). The **original** client rejects the updated TV app's button,
click and wheel messages, because it refuses unknown JSON fields, so update both together.

### Setup

1. Build: `go build -o ~/.local/bin/magic4linux ./cmd/magic4linux`
2. Allow the virtual devices: `contrib/70-magic4linux-uinput.rules` (instructions inside).
   If `/dev/uinput` is missing, run `sudo modprobe uinput`, and add `uinput` to
   `/etc/modules-load.d/uinput.conf` to load it at every boot.
3. Firewall: allow **UDP 42830 from the TV's address only**. The TV's replies
   to the client are return traffic, so they need no rule.
   - firewalld: `sudo firewall-cmd --permanent --add-rich-rule='rule family=ipv4 source address=<tv-ip> port port=42830 protocol=udp accept' && sudo firewall-cmd --reload`
   - ufw: `sudo ufw allow from <tv-ip> to any port 42830 proto udp`
4. Run: `magic4linux -tv <tv-ip>`, or use `contrib/magic4linux.service`.
