package copybutton

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Text("go get github.com/JerichoDing/cogo").Style(s.Font("monospace"), s.FontSize(13))
		action.CopyButton("go get github.com/JerichoDing/cogo", action.CopyButtonProps{})

		action.CopyButton("go get github.com/JerichoDing/cogo", action.CopyButtonProps{Variant: action.ActionIconFilled, Size: theme.Small})
	})
}
