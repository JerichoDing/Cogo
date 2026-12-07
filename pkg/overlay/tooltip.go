package overlay

import (
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type TooltipProps struct {
	// Placement is the side of the anchor the tip shows on.
	Placement Placement
	// Hotkey shows a key combination after the text, written as display.Hotkey takes it, as "mod+k".
	Hotkey string
}

// Tooltip adds a description and a keyboard- and pointer-accessible hint.
func Tooltip(anchor ui.Element, text string, p TooltipProps) {
	if text == "" {
		return
	}
	look := func(tip ui.Element) {
		tk := theme.SurfaceTokens()
		tip.Style(sty.Direction(sty.Horizontal), sty.Align(sty.Center), sty.Gap(6), sty.MaxWidth(320),
			sty.Padding(4, 8), sty.Radius(tk.BorderRadiusSM), sty.Background(tk.BgElevated),
			sty.TextColor(tk.TextLabel), sty.FontSize(tk.FontSizeSM), motion.Tooltip(p.Placement.side()))
		tk.Elevate(tip, theme.BoxShadowTertiary)
		ui.Text(text)
		if p.Hotkey != "" {
			display.Hotkey(p.Hotkey, display.HotkeyProps{Compact: true})
		}
	}
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		if p.Placement == Top {
			look(tip)
			return
		}
		// MyGo manages hover delay, focus and dismissal. Its built-in placement
		// is above the anchor, so place the visible tip on the requested side.
		tip.Hidden(true)
		ui.Box()
		ui.AttachTo(anchor, p.Placement.at(6), func(panel ui.Element) { panel.PassThrough(true).Role(ui.RoleTooltip); look(panel) })
	})
}
