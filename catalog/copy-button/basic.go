package copybutton

import (
	"github.com/egoist/mygo/ui"
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/theme"
)

func Basic(c *ui.Context) {
	ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "go get github.com/JerichoDing/cogo").Font("monospace").FontSize(13)
		action.CopyButton(c, "go get github.com/JerichoDing/cogo", action.CopyButtonProps{})
		action.CopyButton(c.Key("filled"), "go get github.com/JerichoDing/cogo", action.CopyButtonProps{Variant: action.ActionIconFilled, Size: theme.Small})
	})
}
