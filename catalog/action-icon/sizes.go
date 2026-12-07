package actionicon

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Sizes() {
	ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		for _, size := range []theme.Size{theme.Small, theme.Middle, theme.Large} {
			action.ActionIcon(lucide.Bell(), action.ActionIconProps{Title: "Notifications", Size: size, Variant: action.ActionIconFilled})
		}
	})
}
