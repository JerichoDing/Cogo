package home

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	ogHeadline    = [2]string{"Native components", "for Go apps"}
	ogDescription = [2]string{"Buttons, fields, menus and document views.", "One component library for desktop and WebAssembly."}
)

// OG renders the social preview and Banner renders the wider repository header.
func OG() { cover(1280, 640, 0) }

func Banner() { cover(1474, 602, 24) }

func cover(width, height, radius float32) {
	ui.Box().Style(s.Width(width), s.Height(height), s.Radius(radius), s.Background(s.Hex("#191919")), s.Overflow(s.Clip)).Children(func() {
		ui.Text("Cogo").Style(s.Position(s.Absolute), s.Left(64), s.Top(100), s.FontSize(34), s.FontWeight(600), s.TextColor(s.Hex("#FFFFFF")))
		ui.Column().Style(s.Position(s.Absolute), s.Left(64), s.Top(206)).Children(func() {
			for i, line := range ogHeadline {
				ui.Text(line).Key(i).Style(s.FontSize(72), s.FontWeight(700), s.LineHeight(1.12), s.TextColor(s.Hex("#FFFFFF")))
			}
		})
		ui.Column().Style(s.Position(s.Absolute), s.Left(64), s.Top(472)).Children(func() {
			for i, line := range ogDescription {
				ui.Text(line).Key(i).Style(s.FontSize(23), s.LineHeight(1.5), s.TextColor(s.Hex("#B8B7B2")))
			}
		})
	})
}
