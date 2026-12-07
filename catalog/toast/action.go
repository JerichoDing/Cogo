package toast

import (
	"strconv"

	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/feedback"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Action() {
	archived, restored := ui.NewSignal(0), ui.NewSignal(0)
	tk := theme.SurfaceTokens()
	ui.Column().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		action.Button("Archive conversation", action.ButtonProps{}).OnClick(func() {
			archived.Set(archived.Peek() + 1)
			feedback.ShowToast(feedback.ToastProps{
				Title: "Conversation archived", Action: "Undo", Timeout: -1,
				OnAction: func() { restored.Set(restored.Peek() + 1) },
			})
		})

		ui.Text(func() string { return "Undone " + strconv.Itoa(restored.Get()) + " of " + strconv.Itoa(archived.Get()) }).Style(s.TextColor(tk.TextSecondary))
	})
	feedback.ToastHost(feedback.ToastHostProps{})
}
