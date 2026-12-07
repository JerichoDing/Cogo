package hotkey

import (
	"github.com/JerichoDing/cogo/pkg/display"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	ui.Column().Style(s.Gap(16)).Children(func() {
		for _, platform := range []display.HotkeyPlatform{display.HotkeyApple, display.HotkeyOther} {
			ui.Row().Key(platform).Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				for _, keys := range []string{"mod+k", "mod+shift+p", "alt+enter", "ctrl+tab", "up", "esc"} {
					display.Hotkey(keys, display.HotkeyProps{Platform: platform})
				}
			})
		}
	})
}
