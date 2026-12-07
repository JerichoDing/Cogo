package image

import (
	"strconv"

	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Gallery() {
	downloads := ui.NewSignal(0)

	tk := theme.SurfaceTokens()
	pictures := []struct {
		src func() ui.ImageSource
		alt string
	}{{wave, "The Great Wave"}, {crest, "The crest"}, {fuji, "Mount Fuji"}}
	save := func(ui.ImageSource) { downloads.Set(downloads.Peek() + 1) }
	ui.Column().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		display.ImageGroup(func(g *display.ImageGallery) {
			for _, p := range pictures {
				display.Image(p.src(), display.ImageProps{Width: 160, Height: 120, Alt: p.alt, Gallery: g, OnDownload: save})
			}
		}).Style(s.Direction(s.Horizontal), s.Gap(12))

		ui.Text(func() string { return "Downloads asked for: " + strconv.Itoa(downloads.Get()) }).Style(s.FontSize(12), s.TextColor(tk.TextSecondary))
	})
}
