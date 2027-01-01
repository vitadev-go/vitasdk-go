# VitaSDK Go bindings

Go bindings for selected PlayStation Vita SDK APIs, designed for TinyGo's Vita
target.

This module currently provides these packages:

- `vita/ctrl` for controller input APIs from `psp2/ctrl.h`
- `vita/display` for display APIs from `psp2/display.h`
- `vita/modulemgr` for module manager APIs from `psp2/kernel/modulemgr.h`
- `vita/sysmem` for memory block APIs
- `vita/common` for shared Vita ABI types
- `vita/io` for file, directory, metadata, and device-control APIs from `psp2/io`
- `vita/net` for SceNet initialization, resolver, and socket APIs
- `vita/netctl` for network state and interface information
- `vita/sysmodule` for loading Vita system modules

## Controller example

Applications using the controller bindings must link `SceCtrl_stub`:

```go
import "github.com/vitadev-go/vitasdk-go/vita/ctrl"

ctrl.SetSamplingMode(ctrl.ModeAnalog)
var pad ctrl.Data
ctrl.PeekBufferPositive(ctrl.PortDefault, &pad, 1)
if pad.Buttons&ctrl.ButtonCross != 0 {
	// Cross is pressed.
}
```


## I/O example

The `vita/io` package exposes low-level Vita I/O calls and a `File` wrapper
that implements Go's `io.Reader`, `io.Writer`, `io.Seeker`, and `io.Closer`.
Paths must be NUL-terminated. Apps using these bindings should list
`SceIofilemgr_stub` in their `vitago.json` libraries.

```go
import (
	"io"

	vitaio "github.com/vitadev-go/vitasdk-go/vita/io"
)

func copyFile() error {
	sourcePath := []byte("ux0:source.txt\x00")
	destPath := []byte("ux0:copy.txt\x00")
	src, err := vitaio.OpenFile(&sourcePath[0], vitaio.OpenReadOnly, 0)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := vitaio.OpenFile(&destPath[0], vitaio.OpenWriteOnly|vitaio.OpenCreate|vitaio.OpenTruncate, 0666)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}
```

## Networking bindings

The networking bindings follow the VitaSDK header groups:

- `vita/net` for SceNet initialization, DNS, sockets, epoll, packet dumps, and address utilities
- `vita/netctl` for connection state and interface information
- `vita/sysmodule` for loading system modules such as `SCE_SYSMODULE_NET`

Applications that call these APIs should link `SceSysmodule_stub`,
`SceNet_stub`, and `SceNetCtl_stub`. The calls expose VitaSDK return codes
as `int32`; negative values indicate errors.

```go
package main

import (
	"net/http"
	"unsafe"

	vitanet "github.com/vitadev-go/vitasdk-go/vita/net"
	"github.com/vitadev-go/vitasdk-go/vita/netctl"
	"github.com/vitadev-go/vitasdk-go/vita/sysmodule"
)

var netMemory [1<<20 + 4095]byte

func initNetworking() bool {
	if sysmodule.LoadModule(sysmodule.ModuleNet) < 0 {
		return false
	}
	base := (uintptr(unsafe.Pointer(&netMemory[0])) + 4095) &^ uintptr(4095)
	param := vitanet.InitParam{Memory: unsafe.Pointer(base), Size: 1 << 20}
	if vitanet.Init(&param) < 0 || netctl.Init() < 0 {
		return false
	}
	var state int32
	return netctl.InetGetState(&state) >= 0 && state == netctl.StateConnected
}

func main() {
	if !initNetworking() {
		println("Vita network is unavailable")
		return
	}
	response, err := http.Get("http://example.com/")
	if err != nil {
		println(err.Error())
		return
	}
	defer response.Body.Close()
	println(response.Status)
}
```

The memory passed to `vitanet.Init` must remain allocated for the lifetime of
networking. TinyGo's Vita netdev uses the SceNet sockets after this setup; it
checks SceNetCtl state before opening or resolving network connections.

## RTC bindings

The `vita/rtc` package provides bindings for date, time, tick, conversion,
formatting, and parsing APIs from `psp2/rtc.h`. Applications using these APIs
should link `SceRtc_stub`.

```go
import (
	"github.com/vitadev-go/vitasdk-go/vita/common"
	"github.com/vitadev-go/vitasdk-go/vita/rtc"
)

var now common.DateTime
if result := rtc.GetCurrentClockLocalTime(&now); result < 0 {
	println("RTC error:", result)
} else {
	println(now.Year, now.Month, now.Day, now.Hour, now.Minute, now.Second)
}
```
