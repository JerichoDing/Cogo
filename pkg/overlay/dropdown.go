package overlay

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type MenuItem struct {
	// Key identifies the item passed to OnSelect.
	Key string
	// Label is the item's text.
	Label string
	// Icon shows before the label.
	Icon *ui.SVG
	// Hotkey shows a key combination in a key cap at the end of the row, written as display.Hotkey
	// takes it, as "mod+d"; it does not bind the keys.
	Hotkey string
	// Extra shows text at the end of the row, after the label.
	Extra string
	// Danger colors the item with the error color.
	Danger bool
	// Disabled dims the item and keeps it from being chosen.
	Disabled bool
	// Divider makes the item a line between groups; its other fields are ignored.
	Divider bool
}

type DropdownMenuProps struct {
	// Items are the menu's rows, in order.
	Items []MenuItem
	// OnSelect receives the chosen item’s key.
	OnSelect func(key string)
}

// DropdownMenu presents selectable rows beneath a trigger.
func DropdownMenu(open *ui.Signal[bool], p DropdownMenuProps, trigger func(ui.Element)) {
	m := ui.MenuBase(open)
	trigger(m.Trigger)
	menuPopup(m, p, ui.Placement{Side: ui.SideBottom, Align: sty.Start, Offset: 6})
}

// ContextMenu opens beside a pointer press or from the focused target's menu key.
func ContextMenu(target ui.Element, p DropdownMenuProps) {
	m := ui.ContextMenuBase(target, ui.NewSignal(false))
	menuPopup(m, p)
}

func menuPopup(m *ui.MenuParts, p DropdownMenuProps, place ...ui.Placement) {
	m.Popup(func(panel ui.Element) {
		tk := theme.SurfaceTokens()
		panel.Style(
			sty.Padding(4), sty.Radius(tk.BorderRadius), sty.MinWidth(220), sty.Background(tk.BgElevated),
			motion.Popup(),
		)
		tk.Elevate(panel, theme.BoxShadowSecondary)
		panel.Children(func() {
			for _, it := range p.Items {
				if it.Divider {
					m.Separator().Style(sty.Height(1), sty.Margin(4, 0), sty.AlignSelf(sty.Stretch), sty.Background(tk.Border))
					continue
				}
				menuItem(tk, m, it).OnClick(func() {
					if p.OnSelect != nil {
						p.OnSelect(it.Key)
					}
				})
			}
		})
	}, place...)
}

func menuItem(tk *theme.Tokens, m *ui.MenuParts, it MenuItem) ui.Element {
	fg, icon, highlight := tk.Text, tk.TextSecondary, tk.FillTertiary
	if it.Danger {
		fg, icon, highlight = tk.Error, tk.Error, tk.ErrorBg
	}
	if it.Disabled {
		fg, icon = tk.TextDisabled, tk.TextDisabled
	}
	item := m.Item().Disabled(it.Disabled).Style(sty.Padding(6, 12), sty.MinHeight(32), sty.Radius(tk.BorderRadiusSM), sty.AlignSelf(sty.Stretch),
		sty.FontSize(14), sty.TextColor(fg), sty.Focused(sty.Background(highlight)), sty.Pressed(sty.Background(tk.FillSecondary)),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}}))
	return item.Children(func() {
		ui.Row().Style(sty.Grow(1)).Children(func() {
			if it.Icon != nil {
				ui.Icon(it.Icon).Style(sty.FontSize(14), sty.TextColor(icon), sty.Margin(0, 12, 0, 0))
			}
			ui.Text(it.Label).Style(sty.Grow(1), sty.SingleLine(true))
			if it.Extra != "" {
				ui.Text(it.Extra).Style(
					sty.Font("monospace"), sty.FontSize(12), sty.TextColor(tk.TextTertiary),
					sty.Padding(0, 0, 0, 16), sty.SingleLine(true),
				)
			}
			if it.Hotkey != "" {
				display.Hotkey(it.Hotkey, display.HotkeyProps{Compact: true}).Style(sty.Margin(-2, -7, -2, 16))
			}
		})
	})
}
