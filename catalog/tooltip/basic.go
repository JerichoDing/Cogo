package tooltip

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/overlay"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	ui.Row().Style(s.Gap(12)).Children(func() {
		save := action.Button("Save", action.ButtonProps{Variant: action.Primary})
		overlay.Tooltip(save, "Save the draft", overlay.TooltipProps{Hotkey: "mod+s"})
		share := action.Button("Share", action.ButtonProps{})
		overlay.Tooltip(share, "Anyone with the link can view this page", overlay.TooltipProps{})
	})
}
