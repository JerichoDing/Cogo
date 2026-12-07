package dropdownmenu

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/overlay"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var fileItems = []overlay.MenuItem{
	{Key: "rename", Label: "Rename", Icon: lucide.Pencil(), Hotkey: "f2"},
	{Key: "duplicate", Label: "Duplicate", Icon: lucide.Copy(), Hotkey: "mod+d"},
	{Key: "share", Label: "Share", Icon: lucide.Share2(), Disabled: true},
	{Divider: true},
	{Key: "archive", Label: "Archive", Icon: lucide.Archive()},
	{Key: "delete", Label: "Delete", Icon: lucide.Trash(), Danger: true},
}

func Basic() {
	lastPick := ui.NewSignal("nothing yet")
	tk := theme.SurfaceTokens()
	ui.Column().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		overlay.DropdownMenu(ui.NewSignal(false), overlay.DropdownMenuProps{OnSelect: lastPick.Set, Items: fileItems}, func(t ui.Element) {
			action.StyleButton(t, "Actions", action.ButtonProps{}).Children(func() {

				ui.Icon(lucide.ChevronDown()).Style(s.FontSize(14), s.TextColor(tk.TextTertiary))
			})
		})

		ui.Text(func() string { return "Last chosen: " + lastPick.Get() }).Style(s.TextColor(tk.TextSecondary))
	})
}
