package layout

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/gesture"
	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SideNavState tells a DraggableSideNav's content how the nav shows.
type SideNavState struct {
	// Expanded is whether to build the expanded content: true from the moment the nav starts
	// expanding, and while it collapses until Collapse reaches 1.
	Expanded bool
	// Collapse goes from 0, expanded, to 1, collapsed, along with the width, as a drag moves it
	// too: give it to List's CollapseProgress for the rows to slide into the rail.
	Collapse func() float32
	// RailWidth is the content's width when collapsed.
	RailWidth float32
}

type DraggableSideNavProps struct {
	// Header and Footer build the rows above and under the body.
	Header, Footer func(nav SideNavState)
	// Right puts the nav at the right edge, resizing from its left.
	Right bool
	// MinWidth is the collapsed width and the least a drag leaves: 64 DIPs when zero.
	MinWidth float32
	// MaxWidth bounds the width a drag gives it; zero sets no bound.
	MaxWidth float32
	// NoExpand keeps the nav from collapsing: no handle, and a drag only resizes it.
	NoExpand bool
	// NoResize leaves out the seam that resizes it.
	NoResize bool
	// NoBorder leaves out the line along its inner edge.
	NoBorder bool
	// NoHandle leaves out the tab on the inner edge that collapses and expands it.
	NoHandle bool
	// ShowHandleWhenCollapsed keeps the tab shown while collapsed, not only on hover.
	ShowHandleWhenCollapsed bool
	// HighlightHandle lights the resize seam in the primary color on hover.
	HighlightHandle bool
	// Background fills the nav: the layout background when zero.
	Background sty.Color
}

type sideNavDrag struct {
	pressing bool
	raw      float32
}

const (
	sideNavCollapsed = 64
	sideNavExpanded  = 280
)

var (
	sideNavResize = ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}
)

// DraggableSideNav is an app's side navigation, width.Get() DIPs wide (280 when zero) while expanded.Get() is
// true and MinWidth wide while not. The tab on its inner edge toggles it; dragging that edge
// resizes it, and leaving it under a third of the way from MinWidth to width.Get() collapses it. body
// builds the content, told how the nav shows: on collapse the expanded content stays until the
// width is down, kept at its width and clipped.
func DraggableSideNav(width *ui.Signal[float32], expanded *ui.Signal[bool], p DraggableSideNavProps, body func(nav SideNavState)) ui.Element {
	tk := theme.SurfaceTokens()
	ui.Watch(width.Get, func(w, _ float32) {
		if w <= 0 {
			width.Set(sideNavExpanded)
		}
	})
	minW := p.MinWidth
	if minW <= 0 {
		minW = sideNavCollapsed
	}
	bg := p.Background
	if bg == (sty.Color{}) {
		bg = tk.BgLayout
	}

	root := ui.Box().Style(sty.NoShrink(true), sty.AlignSelf(sty.Stretch), sty.ZIndex(1))

	drag := sideNavDrag{}
	dragging := ui.NewSignal(false)
	dragWidth := ui.NewSignal(float32(0))
	hover := ui.NewSignal(false)
	root.OnHover(hover.Set)
	border := float32(0)
	if !p.NoBorder {
		border = 1
	}
	target := func() float32 {
		if expanded.Get() {
			return width.Get()
		}
		return minW
	}
	animated := ui.AnimateTo(target, sideNavResize)
	current := func() float32 {
		if dragging.Get() {
			return dragWidth.Get()
		}
		return animated.Get()
	}
	root.Style(sty.Width(current))
	root.Children(func() {
		frame := ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Overflow(sty.Clip), sty.Background(bg))
		if !p.NoBorder {
			if p.Right {
				frame.Style(sty.BorderWidth(0, 0, 0, 1))
			} else {
				frame.Style(sty.BorderWidth(0, 1, 0, 0))
			}

			frame.Style(sty.BorderColor(tk.BorderSecondary))
		}
		frame.Children(func() {
			// The content keeps the width of the state it shows while the nav animates, clipped
			// rather than squeezed, so its rows neither wrap nor ellipsize on the way.
			content := ui.Column().Style(sty.AlignSelf(sty.Stretch))
			shown := func() bool { return expanded.Get() || (!dragging.Get() && current() > minW) }
			contentW := func() float32 {
				if dragging.Get() {
					return current() - border
				}
				if shown() {
					return width.Get() - border
				}
				return minW - border
			}
			content.Style(sty.Width(contentW))
			if p.Right {
				content.Style(sty.MarginLeft(func() float32 { return min(0, current()-border-contentW()) }))
			}
			collapse := func() float32 { return clamp(1-(current()-minW)/max(width.Get()-minW, 1), 0, 1) }
			build := func(wide bool) {
				nav := SideNavState{Expanded: wide, RailWidth: minW - border, Collapse: collapse}
				if p.Header != nil {
					ui.Column().Style(sty.NoShrink(true)).Children(func() { p.Header(nav) })
				}
				ui.ScrollView().Style(sty.Grow(1), sty.Basis(0)).Children(func() { body(nav) })
				if p.Footer != nil {
					ui.Column().Style(sty.NoShrink(true)).Children(func() { p.Footer(nav) })
				}
			}
			content.Children(func() { ui.Show(shown, func() { build(true) }, func() { build(false) }) })
		})
		if !p.NoResize {
			seam := sideNavSeam(tk, p)
			gesture.OnDrag(seam, func(dx, dy float32, held bool) {
				if p.Right {
					dx = -dx
				}
				w, on := width.Peek(), expanded.Peek()
				resizeSideNav(dx, held, &w, &on, &drag, minW, p)

				dragWidth.Set(clampSideNav(drag.raw, minW, p.MaxWidth))
				dragging.Set(held)
				width.Set(w)
				expanded.Set(on)
			})
		}
		if !p.NoHandle && !p.NoExpand {
			sideNavHandle(tk, hover, expanded, bg, p)
		}
	})

	return root
}

func clampSideNav(v, minW, maxW float32) float32 {
	v = max(v, minW)
	if maxW > 0 {
		v = min(v, maxW)
	}
	return v
}

func resizeSideNav(dx float32, held bool, width *float32, expanded *bool, d *sideNavDrag, minW float32, p DraggableSideNavProps) {
	if held && !d.pressing {
		d.pressing, d.raw = true, minW
		if *expanded {
			d.raw = *width
		}
	}
	if held {
		d.raw += dx
		return
	}
	if !d.pressing {
		return
	}
	d.pressing = false
	w := clampSideNav(d.raw, minW, p.MaxWidth)
	if p.NoExpand {
		*width = w
		return
	}
	threshold := minW + (*width-minW)/3
	switch {
	case d.raw <= minW || d.raw < threshold:
		*expanded = false
	default:
		*expanded, *width = true, w
	}
}

func sideNavSeam(tk *theme.Tokens, p DraggableSideNavProps) ui.Element {
	seam := ui.ButtonBase().Style(
		sty.Position(sty.Absolute), sty.Top(0), sty.Bottom(0), sty.Width(8),
		sty.Cursor(sty.CursorResizeColumn),
	).Role(ui.RoleSeparator).
		Label(l10n.Text("sideNavResize"))
	if p.Right {
		seam.Style(sty.Left(-4))
	} else {
		seam.Style(sty.Right(-4))
	}

	if p.HighlightHandle {
		over := ui.NewSignal(false)
		seam.OnHover(over.Set)
		seam.Children(func() {
			ui.Box().PassThrough(true).Style(
				sty.Position(sty.Absolute), sty.Top(0), sty.Bottom(0), sty.Left(3), sty.Width(2),
				sty.When(over, sty.Background(tk.Primary)),
			)
		})
	}
	return seam
}

func sideNavHandle(tk *theme.Tokens, hover *ui.Signal[bool], expanded *ui.Signal[bool], bg sty.Color, p DraggableSideNavProps) {
	collapseLabel, expandLabel := l10n.Text("sideNavCollapse"), l10n.Text("sideNavExpand")
	label := func() string {
		if expanded.Get() {
			return collapseLabel
		}
		return expandLabel
	}
	icon := lucide.ChevronLeft()
	if p.Right {
		icon = lucide.ChevronRight()
	}
	b := ui.ButtonBase().Label(label).Style(
		sty.Position(sty.Absolute), sty.Top(sty.Percent(50)), sty.Background(bg),
		sty.BorderColor(tk.Border), sty.Cursor(sty.CursorPointer), sty.ZIndex(50),
		sty.TranslatePercent(0, -50), sty.Width(16), sty.Height(54),
	)

	if p.Right {
		b.Style(sty.Left(-15), sty.Radius(8, 0, 0, 8), sty.BorderWidth(1, 0, 1, 1))
	} else {
		b.Style(sty.Right(-15), sty.Radius(0, 8, 8, 0), sty.BorderWidth(1, 1, 1, 0))
	}
	b.Style(
		sty.Opacity(0),
		sty.When(func() bool { return hover.Get() || (!expanded.Get() && p.ShowHandleWhenCollapsed) }, sty.Opacity(1)),
		sty.Hover(sty.Opacity(1)), sty.FocusVisible(sty.Opacity(1)), sty.TextColor(tk.TextTertiary),
		sty.Hover(sty.TextColor(tk.TextSecondary)), sty.Pressed(sty.Scale(.95)),
	)
	b.Children(func() {
		ui.Icon(icon).Style(sty.FontSize(16), sty.Rotate(func() float32 {
			if expanded.Get() {
				return 0
			}
			return 180
		}))
	})
	b.OnClick(func() { expanded.Set(!expanded.Peek()) })
}
