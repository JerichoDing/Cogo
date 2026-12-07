package popover

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/overlay"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Placement() {
	sides := []struct {
		label     string
		placement overlay.Placement
	}{{"Top", overlay.Top}, {"Bottom", overlay.Bottom}, {"Left", overlay.Left}, {"Right", overlay.Right}}
	ui.Row().Style(style.Gap(12)).Children(func() {
		for _, s := range sides {

			b := action.Button(s.label, action.ButtonProps{})
			overlay.Popover(b, ui.NewSignal(false), overlay.PopoverProps{Placement: s.placement}, func() {
				ui.Text("Opens on the " + s.label)
			})
		}
	})
}
