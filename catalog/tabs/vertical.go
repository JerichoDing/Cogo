package tabs

import (
	"github.com/JerichoDing/cogo/pkg/nav"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Vertical() {
	tk := theme.SurfaceTokens()
	ui.Column().Style(s.Width(420)).Children(func() {
		nav.Tabs(ui.NewSignal(0), nav.TabsProps{Items: items[:3], Vertical: true}, func(i int) {

			ui.Text(panels[i]).Style(s.TextColor(tk.TextSecondary))
		})
	})
}
