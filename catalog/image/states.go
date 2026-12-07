package image

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func States() {
	tk := theme.SurfaceTokens()
	cell := func(label string, img func()) {
		ui.Column().Key(label).Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			img()

			ui.Text(label).Style(s.FontSize(12), s.TextColor(tk.TextSecondary))
		})
	}
	ui.Row().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
		cell("Contain", func() {
			display.Image(wave(), display.ImageProps{Size: 140, Contain: true, Variant: display.ImageOutlined})
		})
		cell("Actions", func() {
			display.Image(crest(), display.ImageProps{Size: 140, Actions: func() {
				ui.Row().Style(s.Padding(6)).Children(func() {
					action.ActionIcon(lucide.Download(), action.ActionIconProps{Size: theme.Small, Variant: action.ActionIconFilled, Title: "Download"})
				})
			}})
		})
		cell("Loading", func() { display.Image(nil, display.ImageProps{Size: 140, Loading: true}) })
		cell("Failed", func() { display.Image(nil, display.ImageProps{Size: 140, Failed: true}) })
	})
}
