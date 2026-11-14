# VitaSDK Go bindings

Go bindings for selected PlayStation Vita SDK APIs, designed for TinyGo's Vita
target.

This module currently provides these packages:

- `vita/ctrl` for controller input APIs from `psp2/ctrl.h`
- `vita/display` for display APIs from `psp2/display.h`
- `vita/modulemgr` for module manager APIs from `psp2/kernel/modulemgr.h`
- `vita/sysmem` for memory block APIs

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
