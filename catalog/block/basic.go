package block

import (
	"strconv"

	"github.com/JerichoDing/cogo/pkg/layout"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	clicks := ui.NewSignal(0)

	tk := theme.SurfaceTokens()
	card := func(title string, p layout.BlockProps) {

		b := layout.Block(p).Style(s.Width(160), s.Height(96), s.Padding(16), s.Gap(4))
		b.Children(func() {
			ui.Text(title).Style(s.FontWeight(500))

			ui.Text("Block surface").Style(s.FontSize(12), s.TextColor(tk.TextSecondary))
		})
		if p.Clickable {
			b.OnClick(func() { clicks.Set(clicks.Peek() + 1) })
		}
	}
	ui.Column().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Gap(16)).Children(func() {
			card("Filled", layout.BlockProps{})
			card("Outlined", layout.BlockProps{Variant: layout.BlockOutlined})
			card("Borderless", layout.BlockProps{Variant: layout.BlockBorderless})
		})
		ui.Row().Style(s.Gap(16)).Children(func() {
			card("Clickable", layout.BlockProps{Clickable: true})
			card("Outlined click", layout.BlockProps{Variant: layout.BlockOutlined, Clickable: true})
			card("Shadow", layout.BlockProps{Variant: layout.BlockOutlined, Shadow: true})
		})

		ui.Text(func() string { return "Clicks: " + strconv.Itoa(clicks.Get()) }).Style(s.TextColor(tk.TextSecondary))
	})
}
