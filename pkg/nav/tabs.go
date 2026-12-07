package nav

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type TabsVariant int

const (
	TabsRounded TabsVariant = iota
	TabsSquare
	TabsPoint
)

type TabItem struct {
	// Label is the tab's text.
	Label string
	// Icon shows before the label.
	Icon *ui.SVG
	// Disabled dims the tab and keeps it from being chosen.
	Disabled bool
}

type TabsProps struct {
	// Items are the tabs, in order.
	Items []TabItem
	// Variant picks the look: Rounded slides a raised pill in a layout-colored track, Square
	// underlines the chosen tab in the primary color, Point puts a dot under it.
	Variant TabsVariant
	// Size sets the tab height (26, 32 or 36), padding and font size.
	Size theme.Size
	// Vertical stacks the tabs in a column beside the panel.
	Vertical bool
}

type tabsMatch struct{ selected *ui.Signal[int] }

var (
	tabSlide = 240 * time.Millisecond
)

// Tabs shows p.Items as tabs of selected by the index in the signal, with an indicator that slides to
// the tab chosen, and the chosen tab's panel below them, or beside them when Vertical. panel builds
// the content of tab i; nil shows the tabs alone.
func Tabs(selected *ui.Signal[int], p TabsProps, panel func(i int)) ui.Element {
	tk := theme.SurfaceTokens()
	height, padding, fontSize := float32(32), float32(12), float32(13)
	switch p.Size {
	case theme.Small:
		height, padding, fontSize = 26, 10, 12
	case theme.Large:
		height, padding, fontSize = 36, 16, 14
	}

	var root ui.Element
	if p.Vertical {
		root = ui.Row().Style(sty.AlignSelf(sty.Stretch), sty.Align(sty.Start))
	} else {
		root = ui.Column().Style(sty.AlignSelf(sty.Stretch))
	}

	slide := ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: tabSlide, Ease: motion.EaseOut}, Match: tabsMatch{selected}, Position: true, Size: true})
	root.Children(func() {
		tabs := ui.TabsBase(selected)
		list := tabs.List.Style(sty.Gap(2))
		if p.Vertical {
			list.Style(sty.Direction(sty.Vertical), sty.Align(sty.Stretch))
		} else {
			list.Style(sty.Direction(sty.Horizontal), sty.Align(sty.Center), sty.AlignSelf(sty.Start))
		}
		switch p.Variant {
		case TabsRounded:
			list.Style(sty.Padding(3), sty.Gap(4), sty.Radius(tk.BorderRadiusLG), sty.Background(tk.BgLayout))
			if p.Vertical {
				list.Style(sty.AlignSelf(sty.Stretch))
			}
		case TabsSquare:
			list.Style(sty.Gap(16))
			if p.Vertical {
				list.Style(sty.Shadow(sty.BoxShadow{Inset: true, X: -1, Y: 0, Color: tk.BorderSecondary}))
			} else {
				list.Style(sty.Shadow(sty.BoxShadow{Inset: true, X: 0, Y: -1, Color: tk.BorderSecondary}))
			}
		}
		list.Children(func() {
			for i, it := range p.Items {
				tab := tabs.Tab().Disabled(it.Disabled).Style(
					sty.Gap(6), sty.Align(sty.Center), sty.Justify(sty.Center), sty.FontSize(fontSize),
					sty.FontWeight(500), sty.NoShrink(true), pageTransition,
				)
				switch p.Variant {
				case TabsSquare:
					tab.Style(sty.Padding(8, 0))
				case TabsPoint:
					tab.Style(sty.Padding(8, padding, 14, padding), sty.Radius(tk.BorderRadius))
				default:
					tab.Style(sty.Height(height), sty.Padding(0, padding), sty.Radius(tk.BorderRadius))
				}
				tab.Style(
					sty.TextColor(tk.TextSecondary), sty.Cursor(sty.CursorPointer),
					sty.Checked(sty.TextColor(tk.Primary)), sty.Hover(sty.TextColor(tk.Text)),
					sty.Pressed(sty.Scale(0.98)),
					sty.Disabled(sty.TextColor(tk.TextDisabled), sty.Cursor(sty.CursorNotAllowed)),
				)
				tab.Children(func() {
					ui.Show(func() bool { return i == selected.Get() }, func() { tabIndicator(tk, p.Variant, p.Vertical, slide) })
					if it.Icon != nil {
						ui.Icon(it.Icon).Style(sty.FontSize(fontSize + 2))
					}
					ui.Text(it.Label).Style(sty.SingleLine(true))
				})
			}
		})

		if panel != nil {
			ui.Dynamic(func() {
				i := selected.Get()
				if i < 0 || i >= len(p.Items) {
					return
				}
				body := ui.Column().Style(sty.Grow(1), sty.MinWidth(0))
				if p.Vertical {
					body.Style(sty.Padding(0, 0, 0, 12))
				} else {
					body.Style(sty.Padding(12, 0, 0, 0))
				}
				body.Children(func() { panel(i) })
			})
		}
	})
	return root
}

func tabIndicator(tk *theme.Tokens, v TabsVariant, vertical bool, slide sty.Attr) {
	ind := ui.Box().Style(sty.Position(sty.Absolute), sty.ZIndex(-1)).PassThrough(true).Style(slide)
	switch v {
	case TabsSquare:
		ind.Style(sty.Background(tk.Primary))
		if vertical {
			ind.Style(sty.Top(0), sty.Bottom(0), sty.Right(0), sty.Width(2))
		} else {
			ind.Style(sty.Left(0), sty.Right(0), sty.Bottom(0), sty.Height(2))
		}
	case TabsPoint:
		ind.Style(
			sty.Width(5), sty.Height(5), sty.Radius(2.5), sty.Background(tk.Primary), sty.Bottom(6),
			sty.Left(sty.Percent(50)), sty.Margin(0, 0, 0, -2.5),
		)
	default:
		ind.Style(
			sty.Top(0), sty.Left(0), sty.Right(0), sty.Bottom(0), sty.Radius(tk.BorderRadius),
			sty.Background(tk.BgElevated),
		)
		tk.Elevate(ind, theme.BoxShadowTertiary)
	}
}
