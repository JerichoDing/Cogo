package header

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/layout"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func logo() {
	ui.Text("Cogo").Style(s.FontSize(18), s.FontWeight(700))
}

func actions() {
	action.ActionIcon(lucide.Search(), action.ActionIconProps{Title: "Search"})
	action.ActionIcon(lucide.Moon(), action.ActionIconProps{Title: "Theme"})
}

func Basic() {
	tk := theme.SurfaceTokens()
	ui.Column().Style(s.AlignSelf(s.Stretch), s.Gap(24)).Children(func() {
		layout.Header(layout.HeaderProps{
			Logo: func() { logo() },
			Nav: func() {
				ui.Row().Style(s.Gap(24)).Children(func() {
					for _, l := range []string{"Components", "Docs", "Changelog"} {

						ui.Text(l).Style(s.TextColor(tk.TextSecondary))
					}
				})
			},
			Actions: func() { actions() },
		})
		layout.Header(layout.HeaderProps{
			Mobile:  true,
			Nav:     func() { action.ActionIcon(lucide.Menu(), action.ActionIconProps{Title: "Menu"}) },
			Logo:    func() { ui.Row().Style(s.Grow(1), s.Justify(s.Center)).Children(func() { logo() }) },
			Actions: func() { actions() },
		})
	})
}
