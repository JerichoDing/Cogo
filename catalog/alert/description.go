package alert

import (
	"github.com/JerichoDing/cogo/pkg/feedback"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Description() {
	dismissed := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12), s.Width(480)).Children(func() {
		feedback.Alert("Scheduled maintenance", feedback.AlertProps{
			Type:        feedback.Warning,
			Description: "The service is read only on Sunday from 02:00 to 03:00 UTC while the database moves to a new region.",
			Closed:      dismissed,
		})

		ui.Show(dismissed, func() {
			ui.Text("Dismissed. Reload the demo to see it again.")
		})
	})
}
