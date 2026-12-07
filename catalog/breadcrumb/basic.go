package breadcrumb

import (
	"github.com/JerichoDing/cogo/pkg/nav"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	visited := ui.NewSignal("nothing yet")

	tk := theme.SurfaceTokens()
	visit := func(page string) func() { return func() { visited.Set(page) } }
	ui.Column().Style(s.Gap(16), s.Align(s.Center)).Children(func() {

		nav.Breadcrumb(nav.BreadcrumbProps{Items: []nav.BreadcrumbItem{
			{Title: "Home", OnClick: visit("Home")},
			{Title: "Agents", OnClick: visit("Agents")},
			{Title: "Translator"},
		}})
		nav.Breadcrumb(nav.BreadcrumbProps{Separator: "/", Items: []nav.BreadcrumbItem{
			{Title: "Workspace", OnClick: visit("Workspace")},
			{Title: "Files", OnClick: visit("Files")},
			{Title: "Reports"},
			{Title: "2026"},
		}})

		ui.Text(func() string { return "Last visited: " + visited.Get() }).Style(s.TextColor(tk.TextSecondary))
	})
}
