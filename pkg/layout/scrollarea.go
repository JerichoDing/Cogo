package layout

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/gesture"
	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ScrollDirection int

const (
	Vertical ScrollDirection = iota
	Horizontal
	Both
)

type ScrollAreaProps struct {
	// Direction is the axis, or both, the content scrolls along.
	Direction ScrollDirection
	// Fade fades the content out over 40 DIPs toward each edge it can scroll toward, and not toward
	// an edge it is scrolled to.
	Fade bool
	// State, if set, keeps the scroll position in the app's state, to read it or scroll by setting
	// it; the area keeps its own otherwise.
	State *ui.ScrollState
}

const (
	fadeSize      = 40
	barInset      = 3
	barHit        = 12
	thumbRest     = 3
	thumbHover    = 6
	thumbMin      = 16
	scrollHold    = 500 * time.Millisecond
	barTransition = 150 * time.Millisecond
)

// ScrollArea scrolls content in a box with Cogo's scroll bars: thin thumbs inset from the edges
// that show at once while the content scrolls and for half a second after, fade in while the
// pointer is over the box, widen under the pointer, and scroll the content as they are dragged.
// Give the returned box its size.
func ScrollArea(p ScrollAreaProps, content func()) ui.Element {
	tk := theme.SurfaceTokens()
	root := ui.Box()

	state := p.State
	if state == nil {
		state = ui.NewScrollState()
	}
	rootSize := root.Size()
	over, scrolling := ui.NewSignal(false), ui.NewSignal(false)
	root.OnHover(over.Set)
	ctx := ui.Current()
	var cancel func()
	ui.Watch(func() ui.Point { return ui.Point{X: state.X(), Y: state.Y()} }, func(at, last ui.Point) {
		if at == last {
			return
		}
		scrolling.Set(true)
		if cancel != nil {
			cancel()
		}
		cancel = ctx.After(scrollHold, func() { scrolling.Set(false) })
	})
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	root.Children(func() {
		var s ui.Element
		switch p.Direction {
		case Horizontal:
			s = ui.ScrollView().Style(sty.Direction(sty.Horizontal), sty.Overflow(sty.ScrollX))
		case Both:
			s = ui.ScrollView().Style(sty.Overflow(sty.ScrollBoth))
		default:
			s = ui.ScrollView()
		}
		s.Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Scrollbars(false).TrackScroll(state).Children(content)
		if p.Fade {
			ui.Effect(func() {
				size := rootSize.Get()
				vertical := fade(180, size.Height, state.Y(), state.MaxY()-state.Y())
				horizontal := fade(90, size.Width, state.X(), state.MaxX()-state.X())
				switch p.Direction {
				case Horizontal:
					s.Mask(ui.Mask{Image: horizontal})
				case Both:
					s.Mask(ui.Mask{Image: vertical, Composite: ui.MaskIntersect}, ui.Mask{Image: horizontal})
				default:
					s.Mask(ui.Mask{Image: vertical})
				}
			})
		}
		if p.Direction != Horizontal {
			scrollBar(tk, rootSize, state, over, scrolling, true)
		}
		if p.Direction != Vertical {
			scrollBar(tk, rootSize, state, over, scrolling, false)
		}
	})
	return root
}

func scrollBar(tk *theme.Tokens, rootSize ui.Reader[ui.Size], state *ui.ScrollState, over, scrolling *ui.Signal[bool], vertical bool) {
	limit, at := state.MaxX, state.X
	if vertical {
		limit, at = state.MaxY, state.Y
	}
	ui.Show(func() bool { return limit() > 0 }, func() {
		strip := ui.Box().Style(sty.Position(sty.Absolute))
		if vertical {
			strip.Style(sty.Top(0), sty.Bottom(0), sty.Right(0), sty.Width(barHit))
		} else {
			strip.Style(sty.Left(0), sty.Right(0), sty.Bottom(0), sty.Height(barHit))
		}
		hover, held := ui.NewSignal(false), ui.NewSignal(false)
		strip.OnHover(hover.Set)
		view := func() float32 {
			sz := rootSize.Get()
			if vertical {
				return sz.Height
			}
			return sz.Width
		}
		track := func() float32 { return max(0, view()-2*barInset) }
		length := func() float32 { return min(track(), max(thumbMin, track()*view()/max(1, view()+limit()))) }
		offset := func() float32 { return barInset + (track()-length())*at()/max(1, limit()) }
		strip.Children(func() {
			thumb := ui.ButtonBase().Label(l10n.Text("scrollThumb")).Style(sty.Position(sty.Absolute), sty.Background(tk.TextQuaternary))
			width := ui.AnimateTo(func() float32 {
				if hover.Get() || held.Get() {
					return thumbHover
				}
				return thumbRest
			}, ui.Animation{Duration: barTransition, Ease: motion.EaseOut})
			opacity := ui.AnimateTo(func() float32 {
				if over.Get() || scrolling.Get() || held.Get() {
					return 1
				}
				return 0
			}, ui.Animation{Duration: barTransition, Ease: motion.EaseOut})
			ui.Watch(scrolling.Get, func(moving, _ bool) {
				if moving {
					opacity.Jump(1)
				}
			})
			thumb.Style(sty.Opacity(opacity.Get), sty.Radius(3))
			if vertical {
				thumb.Style(sty.Right(barInset), sty.Top(offset), sty.Width(width.Get), sty.Height(length))
			} else {
				thumb.Style(sty.Bottom(barInset), sty.Left(offset), sty.Height(width.Get), sty.Width(length))
			}
			gesture.OnDrag(thumb, func(dx, dy float32, on bool) {
				held.Set(on)
				if !on || track() <= length() {
					return
				}
				factor := limit() / (track() - length())
				if vertical {
					state.ScrollTo(state.X(), clamp(at()+dy*factor, 0, limit()))
				} else {
					state.ScrollTo(clamp(at()+dx*factor, 0, limit()), state.Y())
				}
			})
		})
	})
}

func fade(angle, length, before, after float32) ui.LinearGradient {
	black := sty.RGB(0, 0, 0)
	if length <= 0 {
		return ui.LinearGradient{From: black, To: black}
	}
	start := min(fadeSize, max(before, 0)) / length
	end := 1 - min(fadeSize, max(after, 0))/length
	return ui.LinearGradient{Angle: angle, Stops: []ui.GradientStop{
		{Color: sty.Transparent, At: 0}, {Color: black, At: start}, {Color: black, At: end}, {Color: sty.Transparent, At: 1},
	}}
}

func clamp(v, lo, hi float32) float32 { return min(max(v, lo), hi) }
