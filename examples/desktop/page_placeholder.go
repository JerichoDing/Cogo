package main

import (
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func placeholderPage(title, empty, hint string, icon *ui.SVG) {
	tk := theme.TokensOf()
	ui.Column().Style(s.Padding(24, 32), s.Gap(48)).Children(func() {
		ui.Text(title).Style(s.FontSize(tk.FontSizeHeading3), s.FontWeight(600))
		ui.Column().Style(s.Align(s.Center), s.Padding(64, 0, 64, 0)).Children(func() {
			display.Empty(display.EmptyProps{Icon: icon, Title: empty, Description: hint})
		})
	})
}
