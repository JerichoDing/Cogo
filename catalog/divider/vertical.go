package divider

import (
	"github.com/JerichoDing/cogo/pkg/layout"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Vertical() {
	tk := theme.SurfaceTokens()
	ui.Row().Style(s.Gap(10)).Children(func() {
		for i, label := range []string{"Edit", "View", "Help"} {
			if i > 0 {

				layout.Divider(layout.DividerProps{Vertical: true})
			}

			ui.Text(label).Key(label).Style(s.TextColor(tk.TextSecondary))
		}
	})
}
