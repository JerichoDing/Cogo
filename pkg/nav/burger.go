package nav

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type BurgerProps struct {
	// Items are the menu's rows, as List's: Key, Label, Icon, Disabled and Divider.
	Items []display.ListItem
	// Active is the Key of the page shown, its row filled.
	Active string
	// OnSelect gets the Key of the row clicked; the menu closes after.
	OnSelect func(key string)
	// Fullscreen covers the whole window with a header of its own and large rows without
	// icons, as a mobile site's menu, instead of a drawer under the app's header.
	Fullscreen bool
	// HeaderHeight is the height of the app's header the drawer opens under, or of the
	// fullscreen menu's own: 64 DIPs when zero.
	HeaderHeight float32
	// Footer builds actions at the bottom of the fullscreen menu, as Sign in.
	Footer func()
	// Size and Variant style the toggle, as ActionIcon's.
	Size    theme.Size
	Variant action.ActionIconVariant
}

// Burger is a mobile header's menu button: it opens a drawer of rows from the top while opened
// is true and turns into a close button.
func Burger(opened *ui.Signal[bool], p BurgerProps) ui.Element {
	tk := theme.SurfaceTokens()
	header := p.HeaderHeight
	if header <= 0 {
		header = 64
	}
	toggle := ui.Box()
	toggle.Children(func() {
		ui.Dynamic(func() {
			icon, label := lucide.Menu(), l10n.Text("menuOpen")
			if opened.Get() {
				icon, label = lucide.X(), l10n.Text("menuClose")
			}
			action.ActionIcon(icon, action.ActionIconProps{Size: p.Size, Variant: p.Variant}).Label(label).OnClick(func() { opened.Set(!opened.Peek()) })
		})
	})
	burgerPanel(tk, opened, header, p)
	return toggle
}

func burgerRow(tk *theme.Tokens, it display.ListItem, current, large bool) ui.Element {
	b := ui.ButtonBase().Label(it.Label).Style(
		sty.Direction(sty.Horizontal), sty.Align(sty.Center), sty.Justify(sty.Start),
		sty.AlignSelf(sty.Stretch), sty.Cursor(sty.CursorPointer),
	).Disabled(it.Disabled)
	if it.Disabled {
		b.Style(ui.LiveOpacity(0.5), sty.Cursor(sty.CursorNotAllowed))
	}

	if !it.Disabled && !current {
		b.Style(sty.Hover(sty.TextColor(tk.Text), sty.Background(tk.FillTertiary)))
	}
	if large {
		fg := tk.TextQuaternary
		if current {
			fg = tk.Text
		}

		b.Style(
			sty.MinHeight(48), sty.Padding(0, 8), sty.Radius(12), sty.FontSize(32), sty.FontWeight(600),
			sty.LineHeight(1.15), sty.TextColor(fg),
		)

		return b.Children(func() { ui.Text(it.Label) })
	}

	b.Style(sty.Height(52), sty.Gap(14), sty.Padding(0, 16), sty.Radius(999), sty.FontSize(17), sty.TextColor(tk.Text))
	switch {
	case current:
		b.Style(sty.Background(tk.Text), sty.TextColor(tk.BgContainer), sty.FontWeight(600))
	}
	return b.Children(func() {
		if it.Icon != nil {
			ui.Icon(it.Icon).Style(sty.FontSize(20))
		}
		ui.Text(it.Label).Style(sty.SingleLine(true))
	})
}

func burgerPanel(tk *theme.Tokens, opened *ui.Signal[bool], header float32, p BurgerProps) {
	top := header
	if p.Fullscreen {
		top = 0
	}
	ui.Show(opened.Get, func() {
		ui.Overlay(func() {
			panel := ui.Column().Style(
				sty.Position(sty.Absolute), sty.Left(0), sty.Right(0), sty.Top(top), sty.Bottom(0),
				sty.Background(tk.BgContainer), sty.TextColor(tk.Text), motion.Drawer(motion.Top),
			)
			panel.OverlayShortcut(0, ui.KeyEscape, func() { opened.Set(false) })
			if !p.Fullscreen {
				panel.Style(sty.Padding(8, 12))
			}
			panel.Children(func() { burgerContent(tk, opened, header, p) })
		})
	})
}
func burgerContent(tk *theme.Tokens, opened *ui.Signal[bool], header float32, p BurgerProps) {
	if p.Fullscreen {
		ui.Row().Style(
			sty.Height(header), sty.Padding(0, 12, 0, 12), sty.Align(sty.Center), sty.Justify(sty.End),
			sty.NoShrink(true),
		).Children(func() {
			action.ActionIcon(lucide.X(), action.ActionIconProps{Size: p.Size}).Label(l10n.Text("menuClose")).OnClick(func() { opened.Set(false) })
		})
	}
	for _, it := range p.Items {
		if it.Divider {
			if !p.Fullscreen {
				ui.Box().Style(sty.Height(1), sty.Margin(4, 16), sty.AlignSelf(sty.Stretch), sty.Background(tk.Split))
			}
			continue
		}

		burgerRow(tk, it, it.Key == p.Active, p.Fullscreen).OnClick(func() {
			if p.OnSelect != nil {
				p.OnSelect(it.Key)
			}
			opened.Set(false)
		})
	}
	if p.Fullscreen && p.Footer != nil {
		ui.Spacer()
		ui.Row().Style(sty.Padding(20), sty.Gap(8)).Children(p.Footer)
	}
}
