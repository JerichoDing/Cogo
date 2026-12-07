package avatar

import (
	"github.com/JerichoDing/cogo/pkg/display"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Fallback() {
	ui.Row().Style(s.Gap(12)).Children(func() {
		display.Avatar("Cogo", display.AvatarProps{Fallback: display.AvatarText})
		display.Avatar("AI", display.AvatarProps{Fallback: display.AvatarText, Background: s.Hex("#7858f9")})
		display.Avatar("🤯", display.AvatarProps{})
		display.Avatar("🦊", display.AvatarProps{Background: s.Hex("#fde68a")})
		display.Avatar("Cogo", display.AvatarProps{Fallback: display.AvatarText, Shape: display.AvatarCircle})
	})
}
