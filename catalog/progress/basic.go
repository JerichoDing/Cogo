package progress

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/feedback"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	percent := ui.NewSignal(float32(40))
	ui.Column().Style(s.Gap(16), s.Width(360)).Children(func() {

		feedback.Progress(percent, feedback.ProgressProps{Label: "Uploading report.pdf", ShowInfo: true})
		feedback.Progress(percent, feedback.ProgressProps{Status: feedback.ProgressActive, ShowInfo: true, Label: "Indexing"})
		feedback.Progress(100, feedback.ProgressProps{Status: feedback.ProgressSuccess, ShowInfo: true, Label: "Done"})
		feedback.Progress(62, feedback.ProgressProps{Status: feedback.ProgressException, ShowInfo: true, Label: "Failed"})
		ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
			feedback.Progress(percent, feedback.ProgressProps{Type: feedback.ProgressCircle, Size: theme.Small})
			feedback.Progress(percent, feedback.ProgressProps{Type: feedback.ProgressCircle, ShowInfo: true})
			feedback.Progress(percent, feedback.ProgressProps{Type: feedback.ProgressCircle, Size: theme.Large, ShowInfo: true})
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			action.Button("−10", action.ButtonProps{}).OnClick(func() { percent.Set(max(percent.Peek()-10, 0)) })
			action.Button("+10", action.ButtonProps{}).OnClick(func() { percent.Set(min(percent.Peek()+10, 100)) })
		})
	})
}
