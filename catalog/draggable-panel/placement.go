package draggablepanel

import (
	"github.com/JerichoDing/cogo/pkg/layout"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Placement() {
	tk := theme.SurfaceTokens()
	frame(tk, func() {
		layout.DraggablePanel(ui.NewSignal(float32(220)), ui.NewSignal(true), layout.DraggablePanelProps{Placement: layout.Left, CollapseThreshold: 120}, func() {
			ui.Column().Style(s.Padding(16), s.Gap(6)).Children(func() {
				ui.Text("Sessions").Style(s.FontWeight(600))

				ui.Text("Drag below 120 DIPs to collapse.").Style(s.TextColor(tk.TextSecondary))
			})
		})
		ui.Column().Style(s.Grow(1), s.Padding(16)).Children(func() {

			ui.Text("Main content").Style(s.TextColor(tk.TextSecondary))
		})
	})
}
