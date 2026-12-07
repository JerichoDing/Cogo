package feedback

import (
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Placement is the edge of the window a Drawer slides in from.
type Placement int

const (
	Right Placement = iota
	Left
	Top
	Bottom
)

type DrawerProps struct {
	// Placement is the edge the drawer slides in from.
	Placement Placement
	// Title shows in the header.
	Title string
	// Size is the drawer's width, or height at Top and Bottom: 378 DIPs when zero.
	Size float32
	// NoCloseButton hides the header's close button; Escape and the backdrop still close it.
	NoCloseButton bool
	// Footer, if set, builds a row of actions along the bottom, aligned to the end.
	Footer func()
}

// Drawer slides a panel in from an edge of the window over a dimmed backdrop while open is true.
// The close button, Escape and a click on the backdrop close it.
func Drawer(open *ui.Signal[bool], p DrawerProps, content func()) {
	tk := theme.SurfaceTokens()
	size := p.Size
	if size == 0 {
		size = 378
	}
	present(open, motion.Drawer(p.Placement.side()), tk.BgMask, func(backdrop, panel ui.Element) {
		panel.Style(
			sty.Position(sty.Absolute), sty.Background(tk.BgContainer), sty.TextColor(tk.Text),
			sty.FontSize(tk.FontSize),
		)
		switch p.Placement {
		case Left:
			panel.Style(sty.Left(0), sty.Top(0), sty.Bottom(0), sty.Width(size))
		case Top:
			panel.Style(sty.Top(0), sty.Left(0), sty.Right(0), sty.Height(size))
		case Bottom:
			panel.Style(sty.Bottom(0), sty.Left(0), sty.Right(0), sty.Height(size))
		default:
			panel.Style(sty.Right(0), sty.Top(0), sty.Bottom(0), sty.Width(size))
		}
		drawerShadow(panel, p.Placement)
		panel.Children(func() {
			drawerEdge(tk, p.Placement)
			if p.Title != "" || !p.NoCloseButton {
				ui.Row().Style(sty.MinHeight(56), sty.Padding(12, 16), sty.Gap(8)).Children(func() {
					ui.Text(p.Title).Style(sty.FontSize(17), sty.FontWeight(600), sty.Grow(1))

					if !p.NoCloseButton {
						dialogClose(tk, 18).Style(sty.Margin(-4, -8, -4, 0)).OnClick(func() { open.Set(false) })
					}
				})

				ui.Box().Style(sty.Height(1), sty.AlignSelf(sty.Stretch), sty.Background(tk.Split))
			}
			ui.ScrollView().Style(sty.Grow(1), sty.NoShrink(false)).Children(func() {
				ui.Column().Style(sty.Padding(12, 16)).Children(content)
			})
			if p.Footer != nil {
				ui.Box().Style(sty.Height(1), sty.AlignSelf(sty.Stretch), sty.Background(tk.Split))
				ui.Row().Style(sty.Gap(8), sty.Padding(12, 16), sty.Justify(sty.End)).Children(p.Footer)
			}
		})
	})
}

func (p Placement) side() motion.Side {
	switch p {
	case Left:
		return motion.Left
	case Top:
		return motion.Top
	case Bottom:
		return motion.Bottom
	}
	return motion.Right
}

func drawerEdge(tk *theme.Tokens, p Placement) {
	line := ui.Box().Style(sty.Position(sty.Absolute), sty.Background(tk.Border))
	switch p {
	case Left:
		line.Style(sty.Right(0), sty.Top(0), sty.Bottom(0), sty.Width(1))
	case Top:
		line.Style(sty.Bottom(0), sty.Left(0), sty.Right(0), sty.Height(1))
	case Bottom:
		line.Style(sty.Top(0), sty.Left(0), sty.Right(0), sty.Height(1))
	default:
		line.Style(sty.Left(0), sty.Top(0), sty.Bottom(0), sty.Width(1))
	}
}

func drawerShadow(panel ui.Element, p Placement) {
	layers := []struct{ offset, blur, spread, alpha float32 }{{6, 16, 0, 0.08}, {3, 6, -4, 0.12}, {9, 28, 8, 0.05}}
	shadows := make([]sty.BoxShadow, 0, len(layers))
	for _, l := range layers {
		x, y := float32(0), float32(0)
		switch p {
		case Left:
			x = l.offset
		case Top:
			y = l.offset
		case Bottom:
			y = -l.offset
		default:
			x = -l.offset
		}
		shadows = append(shadows, sty.BoxShadow{X: x, Y: y, Blur: l.blur, Spread: l.spread, Color: sty.RGBA(0, 0, 0, l.alpha)})
	}
	panel.Style(sty.Shadow(shadows[0], shadows[1:]...))
}
