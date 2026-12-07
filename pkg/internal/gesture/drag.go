// Package gesture handles pointer gestures shared by Cogo components.
package gesture

import "github.com/egoist/mygo/ui"

// OnDrag reports incremental window-space movement during a primary pointer drag.
// The first call has zero movement and the final call has held false.
func OnDrag(e ui.Element, change func(dx, dy float32, held bool)) {
	var last ui.Point
	held := false
	e.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			last, held = ev.Window, true
			change(0, 0, true)
		case ui.PointerMove:
			if held {
				change(ev.Window.X-last.X, ev.Window.Y-last.Y, true)
				last = ev.Window
			}
		case ui.PointerRelease, ui.PointerCancel:
			if held {
				held = false
				change(0, 0, false)
			}
		}
	})
}
