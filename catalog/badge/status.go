package badge

import (
	"github.com/JerichoDing/cogo/pkg/feedback"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Status() {
	ui.Column().Style(style.Gap(10)).Children(func() {
		for _, s := range []struct {
			status feedback.BadgeStatus
			text   string
		}{{feedback.BadgeSuccess, "Online"}, {feedback.BadgeProcessing, "Syncing"}, {feedback.BadgeWarning, "Degraded"}, {feedback.BadgeError, "Offline"}, {feedback.BadgeDefault, "Idle"}} {

			feedback.Badge(feedback.BadgeProps{Status: s.status, Text: s.text}, nil)
		}
	})
}
