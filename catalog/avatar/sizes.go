package avatar

import (
	"github.com/JerichoDing/cogo/pkg/display"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Sizes() {
	ui.Column().Style(s.Gap(16)).Children(func() {
		for _, shape := range []display.AvatarShape{display.AvatarSquare, display.AvatarCircle} {
			ui.Row().Key(shape).Style(s.Gap(12), s.Align(s.End)).Children(func() {
				for _, size := range []float32{20, 28, 36, 48, 64} {
					display.Avatar("Grace Hopper", display.AvatarProps{Size: size, Shape: shape})
				}
			})
		}
	})
}
