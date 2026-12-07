package layout

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/gesture"
	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Placement is the edge of its container a DraggablePanel sits at; it resizes from the edge
// opposite.
type Placement int

const (
	Right Placement = iota
	Left
	Top
	Bottom
)

type DraggablePanelProps struct {
	// Placement is the edge the panel sits at.
	Placement Placement
	// MinSize and MaxSize bound the size a drag gives it; a MaxSize of zero sets no bound.
	MinSize, MaxSize float32
	// CollapseThreshold collapses the panel when a drag leaves it this size or smaller, and keeps
	// the size it had before the drag to expand to; zero never collapses it by dragging.
	CollapseThreshold float32
	// NoToggle hides the button on the seam that collapses and expands the panel.
	NoToggle bool
	// NoBorder leaves the seam undrawn at rest, as Cogo's showBorder false: it still lights while
	// hovered and resized.
	NoBorder bool
}

type panelDrag struct {
	pressing   bool
	start, raw float32
}

var (
	panelResize = ui.Animation{Duration: 250 * time.Millisecond, Ease: motion.EaseOut}
)

// DraggablePanel shows content in a panel at an edge of its container, size.Get() DIPs wide (or tall at
// Top and Bottom) while expanded.Get() is true. Dragging the seam on its inner edge resizes it; the
// button on the seam collapses and expands it, and the content keeps its size and slides out with
// the inner edge.
func DraggablePanel(size *ui.Signal[float32], expanded *ui.Signal[bool], p DraggablePanelProps, content func()) ui.Element {
	tk := theme.SurfaceTokens()
	horizontal := p.Placement == Right || p.Placement == Left

	root := ui.Box().Style(sty.NoShrink(true), sty.AlignSelf(sty.Stretch), sty.ZIndex(1))

	drag := panelDrag{}
	dragging := ui.NewSignal(false)
	target := func() float32 {
		if expanded.Get() {
			return size.Get()
		}
		return 0
	}
	animated := ui.AnimateTo(target, panelResize)
	current := func() float32 {
		if dragging.Get() {
			return target()
		}
		return animated.Get()
	}
	if horizontal {
		root.Style(sty.Width(current))
	} else {
		root.Style(sty.Height(current))
	}
	hovered := ui.NewSignal(false)
	root.OnHover(hovered.Set)
	root.Children(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Overflow(sty.Clip)).Children(func() {
			body := ui.Column().Style(sty.Position(sty.Absolute))
			switch p.Placement {
			case Left:
				body.Style(sty.Right(0), sty.Top(0), sty.Bottom(0), sty.Width(size.Get))
			case Top:
				body.Style(sty.Bottom(0), sty.Left(0), sty.Right(0), sty.Height(size.Get))
			case Bottom:
				body.Style(sty.Top(0), sty.Left(0), sty.Right(0), sty.Height(size.Get))
			default:
				body.Style(sty.Left(0), sty.Top(0), sty.Bottom(0), sty.Width(size.Get))
			}
			body.Children(content)
		})

		handle := edge(ui.ButtonBase().Style(sty.Position(sty.Absolute)), p.Placement, -4, 8).Role(ui.RoleSeparator).Label(l10n.Text("panelResize"))
		if horizontal {
			handle.Style(sty.Cursor(sty.CursorResizeColumn))
		} else {
			handle.Style(sty.Cursor(sty.CursorResizeRow))
		}

		gesture.OnDrag(handle, func(dx, dy float32, held bool) {
			sz, on := size.Peek(), expanded.Peek()
			resize(dx, dy, held, &sz, &on, &drag, p)
			dragging.Set(held)
			size.Set(sz)
			expanded.Set(on)
		})
		over := ui.NewSignal(false)
		handle.OnHover(over.Set)
		seam := tk.BorderSecondary
		if p.NoBorder {
			seam = sty.Transparent
		}
		edge(ui.Box().Style(sty.Position(sty.Absolute)).PassThrough(true), p.Placement, 0, 1).Style(sty.Background(seam), sty.When(over, sty.Background(tk.Fill)), sty.When(dragging, sty.Background(tk.Primary)))
		if !p.NoToggle {
			panelToggle(tk, hovered, expanded, p.Placement)
		}
	})

	return root
}

func resize(dx, dy float32, held bool, size *float32, expanded *bool, d *panelDrag, p DraggablePanelProps) {
	if held && !d.pressing {
		d.pressing, d.start, d.raw = true, *size, *size
	}
	if held {
		switch p.Placement {
		case Right:
			d.raw -= dx
		case Left:
			d.raw += dx
		case Bottom:
			d.raw -= dy
		case Top:
			d.raw += dy
		}
		*size = max(d.raw, p.MinSize)
		if p.MaxSize > 0 {
			*size = min(*size, p.MaxSize)
		}
	}
	if !held && d.pressing {
		d.pressing = false
		if p.CollapseThreshold > 0 && d.raw <= p.CollapseThreshold {
			*expanded, *size = false, d.start
		}
	}
}

func edge(e ui.Element, placement Placement, offset, thickness float32) ui.Element {
	switch placement {
	case Left:
		return e.Style(sty.Top(0), sty.Bottom(0), sty.Right(offset), sty.Width(thickness))
	case Top:
		return e.Style(sty.Left(0), sty.Right(0), sty.Bottom(offset), sty.Height(thickness))
	case Bottom:
		return e.Style(sty.Left(0), sty.Right(0), sty.Top(offset), sty.Height(thickness))
	}
	return e.Style(sty.Top(0), sty.Bottom(0), sty.Left(offset), sty.Width(thickness))
}

func panelToggle(tk *theme.Tokens, hovered *ui.Signal[bool], expanded *ui.Signal[bool], placement Placement) {
	collapseLabel, expandLabel := l10n.Text("panelCollapse"), l10n.Text("panelExpand")
	label := func() string {
		if expanded.Get() {
			return collapseLabel
		}
		return expandLabel
	}
	offset := func() float32 {
		if expanded.Get() {
			return -8
		}
		return -16
	}
	b := ui.ButtonBase().Label(label).Style(
		sty.Position(sty.Absolute), sty.Radius(8), sty.Cursor(sty.CursorPointer),
		sty.Background(tk.BgContainer), sty.BorderWidth(1), sty.BorderColor(tk.BorderSecondary),
	)
	switch placement {
	case Left:
		b.Style(sty.Right(offset), sty.Top(sty.Percent(50)), sty.TranslatePercent(0, -50), sty.Width(16), sty.Height(40))
	case Top:
		b.Style(sty.Bottom(offset), sty.Left(sty.Percent(50)), sty.TranslatePercent(-50, 0), sty.Width(40), sty.Height(16))
	case Bottom:
		b.Style(sty.Top(offset), sty.Left(sty.Percent(50)), sty.TranslatePercent(-50, 0), sty.Width(40), sty.Height(16))
	default:
		b.Style(sty.Left(offset), sty.Top(sty.Percent(50)), sty.TranslatePercent(0, -50), sty.Width(16), sty.Height(40))
	}
	b.Style(
		sty.Opacity(0),
		sty.When(func() bool { return !expanded.Get() || hovered.Get() }, sty.Opacity(1)),
		sty.Hover(sty.Opacity(1)), sty.FocusVisible(sty.Opacity(1)), sty.TextColor(tk.TextTertiary),
		sty.Hover(sty.TextColor(tk.TextSecondary)),
	)
	b.Children(func() {
		ui.Dynamic(func() { ui.Icon(collapseIcon(placement, expanded.Get())).Style(sty.FontSize(12)) })
	})
	b.OnClick(func() { expanded.Set(!expanded.Peek()) })
}

func collapseIcon(placement Placement, expanded bool) *ui.SVG {
	toward := map[Placement]func() *ui.SVG{
		Right: lucide.ChevronRight, Left: lucide.ChevronLeft, Top: lucide.ChevronUp, Bottom: lucide.ChevronDown,
	}
	away := map[Placement]func() *ui.SVG{
		Right: lucide.ChevronLeft, Left: lucide.ChevronRight, Top: lucide.ChevronDown, Bottom: lucide.ChevronUp,
	}
	if expanded {
		return toward[placement]()
	}
	return away[placement]()
}
