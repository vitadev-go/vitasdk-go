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
