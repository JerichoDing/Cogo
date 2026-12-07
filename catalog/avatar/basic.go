package avatar

import (
	"github.com/JerichoDing/cogo/pkg/display"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	ui.Row().Style(s.Gap(12)).Children(func() {
		for _, name := range []string{"Ada Lovelace", "Grace Hopper", "Alan Turing", "Cogo", "Claude"} {
			display.Avatar(name, display.AvatarProps{})
		}
	})
}
