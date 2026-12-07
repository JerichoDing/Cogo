package icon

import (
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Sizes() {
	ui.Row().Style(s.Gap(24), s.Align(s.Center)).Children(func() {
		for _, size := range []display.IconSize{display.IconSmall, display.IconMiddle, display.IconLarge} {
			ui.Row().Style(s.Gap(8)).Children(func() {
				display.Icon(lucide.Smile(), display.IconProps{Size: size})
				display.Icon(lucide.Settings(), display.IconProps{Size: size})
				display.Icon(lucide.Search(), display.IconProps{Size: size})
			})
		}
	})
	ui.Row().Style(s.Gap(6), s.FontSize(16)).Children(func() {
		display.Icon(lucide.Sparkles(), display.IconProps{})
		ui.Text("An icon without a size follows the text around it")
	})
}
