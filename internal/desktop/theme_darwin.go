package desktop

/*
#cgo LDFLAGS: -framework AppKit
void dkstSetWindowTheme(void *handle, int light);
*/
import "C"

import "github.com/wailsapp/wails/v3/pkg/application"

func (s *Service) SetLightTheme(light bool) {
	application.InvokeAsync(func() {
		window, _ := application.Get().Window.GetByName("capture")
		host, ok := window.(*application.WebviewWindow)
		if !ok {
			return
		}
		native := host.NativeWindow()
		if native == nil {
			return
		}
		var useLight C.int
		if light {
			useLight = 1
		}
		C.dkstSetWindowTheme(native, useLight)
	})
}
