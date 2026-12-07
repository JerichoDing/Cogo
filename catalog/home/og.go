package home

import "github.com/egoist/mygo/ui"

var (
	ogHeadline    = [2]string{"Native components", "for Go apps"}
	ogDescription = [2]string{"Buttons, fields, menus and document views.", "One component library for desktop and WebAssembly."}
)

// OG renders the social preview and Banner renders the wider repository header.
func OG(c *ui.Context) { cover(c, 1280, 640, 0) }

func Banner(c *ui.Context) { cover(c, 1474, 602, 24) }

func cover(c *ui.Context, width, height, radius float32) {
	ui.Box(c).Size(width, height).Radius(radius).Background(ui.Hex("#191919")).Clip().Children(func() {
		ui.Text(c, "Cogo").Absolute().Left(64).Top(100).FontSize(34).FontWeight(600).TextColor(ui.Hex("#FFFFFF"))
		ui.Column(c).Absolute().Left(64).Top(206).Children(func() {
			for i, line := range ogHeadline {
				ui.Text(c.Key(i), line).FontSize(72).FontWeight(700).LineHeight(1.12).TextColor(ui.Hex("#FFFFFF"))
			}
		})
		ui.Column(c).Absolute().Left(64).Top(472).Children(func() {
			for i, line := range ogDescription {
				ui.Text(c.Key(i), line).FontSize(23).LineHeight(1.5).TextColor(ui.Hex("#B8B7B2"))
			}
		})
	})
}
