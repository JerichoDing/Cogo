package draggablepanel

import (
	"github.com/JerichoDing/cogo/pkg/layout"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	tk := theme.SurfaceTokens()
	frame(tk, func() {
		ui.Column().Style(s.Grow(1), s.Padding(16), s.Gap(6)).Children(func() {
			ui.Text("Conversation").Style(s.FontWeight(600))

			ui.Text("Drag the seam to resize the panel, or use the button on it to collapse it.").Style(s.TextColor(tk.TextSecondary))
		})
		layout.DraggablePanel(ui.NewSignal(float32(260)), ui.NewSignal(true), layout.DraggablePanelProps{MinSize: 200, MaxSize: 420}, func() {
			ui.Column().Style(s.Padding(16), s.Gap(6)).Children(func() {
				ui.Text("Details").Style(s.FontWeight(600))

				ui.Text("Participants, files and pinned messages.").Style(s.TextColor(tk.TextSecondary))
			})
		})
	})
}

func frame(tk *theme.Tokens, children func()) {
	ui.Row().Style(s.AlignSelf(s.Stretch), s.Height(260), s.Align(s.Stretch), s.Radius(tk.BorderRadiusLG), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(children)
}
