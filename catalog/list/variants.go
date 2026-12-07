package list

import (
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Variants() {
	active := ui.NewSignal("general")
	items := []display.ListItem{
		{Key: "general", Label: "General", Icon: lucide.Settings()},
		{Key: "models", Label: "Models", Icon: lucide.Brain(), Extra: "12"},
		{Key: "storage", Label: "Storage", Icon: lucide.HardDrive(), Disabled: true},
		{Divider: true},
		{Key: "signout", Label: "Sign out", Icon: lucide.LogOut(), Danger: true},
	}
	ui.Row().Style(s.Gap(24), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Width(220)).Children(func() {
			display.List(display.ListProps{ActiveKey: active.Get, OnSelect: active.Set, Items: items, Variant: display.ListFilled})
		})
		ui.Column().Style(s.Width(220)).Children(func() {
			display.List(display.ListProps{ActiveKey: active.Get, OnSelect: active.Set, Items: items, Variant: display.ListOutlined, Compact: true})
		})
	})
}
