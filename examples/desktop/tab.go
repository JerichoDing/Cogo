package main

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func tabItem(tk *theme.Tokens, r route, active, closable bool, activate, closeTab func()) {
	title := r.label()
	row := ui.Row().Style(s.Height(26), s.Basis(200), s.Grow(0), s.Shrink(1), s.MinWidth(40), s.MaxWidth(200), s.Overflow(s.Clip), s.Radius(tk.BorderRadius), s.Align(s.Center))
	hovered := ui.NewSignal(false)
	row.OnHover(hovered.Set)
	if active {
		c := ui.Current()
		theme.Light().Elevate(row.Style(s.MinWidth(150), s.Background(tk.BgElevated)), theme.BoxShadowTertiary)
		row.Style(s.When(func() bool { return c.Theme().Dark },
			s.Background(tk.FillSecondary),
			s.Shadow(s.BoxShadow{Spread: 1, Color: tk.BorderSecondary, Inset: true}),
		))
	} else {
		row.Style(s.Hover(s.Background(tk.FillQuaternary)))
	}
	showClose := func() bool { return closable && hovered.Get() }
	row.Children(func() {
		b := ui.ButtonBase().Role(ui.RoleTab).AccessSelected(active).Label(title).
			Style(s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch), s.Direction(s.Horizontal), s.Justify(s.Start), s.Align(s.Center), s.Gap(6), s.Padding(0, 6, 0, 8), s.Cursor(s.CursorPointer))
		b.Children(func() {
			ui.Icon(r.icon()).Style(s.FontSize(14), s.TextColor(tk.TextSecondary), s.NoShrink(true))
			text := ui.Text(title).Style(s.FontSize(tk.FontSizeSM), s.TextColor(tk.Text), s.SingleLine(true))
			if closable {
				text.Style(s.Margin(0, 17, 0, 0))
			}
		})
		b.OnClick(func() {
			activate()
		})
		if !closable {
			return
		}
		x := action.ActionIcon(lucide.X(), action.ActionIconProps{Size: theme.Small, Title: tr().TitleBarCloseTab(title)}).Style(s.Position(s.Absolute), s.Right(3), s.Top(3), s.Width(20), s.Height(20), s.Radius(5))
		x.Style(s.Opacity(func() float32 {
			if showClose() || x.FocusVisible() {
				return 1
			}
			return 0
		}))

		x.OnClick(func() {
			closeTab()
		})
	})
}
