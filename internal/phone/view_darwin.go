package phone

/*
#cgo CFLAGS: -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework WebKit -framework QuartzCore
#include <stdlib.h>
void *dkstPhoneCreate(void *window, const char *address, const char *relay, const char *script);
void dkstPhoneLayout(void *view, double x, double y, double w, double h, double cssWidth, double cssHeight);
void dkstPhoneClose(void *view);
int dkstHideApplication(int pid);
*/
import "C"

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"strings"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed adapter.js
var script string

type View struct {
	native unsafe.Pointer
}

func New(window *application.WebviewWindow, address, relay string) (*View, error) {
	u, err := url.Parse(address)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("invalid phone webview address")
	}
	origin, err := json.Marshal(u.Scheme + "://" + u.Host)
	if err != nil {
		return nil, err
	}
	target := C.CString(address)
	base := C.CString(relay)
	adapter := C.CString(strings.Replace(script, "__DKST_PLUGIN_ORIGIN__", string(origin), 1))
	defer C.free(unsafe.Pointer(target))
	defer C.free(unsafe.Pointer(base))
	defer C.free(unsafe.Pointer(adapter))
	pointer := application.InvokeSyncWithResult(func() unsafe.Pointer {
		if host := window.NativeWindow(); host != nil {
			return C.dkstPhoneCreate(host, target, base, adapter)
		}
		return nil
	})
	if pointer == nil {
		return nil, fmt.Errorf("could not create the phone browser")
	}
	return &View{native: pointer}, nil
}

func (v *View) Layout(x, y, width, height, cssWidth, cssHeight float64) {
	for _, n := range []float64{x, y, width, height, cssWidth, cssHeight} {
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return
		}
	}
	application.InvokeAsync(func() {
		if v.native != nil {
			C.dkstPhoneLayout(v.native, C.double(x), C.double(y), C.double(width), C.double(height), C.double(cssWidth), C.double(cssHeight))
		}
	})
}

func (v *View) Close() {
	application.InvokeAsync(func() {
		if v.native != nil {
			C.dkstPhoneClose(v.native)
			v.native = nil
		}
	})
}

func HideApplication(pid int) bool {
	return application.InvokeSyncWithResult(func() bool {
		return C.dkstHideApplication(C.int(pid)) != 0
	})
}
