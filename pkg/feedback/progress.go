package feedback

import (
	"math"
	"strconv"
	"time"

	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ProgressType int

const (
	ProgressLine ProgressType = iota
	ProgressCircle
)

type ProgressVariant int

const (
	ProgressBar ProgressVariant = iota
	ProgressSegments
	ProgressInset
)

type ProgressStatus int

const (
	ProgressNormal ProgressStatus = iota
	ProgressActive
	ProgressSuccess
	ProgressException
)

type ProgressProps struct {
	// Type draws a line or a circle.
	Type ProgressType
	// Variant draws the line as one bar, as Segments blocks, or as a filled pill beside the rest.
	Variant ProgressVariant
	// Status colors it: Active adds a moving shine, Success and Exception show a check and a cross
	// instead of the percent.
	Status ProgressStatus
	// Size sets the line's thickness (2, 4 or 6) and the circle's diameter (20, 40 or 72).
	Size theme.Size
	// ShowInfo shows the percent, or the status's icon.
	ShowInfo bool
	// Label shows above the line, on the start side.
	Label string
	// Format writes the percent: "40%" when nil.
	Format func(percent float32) string
	// Segments is how many blocks the Segments variant has: 20 when zero.
	Segments int
	// Color fills the progress instead of the status color.
	Color sty.Color
}

var (
	progressMove  = ui.Animation{Duration: 300 * time.Millisecond, Ease: motion.CSSEase}
	progressShine = 1200 * time.Millisecond
)

// Progress shows how far along a task is, from 0 to 100 percent; the fill grows to a new percent
// over 300 ms.
func Progress[V interface {
	float32 | int | *ui.Signal[float32] | func() float32
}](percent V, p ProgressProps) ui.Element {
	tk := theme.SurfaceTokens()
	read := func() float32 {
		switch n := any(percent).(type) {
		case float32:
			return n
		case int:
			return float32(n)
		case func() float32:
			return n()
		case *ui.Signal[float32]:
			return n.Get()
		}
		return 0
	}
	pct := func() float32 { return min(max(read(), 0), 100) }
	fraction := ui.AnimateTo(func() float32 { return pct() / 100 }, progressMove)
	fill := p.Color
	if fill == (sty.Color{}) {
		fill = map[ProgressStatus]sty.Color{ProgressNormal: tk.Primary, ProgressActive: tk.Info,
			ProgressSuccess: tk.Success, ProgressException: tk.Error}[p.Status]
	}
	info := func(size float32) {
		switch p.Status {
		case ProgressSuccess:
			ui.Icon(lucide.Check()).Style(sty.FontSize(size), sty.TextColor(fill))
		case ProgressException:
			ui.Icon(lucide.X()).Style(sty.FontSize(size), sty.TextColor(fill))
		default:
			ui.Text(func() string {
				if p.Format != nil {
					return p.Format(pct())
				}
				return strconv.FormatFloat(float64(pct()), 'f', -1, 32) + "%"
			}).Style(sty.SingleLine(true), sty.FontFeatures("tnum"))
		}
	}
	if p.Type == ProgressCircle {
		return progressCircle(tk, pct, fraction, fill, p, info)
	}
	thick := map[theme.Size]float32{theme.Small: 2, theme.Middle: 4, theme.Large: 6}[p.Size]
	block := map[theme.Size]float32{theme.Small: 4, theme.Middle: 8, theme.Large: 12}[p.Size]

	root := ui.Column().Style(sty.Gap(6), sty.Width(sty.Fill)).Role(ui.RoleProgress).Range(0, 100, func() float64 { return float64(pct()) })

	root.Children(func() {
		switch p.Variant {
		case ProgressSegments, ProgressInset:
			ui.Row().Style(sty.Gap(10), sty.Align(sty.Center), sty.Width(sty.Fill)).Children(func() {
				if p.Variant == ProgressSegments {
					n := p.Segments
					if n <= 0 {
						n = 20
					}
					filled := func() int { return int(math.Round(float64(n) * float64(pct()) / 100)) }

					ui.Row().Style(sty.Grow(1), sty.MinWidth(0), sty.Gap(2), sty.Height(block)).Children(func() {
						for i := range n {
							bg := func() sty.Color {
								if i < filled() {
									return fill
								}
								return tk.FillTertiary
							}

							ui.Box().Style(sty.Grow(1), sty.Basis(0), sty.Height(block), sty.Radius(1), sty.Background(bg))
						}
					})
				} else {
					ui.Row().Style(sty.Grow(1), sty.MinWidth(0), sty.Gap(3), sty.Height(block)).Children(func() {
						ui.Show(func() bool { return fraction.Get() > 0 }, func() {
							ui.Box().Style(
								sty.Grow(fraction.Get), sty.Basis(0), sty.MinWidth(block), sty.Height(block),
								sty.Radius(block/2), sty.Background(fill),
							)
						})
						ui.Show(func() bool { return fraction.Get() < 1 }, func() {
							ui.Box().Style(
								sty.Grow(func() float32 { return 1 - fraction.Get() }), sty.Basis(0), sty.Height(block),
								sty.Radius(block/2), sty.Background(tk.FillSecondary),
							)
						})
					})
				}
				if p.ShowInfo {
					ui.Row().Style(
						sty.Justify(sty.End), sty.MinWidth(32), sty.FontSize(12), sty.Font("monospace"),
						sty.TextColor(tk.TextSecondary),
					).
						Children(func() { info(14) })
				}
			})
		default:
			if p.Label != "" || p.ShowInfo {
				ui.Row().Style(
					sty.Gap(12), sty.Justify(sty.SpaceBetween), sty.FontSize(12), sty.TextColor(tk.TextSecondary),
				).Children(func() {
					ui.Text(p.Label)
					if p.ShowInfo {
						ui.Row().Style(sty.Font("monospace"), sty.TextColor(tk.Text)).Children(func() { info(14) })
					}
				})
			}

			track := ui.Box().Style(
				sty.Width(sty.Fill), sty.Height(thick), sty.Radius(thick/2), sty.Overflow(sty.Clip),
				sty.Background(tk.FillTertiary),
			)
			track.Children(func() {
				bar := ui.Box().Style(
					sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Bottom(0),
					sty.Width(func() sty.Length { return sty.Percent(100 * fraction.Get()) }), sty.Radius(thick/2),
					sty.Background(fill),
				)
				if p.Status == ProgressActive {
					t := ui.Loop(progressShine, ui.Linear)

					trackSize := track.Size()
					bar.Style(sty.Overflow(sty.Clip)).Children(func() {
						ui.Box().Style(sty.Position(sty.Absolute), sty.Top(0), sty.Bottom(0), sty.Width(80), sty.Left(func() float32 { return -80 + (trackSize.Get().Width+80)*t.Get() }), ui.GradientFill(ui.LinearGradient{
							Angle: 90, Stops: []ui.GradientStop{{Color: sty.RGBA(255, 255, 255, 0), At: 0},
								{Color: sty.RGBA(255, 255, 255, 0.35), At: 0.5}, {Color: sty.RGBA(255, 255, 255, 0), At: 1}},
						}))
					})
				}
			})
		}
	})
	return root
}

func progressCircle(tk *theme.Tokens, pct func() float32, fraction *ui.Animated, fill sty.Color, p ProgressProps, info func(float32)) ui.Element {
	d := map[theme.Size]float32{theme.Small: 20, theme.Middle: 40, theme.Large: 72}[p.Size]
	stroke := map[theme.Size]float32{theme.Small: 2, theme.Middle: 3, theme.Large: 4}[p.Size]
	root := ui.Row().Style(
		sty.Width(d), sty.Height(d), sty.Align(sty.Center), sty.Justify(sty.Center),
		sty.NoShrink(true), sty.AlignSelf(sty.Start),
	).Role(ui.RoleProgress).Range(0, 100, func() float64 { return float64(pct()) })

	track := tk.FillTertiary
	ui.Effect(func() { fraction.Get(); root.Repaint() })
	root.Draw(func(pt *ui.Painter, r ui.Rect) {
		shown := fraction.Peek()
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, d/2-stroke
		var ring ui.Path
		pt.StrokePath(ring.Circle(cx, cy, rad), stroke, track)
		if shown <= 0 {
			return
		}
		var arc ui.Path
		steps := max(2, int(96*shown))
		for i := 0; i <= steps; i++ {
			a := float64(shown) * 2 * math.Pi * float64(i) / float64(steps)
			x, y := cx+rad*float32(math.Sin(a)), cy-rad*float32(math.Cos(a))
			if i == 0 {
				arc.MoveTo(x, y)
			} else {
				arc.LineTo(x, y)
			}
		}
		pt.StrokePath(arc.Cap(ui.RoundCap), stroke, fill)
	})
	if p.ShowInfo && d >= 40 {
		font := float32(12)
		if d >= 72 {
			font = 17
		}

		root.Style(sty.FontSize(font), sty.TextColor(tk.Text)).Children(func() { info(font + 2) })
	}
	return root
}
