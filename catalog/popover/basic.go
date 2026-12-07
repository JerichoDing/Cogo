package popover

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/overlay"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	shareOpen := ui.NewSignal(false)
	tk := theme.SurfaceTokens()
	share := action.Button("Share", action.ButtonProps{})
	overlay.Popover(share, shareOpen, overlay.PopoverProps{Placement: overlay.Bottom}, func() {
		ui.Column().Style(s.Gap(8), s.Width(240)).Children(func() {
			ui.Text("Share this page").Style(s.FontWeight(600))

			ui.Text("Anyone with the link can view it.").Style(s.TextColor(tk.TextSecondary))
			action.Button("Copy link", action.ButtonProps{Variant: action.Primary, Size: theme.Small}).Style(s.AlignSelf(s.End)).OnClick(func() { shareOpen.Set(false) })
		})
	})
}
