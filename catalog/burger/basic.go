package burger

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/nav"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var items = []display.ListItem{
	{Key: "chat", Label: "Chat", Icon: lucide.MessageSquare()},
	{Key: "discover", Label: "Discover", Icon: lucide.Compass()},
	{Key: "files", Label: "Files", Icon: lucide.Folder()},
	{Divider: true},
	{Key: "settings", Label: "Settings", Icon: lucide.Settings()},
}

func Basic() {
	tk := theme.SurfaceTokens()
	root := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0))

	open, fullscreen, active := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal("chat")
	root.Children(func() {

		ui.Row().Style(s.Height(64), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.Gap(8), s.NoShrink(true), s.BorderColor(tk.BorderSecondary), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Text("Cogo").Style(s.FontSize(16), s.FontWeight(700), s.Grow(1))
			ui.Dynamic(func() {
				nav.Burger(open, nav.BurgerProps{Items: items, Active: active.Get(), Fullscreen: fullscreen.Get(),
					OnSelect: active.Set,
					Footer: func() {
						action.Button("Sign in", action.ButtonProps{Variant: action.Primary}).Style(s.Grow(1))
					}})
			})
		})
		ui.Column().Style(s.Padding(24), s.Gap(12), s.Align(s.Start)).Children(func() {

			ui.Text(func() string { return "Page: " + active.Get() }).Style(s.TextColor(tk.TextSecondary))
			ui.DynamicOn(fullscreen.Get, func(full bool) {
				label := "Fullscreen menu"
				if full {
					label = "Drawer under the header"
				}
				action.Button(label, action.ButtonProps{}).OnClick(func() { fullscreen.Set(!full) })
			})
		})
	})
}
