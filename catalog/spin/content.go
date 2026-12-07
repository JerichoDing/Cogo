package spin

import (
	"github.com/JerichoDing/cogo/pkg/choice"
	"github.com/JerichoDing/cogo/pkg/feedback"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Content() {
	loading := ui.NewSignal(true)
	tk := theme.SurfaceTokens()
	ui.Column().Style(s.Gap(12), s.Width(400)).Children(func() {
		choice.Switch(loading, choice.SwitchProps{})

		ui.Column().Style(s.Padding(16), s.Radius(8), s.BorderWidth(1), s.BorderColor(tk.BorderSecondary), s.BorderStyle(s.Dashed)).Children(func() {
			feedback.Spin(feedback.SpinProps{Tip: "Loading…", Spinning: loading}, func() {
				ui.Column().Style(s.Height(96)).Children(func() { ui.Text("content") })
			})
		})
	})
}
