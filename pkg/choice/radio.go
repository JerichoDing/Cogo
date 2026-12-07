package choice

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	dotIn  = ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOut}
	dotOut = ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.ExitEase}
)

type RadioProps struct {
	// Size is the circle's diameter in DIPs; 0 is 16.
	Size float32
	// Disabled dims the radio and keeps it from being chosen.
	Disabled bool
}

type RadioGroupProps struct {
	// Vertical stacks the radios; they sit in a wrapping row otherwise.
	Vertical bool
	// Gap is the space between the radios: 12 DIPs when zero.
	Gap float32
}

// Radio shows a radio button choosing value into selected, with a label. Build radios of one
// choice in a RadioGroup, where the arrows move between them.
func Radio[T comparable](selected *ui.Signal[T], value T, label string, p RadioProps) ui.Element {
	palette := ui.NewMemo(theme.TokensOf)
	tk := palette.Peek()
	size := p.Size
	if size <= 0 {
		size = 16
	}
	row := ui.RadioBase(selected, value).Style(s.Gap(float32(int(size/2))), s.Align(s.Center), s.Cursor(s.CursorPointer)).Unselectable()
	if p.Disabled {
		row.Disabled(true).Style(s.Cursor(s.CursorNotAllowed))
	}
	hovered := ui.NewSignal(false)
	row.OnHover(hovered.Set)
	row.Children(func() {
		circle := ui.Box().Style(s.Width(size), s.Height(size), s.Radius(size/2), s.BorderWidth(1), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), checkboxTransition, s.Dynamic(func() s.Attr {
			tk := palette.Get()
			if p.Disabled {
				return s.Of(s.Background(tk.Fill), s.BorderColor(tk.Fill), s.Opacity(.25))
			}
			if selected.Get() == value {
				return s.Of(s.Background(tk.Primary), s.BorderColor(tk.Primary))
			}
			border := tk.BorderSecondary
			if hovered.Get() {
				border = tk.Border
			}
			return s.Of(s.Background(tk.BgContainer), s.BorderColor(border))
		}))
		circle.Children(func() {
			dot := float32(int(size*.375 + .5))
			initial := float32(0)
			if selected.Peek() == value {
				initial = 1
			}
			scale := ui.NewAnimated(initial, dotIn)
			ui.Watch(func() bool { return selected.Get() == value }, func(on, prev bool) {
				if on {
					scale.Animate(1, dotIn)
				} else {
					scale.Animate(0, dotOut)
				}
			})
			side := func() float32 { return scale.Get() * dot }
			ui.Box().Style(s.Width(side), s.Height(side), s.Radius(dot/2), s.Background(tk.PrimaryForeground))
		})
		if label != "" {
			ui.Text(label).Style(s.SingleLine(true))
		}
	})
	return row
}

// RadioGroup holds the radios fn builds as one choice: Tab stops at the chosen one and the arrows
// choose among them.
func RadioGroup(p RadioGroupProps, fn func()) ui.Element {
	gap := p.Gap
	if gap == 0 {
		gap = 12
	}
	g := ui.RadioGroup(fn).Style(s.Gap(gap))
	if !p.Vertical {
		g.Style(s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.Center))
	}
	return g
}
