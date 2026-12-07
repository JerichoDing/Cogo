package icon

import (
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Spin() {
	ui.Row().Style(s.Gap(16)).Children(func() {
		display.Icon(lucide.LoaderCircle(), display.IconProps{Size: display.IconLarge, Spin: true})
		display.Icon(lucide.RefreshCw(), display.IconProps{Size: display.IconLarge, Spin: true})
	})
}
