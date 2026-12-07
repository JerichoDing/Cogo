package display

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ListVariant int

const (
	ListBorderless ListVariant = iota
	ListFilled
	ListOutlined
)

type ListItem struct {
	// Key identifies the item to OnSelect and Active.
	Key string
	// Label is the item's text, on one line; Description shows under it in small type.
	Label, Description string
	// Icon shows before the label; Avatar, if set, builds what shows there instead.
	Icon   *ui.SVG
	Avatar func()
	// Extra shows small text at the end of the row.
	Extra string
	// Actions builds buttons that show at the end of the row while the pointer is on it or the
	// focus is in it.
	Actions func()
	// ShowAction keeps the Actions shown.
	ShowAction bool
	// Danger colors the item with the error color.
	Danger bool
	// Disabled dims the item and keeps it from being clicked.
	Disabled bool
	// Divider makes the item a line between groups; its other fields are ignored.
	Divider bool
}

type ListProps struct {
	OnSelect func(string)
	// Items are the rows, in order.
	Items []ListItem
	// Active is the Key of the row shown as chosen.
	Active string
	// ActiveKey reads the current selection when it can change.
	ActiveKey func() string
	// Variant picks the container: Filled tints it and Outlined borders it, both padded by 4.
	Variant ListVariant
	// Compact narrows the rows' side padding from 12 to 8.
	Compact bool
	// Collapse turns the rows, from 0 to 1, into squares centered in RailWidth that show only
	// their icon or avatar, as a side nav collapsing to a rail: follow its progress for the rows
	// to slide along with its width.
	Collapse float32
	// CollapseProgress reads the current animation value for a collapsible rail.
	CollapseProgress func() float32
	// RailWidth is the width the collapsed rows center in: the list's own when zero.
	RailWidth float32
}

var listTransition = ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}, Colors: true}

// List shows rows of navigation or settings, each with an icon, a label, an optional description
// and extra text. OnSelect receives the clicked item’s key.
func List(p ListProps) ui.Element {
	tk := theme.SurfaceTokens()
	root := ui.Column().Style(s.Gap(2), s.AlignSelf(s.Stretch))
	switch p.Variant {
	case ListFilled:
		root.Style(s.Padding(4), s.Radius(tk.BorderRadiusLG), s.Background(func() s.Color { return theme.TokensOf().FillQuaternary }))
	case ListOutlined:
		root.Style(s.Padding(4), s.Radius(tk.BorderRadiusLG), s.BorderWidth(1), s.BorderColor(func() s.Color { return theme.TokensOf().BorderSecondary }))
	}

	root.Children(func() {
		for i, it := range p.Items {
			if it.Divider {
				ui.Box().Key(i).Style(s.Height(1), s.Margin(4, 0), s.AlignSelf(s.Stretch), s.Background(func() s.Color { return theme.TokensOf().BorderSecondary }))
				continue
			}

			listRow(tk, it, p, root)
		}
	})
	return root
}

func listRow(tk *theme.Tokens, it ListItem, p ListProps, root ui.Element) {
	cell := ui.Box().Style(s.AlignSelf(s.Stretch))
	cell.Children(func() {
		row := ui.ButtonBase().Label(it.Label).Disabled(it.Disabled).Style(s.Direction(s.Horizontal), s.Gap(12), s.Align(s.Center), s.Justify(s.Start), s.MinHeight(32), s.Padding(6, 12, 6, 12), s.Radius(tk.BorderRadius), s.FontSize(14), s.AlignSelf(s.Stretch), ui.Animate(&listTransition))
		pad := float32(12)
		if p.Compact {
			pad = 8

			row.Style(s.PaddingX(8))
		}
		active := func() bool {
			if p.ActiveKey != nil {
				return it.Key == p.ActiveKey()
			}
			return it.Key == p.Active
		}
		k := func() float32 {
			if p.CollapseProgress != nil {
				return min(max(p.CollapseProgress(), 0), 1)
			}
			return min(max(p.Collapse, 0), 1)
		}
		fg := func() s.Color {
			tk := theme.TokensOf()
			if it.Danger {
				return tk.Error
			}
			if !it.Disabled && active() {
				return tk.Text
			}
			return tk.TextSecondary
		}

		if it.Disabled {
			row.Style(s.Opacity(0.45), s.Cursor(s.CursorNotAllowed))
		} else {
			row.Style(s.Background(func() s.Color {
				if active() {
					return theme.TokensOf().FillSecondary
				}
				return s.Transparent
			}))

			row.Style(s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				if active() {
					return s.Hover(s.Background(tk.FillSecondary))
				}
				return s.Hover(s.Background(tk.FillTertiary), s.TextColor(tk.Text))
			}))

			row.Style(s.Cursor(s.CursorPointer))
		}

		row.Style(s.TextColor(fg))
		var lead ui.Element
		row.Children(func() {
			lead = ui.Row().Style(s.NoShrink(true)).Children(func() {
				switch {
				case it.Avatar != nil:
					it.Avatar()
				case it.Icon != nil:
					ui.Icon(it.Icon).Style(s.FontSize(16))
				}
			})
			text := ui.Column().Style(s.Gap(1), s.Grow(1), s.MinWidth(0), s.Overflow(s.Clip), s.Opacity(func() float32 { return 1 - k() }))
			text.Children(func() {
				ui.Text(it.Label).Style(s.SingleLine(true), s.FontWeight(func() s.Weight {
					if active() {
						return 500
					}
					return 400
				}))
				if it.Description != "" {
					ui.Text(it.Description).Style(s.SingleLine(true), s.FontSize(12), s.LineHeight(1.4), s.TextColor(func() s.Color { return theme.TokensOf().TextDescription }))
				}
			})
			if it.Extra != "" {
				ui.Text(it.Extra).Style(s.FontSize(12), s.TextColor(func() s.Color { return theme.TokensOf().TextDescription }), s.NoShrink(true), s.Opacity(func() float32 { return 1 - k() }))
			}
		})
		if p.Collapse > 0 || p.CollapseProgress != nil {
			railRow(row, lead, k, pad, p.RailWidth, root)
		}

		if p.OnSelect != nil {
			row.OnClick(func() { p.OnSelect(it.Key) })
		}
		if it.Actions != nil {
			hovered := ui.NewSignal(false)
			cell.OnHover(hovered.Set)
			ui.Show(func() bool { return it.ShowAction || hovered.Get() || cell.FocusWithin() }, func() {
				ui.Row().Style(s.Position(s.Absolute), s.Right(8), s.Top(0), s.Bottom(0), s.Gap(4), s.Align(s.Center)).Children(it.Actions)
			})
		}
	})
}

func railRow(row, lead ui.Element, progress func() float32, pad, rail float32, container ui.Element) {
	containerSize, rowSize, leadSize := container.Size(), row.Size(), lead.Size()
	row.Style(s.Dynamic(func() s.Attr {
		k := progress()
		if k <= 0 {
			return s.Of()
		}
		wide := containerSize.Get().Width
		sq, glyph := rowSize.Get().Height, leadSize.Get().Width
		// A newly mounted rail can already be fully collapsed before its first layout.
		// Start with the row's minimum and the icon's font size until measurement.
		if wide <= 0 {
			if k < 1 || rail <= 0 {
				return s.Of()
			}
			wide = rail
		}
		if sq <= 0 {
			sq = 32
		}
		if glyph <= 0 {
			glyph = 16
		}
		target := rail
		if target <= 0 {
			target = wide
		}
		lerp := func(a, b float32) float32 { return a + (b-a)*k }
		return s.Of(s.AlignSelf(s.Start), s.Width(lerp(wide, sq)), s.Gap(lerp(12, 0)), s.Margin(0, 0, 0, lerp(0, (target-sq)/2)), s.Padding(6, lerp(pad, 0), 6, lerp(pad, (sq-glyph)/2)))
	}))
}
