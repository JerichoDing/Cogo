package sidenav

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/layout"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var tabs = []struct {
	key, title string
	icon       func() *ui.SVG
}{
	{"chat", "Chat", lucide.MessageSquare},
	{"discover", "Discover", lucide.Compass},
	{"files", "Files", lucide.Folder},
}

func Basic() {
	tk := theme.SurfaceTokens()

	root := ui.Row().Style(s.AlignSelf(s.Stretch), s.Height(640), s.Radius(12), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(tk.BorderSecondary))

	active := ui.NewSignal("chat")
	root.Children(func() {
		layout.SideNav(layout.SideNavProps{
			Avatar: func() { display.Avatar("🤯", display.AvatarProps{Size: 40, Shape: display.AvatarCircle}) },
			TopActions: func() {
				for _, t := range tabs {

					b := action.ActionIcon(t.icon(), action.ActionIconProps{Title: t.title, Size: theme.Large})
					b.Style(s.Checked(s.Background(tk.BgTextActive), s.TextColor(tk.Text))).Selected(func() bool { return active.Get() == t.key }).OnClick(func() { active.Set(t.key) })
				}
			},
			BottomActions: func() {
				action.ActionIcon(lucide.CircleHelp(), action.ActionIconProps{Title: "Help"})
				action.ActionIcon(lucide.Settings(), action.ActionIconProps{Title: "Settings"})
			},
		})
		ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {

			ui.Text(func() string { return "Tab: " + active.Get() }).Style(s.TextColor(tk.TextSecondary))
		})
	})
}
