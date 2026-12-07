package feedback

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/gesture"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type FloatingPanelPlacement int

const (
	FloatingBottomRight FloatingPanelPlacement = iota
	FloatingBottomLeft
	FloatingTopRight
	FloatingTopLeft
)

type FloatingPanelProps struct {
	// Title shows in the header and names the panel.
	Title string
	// Actions builds buttons in the header before the close button, 4 DIPs apart.
	Actions func()
	// Footer builds a row under the content, over a line.
	Footer func()
	// Placement is the corner of the window the panel sits in.
	Placement FloatingPanelPlacement
	// Offset is how far in from the corner it sits: 8 DIPs when zero.
	Offset float32
	// Width is the panel's width, at most the window's less 32: 640 DIPs when zero.
	Width float32
	// Height is the panel's height: as tall as its content when zero, at most the window's less 32.
	Height float32
	// MinWidth and MinHeight bound the size a drag gives it: 320 and 180 DIPs when zero.
	MinWidth, MinHeight float32
	// MaxWidth and MaxHeight bound the size a drag gives it: the window's less 16 when zero.
	MaxWidth, MaxHeight float32
	// NoResize leaves out the edges that resize it. Those facing away from its corner do.
	NoResize bool
	// NoClose leaves out the close button.
	NoClose bool
	// NoKeyboard keeps Escape from closing it.
	NoKeyboard bool
	// NoOutsideClose keeps a press outside it from closing it.
	NoOutsideClose bool
	// Mask dims the window behind the panel and takes its presses.
	Mask bool
	// OnResize gets the size a drag gives it, as it changes.
	OnResize func(width, height float32)
}

type floatEdge struct {
	left, right, top, bottom bool
}

type floatState struct {
	w, h           float32
	pressing       bool
	startW, startH float32
	accX, accY     float32
}

var (
	floatIn  = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.CubicBezier(0.32, 0.72, 0, 1)}
	floatOut = ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 1, 1)}
)

func (pl FloatingPanelPlacement) top() bool { return pl == FloatingTopLeft || pl == FloatingTopRight }
func (pl FloatingPanelPlacement) left() bool {
	return pl == FloatingTopLeft || pl == FloatingBottomLeft
}

func floatEdges(pl FloatingPanelPlacement) []floatEdge {
	v, h := floatEdge{top: true}, floatEdge{left: true}
	if pl.top() {
		v = floatEdge{bottom: true}
	}
	if pl.left() {
		h = floatEdge{right: true}
	}
	return []floatEdge{v, h, {left: h.left, right: h.right, top: v.top, bottom: v.bottom}}
}

// FloatingPanel shows content in a panel floating at a corner of the window while open is true,
// beside the page rather than over it: the page stays usable, and a press on it, Escape or the
// close button closes the panel. Its free edges resize it.
func FloatingPanel(open *ui.Signal[bool], p FloatingPanelProps, content func()) {
	size := ui.NewSignal(ui.Size{Width: orDefault(p.Width, 640), Height: p.Height})
	offset := p.Offset
	if offset <= 0 {
		offset = 8
	}
	far := max(0, 32-offset)
	ui.Show(open, func() {
		tk := theme.SurfaceTokens()
		ui.Overlay(func() {
			if p.Mask {
				ui.Box().Style(
					sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Right(0), sty.Bottom(0),
					sty.Background(tk.BgMask), motion.Backdrop(),
				).OnPointer(func(ui.PointerEvent) {})
			}
			frame := ui.Column().Style(
				sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Right(0), sty.Bottom(0),
			).PassThrough(true)
			if p.Placement.top() {
				frame.Style(sty.Padding(offset, 0, far, 0))
			} else {
				frame.Style(sty.Padding(far, 0, offset, 0), sty.Justify(sty.End))
			}
			if p.Placement.left() {
				frame.Style(sty.PaddingStart(offset), sty.PaddingEnd(far), sty.Align(sty.Start))
			} else {
				frame.Style(sty.PaddingStart(far), sty.PaddingEnd(offset), sty.Align(sty.End))
			}
			frame.Children(func() {
				floatingBody(tk, frame, open, size, p, content)
			})
		})
	})
}

func floatingBody(tk *theme.Tokens, frame ui.Element, open *ui.Signal[bool], size *ui.Signal[ui.Size], p FloatingPanelProps, content func()) {
	minW, minH := orDefault(p.MinWidth, 320), orDefault(p.MinHeight, 180)

	panel := ui.Box().Role(ui.RoleDialog).Label(p.Title).Style(sty.Width(orDefault(p.Width, 640)), sty.MaxWidth(sty.Percent(
		100)), sty.MaxHeight(sty.Percent(
		100)), sty.MinWidth(minW), sty.MinHeight(minH))
	panel.Style(sty.Width(func() float32 { return size.Get().Width }), sty.Height(func() sty.Length {
		if h := size.Get().Height; h > 0 {
			return sty.Px(h)
		}
		return sty.Auto
	}))
	rise := float32(12)
	origin := float32(1)
	if p.Placement.top() {
		rise, origin = -12, 0
	}
	// The panel mounts inside a new overlay layer; bind its own entrance
	// independently of whether the layer root has an entering pose.
	shown := ui.Keyframes([]ui.Keyframe{{At: 0, Value: 0}, {At: floatIn.Duration, Value: 1, Ease: floatIn.Ease}})
	panel.Style(sty.Origin(1, origin), sty.Scale(func() float32 { return .98 + .02*shown.Get() }),
		sty.Y(func() float32 { return rise * (1 - shown.Get()) }), sty.Opacity(shown.Get),
		ui.Animate(&ui.Transition{Animation: floatOut}), sty.Exit(sty.Y(rise), sty.Scale(.98), sty.Opacity(0)))
	close := func() { open.Set(false) }
	if !p.NoKeyboard {
		panel.OverlayShortcut(0, ui.KeyEscape, close)
	}
	if !p.NoOutsideClose {
		panel.OnPressOutside(close)
	}
	tk.Elevate(panel, theme.BoxShadowSecondary)

	panel.Style(sty.Radius(12)).Children(func() {
		ui.Column().Style(
			sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Radius(12), sty.Overflow(sty.Clip),
			sty.Background(tk.BgElevated), sty.TextColor(tk.Text), sty.FontSize(tk.FontSize),
		).Children(func() {
			floatHeader(tk, open, p)
			ui.ScrollView().Style(sty.Grow(1), sty.NoShrink(false)).Children(content)
			if p.Footer != nil {
				ui.Row().Style(
					sty.NoShrink(true), sty.Gap(8), sty.Padding(12, 16), sty.Align(sty.Center),
					sty.Justify(sty.End), sty.BorderColor(tk.BorderSecondary), sty.BorderWidth(1, 0, 0, 0),
				).Children(p.Footer)
			}
		})
		if !p.NoResize {
			floatResize(tk, panel, frame, size, minW, minH, p)
		}
	})
}

func floatHeader(tk *theme.Tokens, open *ui.Signal[bool], p FloatingPanelProps) {
	ui.Row().Style(
		sty.NoShrink(true), sty.MinHeight(48), sty.Padding(8, 16), sty.Gap(8), sty.Align(sty.Center),
		sty.Justify(sty.SpaceBetween), sty.BorderColor(tk.BorderSecondary),
		sty.BorderWidth(0, 0, 1, 0),
	).Children(func() {
		ui.Text(p.Title).Style(sty.FontSize(14), sty.FontWeight(600), sty.SingleLine(true), sty.Grow(1), sty.Basis(0))
		ui.Row().Style(sty.NoShrink(true), sty.Gap(4), sty.Align(sty.Center), sty.MarginEnd(-4)).Children(func() {
			if p.Actions != nil {
				p.Actions()
			}

			if !p.NoClose {
				dialogClose(tk, 16).OnClick(func() { open.Set(false) })
			}
		})
	})
}

func floatResize(tk *theme.Tokens, panel, frame ui.Element, size *ui.Signal[ui.Size], minW, minH float32, p FloatingPanelProps) {
	for _, e := range floatEdges(p.Placement) {
		st := floatState{}
		gesture.OnDrag(floatHandle(tk, e), func(dx, dy float32, held bool) {
			if !held {
				st.pressing = false
				return
			}
			window := frame.LayoutBounds()
			maxW, maxH := orDefault(p.MaxWidth, window.W-16), orDefault(p.MaxHeight, window.H-16)
			if !st.pressing {
				b := panel.LayoutBounds()
				st.pressing, st.startW, st.startH, st.accX, st.accY = true, b.W, b.H, 0, 0
			}
			st.accX += dx
			st.accY += dy
			w, h := st.startW, st.startH
			switch {
			case e.left:
				w -= st.accX
			case e.right:
				w += st.accX
			}
			switch {
			case e.top:
				h -= st.accY
			case e.bottom:
				h += st.accY
			}
			st.w, st.h = clampFloat(w, minW, max(minW, maxW)), clampFloat(h, minH, max(minH, maxH))
			size.Set(ui.Size{Width: st.w, Height: st.h})
			if p.OnResize != nil {
				p.OnResize(st.w, st.h)
			}
		})
	}
}

func floatHandle(tk *theme.Tokens, e floatEdge) ui.Element {
	h := ui.Box().Style(sty.Position(sty.Absolute), sty.ZIndex(1))
	corner := (e.left || e.right) && (e.top || e.bottom)
	switch {
	case corner:
		h.Style(sty.Width(16), sty.Height(16))
		if e.left {
			h.Style(sty.Left(-5))
		} else {
			h.Style(sty.Right(-5))
		}
		if e.top {
			h.Style(sty.Top(-5))
		} else {
			h.Style(sty.Bottom(-5))
		}
		if e.left == e.top {
			h.Style(sty.Cursor(sty.CursorResizeNWSE))
		} else {
			h.Style(sty.Cursor(sty.CursorResizeNESW))
		}
	case e.top || e.bottom:
		h.Style(sty.Left(16), sty.Right(16), sty.Height(8), sty.Cursor(sty.CursorResizeNS))
		if e.top {
			h.Style(sty.Top(-4))
		} else {
			h.Style(sty.Bottom(-4))
		}
	default:
		h.Style(sty.Top(16), sty.Bottom(16), sty.Width(8), sty.Cursor(sty.CursorResizeEW))
		if e.left {
			h.Style(sty.Left(-4))
		} else {
			h.Style(sty.Right(-4))
		}
	}

	if !corner {
		h.Group()
		h.Children(func() {
			line := ui.Box().Style(
				sty.Position(sty.Absolute), sty.Radius(999), sty.Background(sty.Transparent),
				sty.GroupHover(sty.Background(tk.Primary.Alpha(.55))),
			).PassThrough(true)
			switch {
			case e.top:
				line.Style(sty.Left(0), sty.Right(0), sty.Top(3), sty.Height(2))
			case e.bottom:
				line.Style(sty.Left(0), sty.Right(0), sty.Bottom(3), sty.Height(2))
			case e.left:
				line.Style(sty.Top(0), sty.Bottom(0), sty.Left(3), sty.Width(2))
			default:
				line.Style(sty.Top(0), sty.Bottom(0), sty.Right(3), sty.Width(2))
			}
		})
	}
	return h
}

func orDefault(v, fallback float32) float32 {
	if v > 0 {
		return v
	}
	return fallback
}

func clampFloat(v, lo, hi float32) float32 {
	return min(max(v, lo), hi)
}
