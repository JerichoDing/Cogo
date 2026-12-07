package overlay

import (
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type PopoverProps struct {
	// Placement is the side of the anchor the panel shows on, centered along it.
	Placement Placement
}

// Popover shows content beside anchor whenever open is true.
func Popover(anchor ui.Element, open *ui.Signal[bool], p PopoverProps, content func()) {
	anchor.OnClick(func() { open.Set(!open.Peek()) })
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		tk := theme.SurfaceTokens()
		panel.Style(sty.Padding(12), sty.Radius(tk.BorderRadius), sty.MinWidth(120),
			sty.Background(tk.BgElevated), sty.TextColor(tk.Text), sty.FontSize(tk.FontSize), motion.Popup())
		tk.Elevate(panel, theme.BoxShadowSecondary)
		panel.Children(content)
	}, p.Placement.at(6))
}
