package tabs

import (
	"github.com/egoist/mygo/ui"
	"github.com/JerichoDing/cogo/pkg/nav"
	"github.com/JerichoDing/cogo/pkg/theme"
)

var verticalTab int

func Vertical(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(420).Children(func() {
		nav.Tabs(c, &verticalTab, nav.TabsProps{Items: items[:3], Vertical: true}, func(i int) {
			ui.Text(c, panels[i]).TextColor(tk.TextSecondary)
		})
	})
}
