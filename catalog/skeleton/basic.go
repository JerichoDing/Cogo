package skeleton

import (
	"github.com/JerichoDing/cogo/pkg/display"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	ui.Row().Style(s.Gap(16), s.Width(480), s.Align(s.Start)).Children(func() {
		display.SkeletonAvatar(0, display.AvatarCircle, display.SkeletonFade)
		ui.Column().Style(s.Grow(1), s.Gap(8)).Children(func() {
			display.Skeleton(display.SkeletonProps{Width: 160, Height: 20})
			display.SkeletonText(display.SkeletonTextProps{Rows: 3})
		})
	})
}
