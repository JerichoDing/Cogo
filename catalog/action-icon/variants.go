package actionicon

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Variants() {
	ui.Row().Style(s.Gap(12)).Children(func() {
		action.ActionIcon(lucide.Settings(), action.ActionIconProps{Title: "Borderless"})
		action.ActionIcon(lucide.Settings(), action.ActionIconProps{Title: "Filled", Variant: action.ActionIconFilled})
		action.ActionIcon(lucide.Settings(), action.ActionIconProps{Title: "Outlined", Variant: action.ActionIconOutlined})
	})
}
