package actionicon

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	pinned := ui.NewSignal(false)
	ui.Row().Style(s.Gap(4)).Children(func() {
		action.ActionIcon(lucide.Copy(), action.ActionIconProps{Title: "Copy"})
		action.ActionIcon(lucide.Share2(), action.ActionIconProps{Title: "Share"})
		ui.DynamicOn(pinned.Get, func(on bool) {
			action.ActionIcon(lucide.Pin(), action.ActionIconProps{Title: "Pin", Active: on}).OnClick(func() { pinned.Set(!on) })
		})
		action.ActionIcon(lucide.Trash(), action.ActionIconProps{Title: "Delete", Danger: true})
	})
}
