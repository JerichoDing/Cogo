package layoutdemo

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/layout"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var pages = []display.ListItem{
	{Key: "intro", Label: "Introduction", Icon: lucide.House()},
	{Key: "install", Label: "Installation", Icon: lucide.BookOpen()},
	{Key: "theme", Label: "Theming", Icon: lucide.Moon()},
	{Key: "faq", Label: "FAQ", Icon: lucide.CircleHelp()},
}

var sections = []string{"Overview", "Quick start", "Components", "Customizing", "Next steps"}

func Basic() {
	tk := theme.SurfaceTokens()
	root := ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0))

	active := ui.NewSignal("intro")
	root.Children(func() {
		layout.Layout(layout.LayoutProps{
			Header: func() {
				layout.Header(layout.HeaderProps{
					Logo: func() { ui.Text("Cogo").Style(style.FontSize(18), style.FontWeight(700)) },
					Nav: func() {
						ui.Row().Style(style.Gap(24)).Children(func() {
							ui.Text("Docs")

							ui.Text("Components").Style(style.TextColor(tk.TextSecondary))
						})
					},
					Actions: func() {
						action.ActionIcon(lucide.Search(), action.ActionIconProps{Title: "Search"})
					},
				})
			},
			Sidebar: func() {
				ui.Column().Style(style.Padding(12)).Children(func() {
					display.List(display.ListProps{Items: pages, ActiveKey: active.Get, OnSelect: active.Set})
				})
			},
			Toc: func() {
				ui.Column().Style(style.Padding(24, 16), style.Gap(10)).Children(func() {

					ui.Text("On this page").Style(style.FontSize(12), style.FontWeight(600), style.TextColor(tk.TextTertiary))
					for _, s := range sections {

						ui.Text(s).Key(s).Style(style.FontSize(13), style.TextColor(tk.TextSecondary))
					}
				})
			},
			TocWidth: 200,
			Footer: func() {

				ui.Row().Style(style.Padding(24), style.Justify(style.Center), style.BorderColor(tk.BorderSecondary), style.BorderWidth(1, 0, 0, 0)).Children(func() {

					ui.Text("Copyright © 2026 Cogo").Style(style.FontSize(12), style.TextColor(tk.TextTertiary))
				})
			},
		}, func() {
			ui.Column().Style(style.Padding(32, 40), style.Gap(16)).Children(func() {
				ui.Text(func() string { return "Page: " + active.Get() }).Style(style.FontSize(28), style.FontWeight(700))

				for i, s := range sections {
					ui.Column().Key(i).Style(style.Gap(8)).Children(func() {
						ui.Text(s).Style(style.FontSize(18), style.FontWeight(600))

						ui.Textf("The content scrolls under the header while the sidebar and the table of contents stay. Paragraph %d of the page.", i+1).
							Style(style.TextColor(tk.TextSecondary), style.LineHeight(1.7))

						ui.Box().Style(style.Height(140), style.Radius(12), style.Background(tk.FillQuaternary))
					})
				}
			})
		})
	})
}
