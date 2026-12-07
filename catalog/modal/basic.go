package modal

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/feedback"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	publishOpen := ui.NewSignal(false)
	tk := theme.SurfaceTokens()
	action.Button("Open modal", action.ButtonProps{Variant: action.Primary}).OnClick(func() { publishOpen.Set(true) })
	feedback.Modal(publishOpen, feedback.ModalProps{OnOK: func() { publishOpen.Set(false) }, Title: "Publish changes"}, func() {

		ui.Text("Your edits go live for everyone with access to this page. You can roll back from the history panel.").
			Style(s.TextColor(tk.TextSecondary), s.LineHeight(1.6))
	})

}
