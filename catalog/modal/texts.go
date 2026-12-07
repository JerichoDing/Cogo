package modal

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/feedback"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Texts() {
	deleteOpen := ui.NewSignal(false)
	tk := theme.SurfaceTokens()
	action.Button("Delete project", action.ButtonProps{}).OnClick(func() { deleteOpen.Set(true) })
	p := feedback.ModalProps{OnOK: func() { deleteOpen.Set(false) }, Title: "Delete project?", Width: 400, OkText: "Delete", CancelText: "Keep it"}

	feedback.Modal(deleteOpen, p, func() {

		ui.Text("The project and its 12 files are removed for good.").Style(s.TextColor(tk.TextSecondary))
	})
}
