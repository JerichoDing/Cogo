package text

import (
	"github.com/egoist/mygo/ui"
	"github.com/JerichoDing/cogo/pkg/display"
)

const paragraph = "Cogo provides native desktop controls for Go. The same components render in the browser catalog so you can explore their appearance, sizing and behavior before using them in an app."

func Ellipsis(c *ui.Context) {
	ui.Column(c).Gap(16).Width(360).Children(func() {
		display.Text(c.Key(1), paragraph, display.TextProps{Rows: 1})
		display.Text(c.Key(2), paragraph, display.TextProps{Rows: 2, Type: display.TextSecondary})
	})
}
