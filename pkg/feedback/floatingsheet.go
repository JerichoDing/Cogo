package feedback

import (
	"math"
	"slices"
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/gesture"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type FloatingSheetProps struct {
	// Title shows in the header, beside HeaderActions.
	Title string
	// HeaderActions builds buttons at the end of the header; a drag starting on them does not
	// resize the sheet.
	HeaderActions func()
	// SnapPoints are the heights a drag settles at: up to 1 a fraction of the container's height,
	// above it DIPs. The sheet rests at the lowest; a quick flick goes to the next one.
	SnapPoints []float32
	// ActiveSnapPoint is the snap point the sheet rests at, one of SnapPoints, as
	// OnSnapPointChange reported it.
	ActiveSnapPoint float32
	// SnapPoint supplies the current controlled snap point.
	SnapPoint func() float32
	// OnSnapPointChange gets the snap point a drag settled at.
	OnSnapPointChange func(snapPoint float32)
	// MinHeight is the least height a drag leaves: 200 DIPs when zero, a fraction of the
	// container's height up to 1.
	MinHeight float32
	// MaxHeight is the most: 0.8 of the container's height when zero.
	MaxHeight float32
	// RestingHeight is the height it opens at, between the two: MinHeight when zero.
	RestingHeight float32
	// CloseThreshold closes the sheet when a drag leaves it under this fraction of MinHeight, or of
	// the lowest snap point: 0.25 when zero.
	CloseThreshold float32
	// NoDismiss keeps a drag from closing it.
	NoDismiss bool
	// Inline puts the sheet in its container's flow under the content, which keeps the room it
	// rests at; dragged taller, it covers the content. Otherwise it floats over the content.
	Inline bool
	// Embedded draws a border instead of a shadow, for a sheet inside a panel.
	Embedded bool
	// Width is the sheet's width: the container's when zero.
	Width float32
}

const (
	sheetVelocity  = 0.4
	sheetFlickPart = 0.4
)

var sheetMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.CubicBezier(0.32, 0.72, 0, 1)}

type sheetSizes struct {
	minH, maxH, resting, base float32
	snaps                     []float32
	resolve                   func(v float32) float32
}

func sheetSizesOf(p FloatingSheetProps, container float32) sheetSizes {
	resolve := func(v float32) float32 {
		if v > 0 && v <= 1 {
			return v * container
		}
		return v
	}
	if p.SnapPoint != nil {
		p.ActiveSnapPoint = p.SnapPoint()
	}
	s := sheetSizes{resolve: resolve, minH: resolve(orDefault(p.MinHeight, 200)), maxH: resolve(orDefault(p.MaxHeight, 0.8))}
	s.base = s.minH
	if p.RestingHeight > 0 {
		s.base = clampFloat(resolve(p.RestingHeight), s.minH, s.maxH)
	}
	for _, sp := range p.SnapPoints {
		h := clampFloat(resolve(sp), s.minH, s.maxH)
		if !slices.Contains(s.snaps, h) {
			s.snaps = append(s.snaps, h)
		}
	}
	slices.Sort(s.snaps)
	switch {
	case container <= 0:
		if len(p.SnapPoints) == 0 && p.RestingHeight == 0 {
			s.resting = s.minH
		}
	case len(s.snaps) > 0 && p.ActiveSnapPoint > 0:
		s.resting = clampFloat(resolve(p.ActiveSnapPoint), s.minH, s.maxH)
	case len(s.snaps) > 0:
		s.resting = s.snaps[0]
	default:
		s.resting = s.base
	}
	return s
}

func (s sheetSizes) closest(h float32) int {
	best := 0
	for i, v := range s.snaps {
		if abs32(v-h) < abs32(s.snaps[best]-h) {
			best = i
		}
	}
	return best
}

func (s sheetSizes) drag(h float32) float32 {
	if len(s.snaps) == 0 {
		return clampFloat(h, 0, s.maxH)
	}
	hi, lo := s.snaps[len(s.snaps)-1], s.snaps[0]
	switch {
	case h > hi:
		return hi + dampen(h-hi)
	case h < lo:
		return max(0, lo-dampen(lo-h))
	}
	return h
}

func dampen(v float32) float32 {
	return float32(8 * math.Log1p(float64(v)/8))
}

func abs32(v float32) float32 { return float32(math.Abs(float64(v))) }

// release returns the height a drag that ended at h settles at, or -1 to close the sheet.
func (s sheetSizes) release(start, dist, velocity float32, p FloatingSheetProps) float32 {
	threshold := orDefault(p.CloseThreshold, 0.25)
	h := start + dist
	if len(s.snaps) == 0 {
		if !p.NoDismiss && h < s.minH*threshold {
			return -1
		}
		return clampFloat(h, s.minH, s.maxH)
	}
	at := s.closest(start)
	last := len(s.snaps) - 1
	if velocity > sheetVelocity && abs32(dist) < s.snaps[at]*sheetFlickPart {
		switch {
		case dist > 0:
			return s.snaps[min(at+1, last)]
		case at > 0:
			return s.snaps[at-1]
		case !p.NoDismiss:
			return -1
		}
		return s.snaps[0]
	}
	if !p.NoDismiss && at == 0 && dist <= 0 && h < s.snaps[0]*threshold {
		return -1
	}
	return s.snaps[s.closest(h)]
}

// FloatingSheet is a bottom sheet inside its container, open while open is true: its header
// drags it taller or shorter, to its SnapPoints when given, and down to close.
func FloatingSheet(open *ui.Signal[bool], p FloatingSheetProps, content func()) ui.Element {
	tk := theme.SurfaceTokens()
	probe := ui.Box().Style(sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Bottom(0), sty.Width(0)).PassThrough(true)

	probeSize := probe.Size()
	sz := func() sheetSizes { return sheetSizesOf(p, probeSize.Get().Height) }
	initial := float32(0)
	if open.Peek() {
		initial = sz().resting
	}
	target := ui.NewSignal(initial)
	dragHeight := ui.NewSignal(float32(0))
	dragging := ui.NewSignal(false)
	animated := ui.AnimateTo(target.Get, sheetMotion)
	measured := false
	type sheetTarget struct {
		open bool
		rest float32
	}
	ui.Watch(func() sheetTarget { return sheetTarget{open.Get(), sz().resting} }, func(next, _ sheetTarget) {
		rest := next.rest
		if next.open {
			target.Set(rest)
			if !measured && rest > 0 {
				animated.Jump(rest)
				measured = true
			}
		} else {
			target.Set(0)
			if rest > 0 {
				measured = true
			}
		}
	})
	shown := func() float32 {
		if dragging.Get() {
			return dragHeight.Get()
		}
		return animated.Get()
	}
	root := ui.Column().Style(
		sty.Overflow(sty.Clip), sty.Background(tk.BgContainer), sty.TextColor(tk.Text),
		sty.FontSize(tk.FontSize),
	)
	if p.Inline {
		root.Style(sty.NoShrink(true), sty.Radius(12), sty.ZIndex(1))
		root.Style(sty.MarginTop(func() float32 {
			if !open.Get() {
				return 0
			}
			return -max(0, shown()-sz().base)
		}))
	} else {
		root.Style(sty.Position(sty.Absolute), sty.Left(0), sty.Bottom(0), sty.ZIndex(10), sty.Radius(12, 12, 0, 0))
		if p.Width <= 0 {
			root.Style(sty.Right(0))
		}
	}
	if p.Width > 0 {
		root.Style(sty.Width(p.Width))
	} else {
		root.Style(sty.AlignSelf(sty.Stretch))
	}
	if p.Embedded {
		root.Style(sty.BorderWidth(1), sty.BorderColor(tk.BorderSecondary))
	} else {
		tk.Elevate(root, theme.BoxShadowSecondary)
	}
	root.Style(sty.Height(shown)).Hidden(func() bool { return !open.Get() && shown() <= 0 })
	return root.Children(func() {
		sheetHeader(tk, sz, target, dragHeight, dragging, open, p)
		ui.ScrollView().Style(sty.Grow(1), sty.Basis(0)).Children(content)
	})
}

func sheetHeader(tk *theme.Tokens, sizes func() sheetSizes, target, dragHeight *ui.Signal[float32], dragging *ui.Signal[bool], open *ui.Signal[bool], p FloatingSheetProps) {
	c := ui.Current()
	header := ui.Column().Style(sty.NoShrink(true), sty.Padding(8, 16, 4, 16), sty.Align(sty.Center), sty.Cursor(sty.CursorGrab))
	header.Style(sty.When(dragging, sty.Cursor(sty.CursorGrabbing)))

	header.Children(func() {
		ui.Box().Style(sty.Width(32), sty.Height(4), sty.Radius(2), sty.Margin(0, 0, 8, 0), sty.Background(tk.BorderSecondary))
		ui.Row().Style(
			sty.AlignSelf(sty.Stretch), sty.MinHeight(24), sty.Align(sty.Center),
			sty.Justify(sty.SpaceBetween),
		).Children(func() {
			ui.Text(p.Title).Style(sty.Grow(1), sty.Basis(0), sty.SingleLine(true))
			if p.HeaderActions != nil {
				ui.Row().OnPointer(func(ui.PointerEvent) {}).Style(
					sty.NoShrink(true), sty.Gap(4), sty.Align(sty.Center),
				).Children(p.HeaderActions)
			}
		})
	})
	var startH, dist float32
	var startT time.Time
	gesture.OnDrag(header, func(dx, dy float32, held bool) {
		sz := sizes()
		if held {
			if !dragging.Peek() {
				startH, dist, startT = target.Peek(), 0, c.Now()
				dragHeight.Set(startH)
				dragging.Set(true)
			}
			dist -= dy
			dragHeight.Set(sz.drag(startH + dist))
			return
		}
		if !dragging.Peek() {
			return
		}
		dragging.Set(false)
		elapsed := float32(c.Now().Sub(startT).Milliseconds())
		velocity := float32(0)
		if elapsed > 0 {
			velocity = abs32(dist) / elapsed
		}
		h := sz.release(startH, dist, velocity, p)
		if h < 0 {
			open.Set(false)
			target.Set(0)
			return
		}
		target.Set(h)
		if p.OnSnapPointChange != nil {
			for _, sp := range p.SnapPoints {
				if sz.resolve(sp) == h || clampFloat(sz.resolve(sp), sz.minH, sz.maxH) == h {
					p.OnSnapPointChange(sp)
					break
				}
			}
		}
	})
}
