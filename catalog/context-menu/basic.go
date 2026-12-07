package contextmenu

import (
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/overlay"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var fileItems = []overlay.MenuItem{
	{Key: "open", Label: "Open", Icon: lucide.FolderOpen()},
	{Key: "rename", Label: "Rename", Icon: lucide.Pencil(), Hotkey: "f2"},
	{Key: "duplicate", Label: "Duplicate", Icon: lucide.Copy(), Hotkey: "mod+d"},
	{Divider: true},
	{Key: "delete", Label: "Delete", Icon: lucide.Trash(), Danger: true},
}

func Basic() {
	lastPick := ui.NewSignal("nothing yet")
	tk := theme.SurfaceTokens()
	ui.Column().Style(s.Gap(12), s.Align(s.Center)).Children(func() {

		area := ui.Column().Style(s.Width(360), s.Height(160), s.Radius(tk.BorderRadiusLG), s.BorderWidth(1), s.BorderColor(tk.Border), s.BorderStyle(s.Dashed), s.Justify(s.Center), s.Align(s.Center)).Focusable().Label("Right-click area")
		area.Children(func() {

			ui.Text("Right-click here").Style(s.TextColor(tk.TextSecondary))
		})
		overlay.ContextMenu(area, overlay.DropdownMenuProps{Items: fileItems, OnSelect: lastPick.Set})

		ui.Text(func() string { return "Last chosen: " + lastPick.Get() }).Style(s.TextColor(tk.TextSecondary))
	})
}
