package text

import (
	"github.com/JerichoDing/cogo/pkg/display"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const paragraph = "Cogo provides native desktop controls for Go. The same components render in the browser catalog so you can explore their appearance, sizing and behavior before using them in an app."

func Ellipsis() {
	ui.Column().Style(s.Gap(16), s.Width(360)).Children(func() {
		display.Text(paragraph, display.TextProps{Rows: 1})
		display.Text(paragraph, display.TextProps{Rows: 2, Type: display.TextSecondary})
	})
}
