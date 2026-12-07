package image

import (
	"github.com/JerichoDing/cogo/pkg/display"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	ui.Row().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
		display.Image(wave(), display.ImageProps{Width: 360, Height: 240, Alt: "The Great Wave off Kanagawa"})
		display.Image(crest(), display.ImageProps{Size: 240, Alt: "The wave's crest"})
	})
}
