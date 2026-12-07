package choice

import (
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ImageSelectItem[T comparable] struct {
	// Value is what choosing the option stores.
	Value T
	// Label is the text under the picture, which also names the option.
	Label string
	// Image is the option's picture, covering its frame.
	Image ui.ImageSource
	// Icon shows before the Label.
	Icon func() *ui.SVG
}

type ImageSelectProps[T comparable] struct {
	// Options are the choices, in a row.
	Options []ImageSelectItem[T]
	// Width is a picture's width in DIPs: 144 when zero.
	Width float32
	// Height is a picture's height in DIPs: 86 when zero.
	Height float32
}

// ImageSelect chooses one of p.Options into value from a row of pictures with labels, as a theme
// or layout picker; the chosen picture shows a ring and the arrows move among them.
func ImageSelect[T comparable](value *ui.Signal[T], p ImageSelectProps[T]) ui.Element {
	tk := theme.SurfaceTokens()
	w, h := p.Width, p.Height
	if w <= 0 {
		w = 144
	}
	if h <= 0 {
		h = 86
	}
	return ui.RadioGroup(func() {
		for i, it := range p.Options {
			b := ui.RadioBase(value, it.Value).Key(i).Label(it.Label).Style(s.Direction(s.Vertical), s.Align(s.Center), s.Gap(4), s.Cursor(s.CursorPointer)).Unselectable()
			hover := ui.NewSignal(false)
			b.OnHover(hover.Set)
			b.Style(s.TextColor(tk.TextDescription), s.Checked(s.TextColor(tk.Text)), checkboxTransition)
			b.Children(func() {
				frame := ui.Box().Style(s.Width(w), s.Height(h), s.Radius(tk.BorderRadius), s.Overflow(s.Clip), checkboxTransition, s.Dynamic(func() s.Attr {
					chosen := value.Get() == it.Value
					if hover.Get() {
						bg := tk.FillSecondary
						if chosen {
							bg = tk.Fill
						}
						return s.Of(s.Background(bg), s.Shadow(s.BoxShadow{Spread: 2, Color: tk.Text}))
					}
					if chosen {
						return s.Of(s.Background(tk.FillSecondary), s.Shadow(s.BoxShadow{Spread: 2, Color: tk.TextTertiary}))
					}
					return s.Background(tk.FillTertiary)
				}))
				frame.Children(func() {
					if it.Image != nil {
						ui.Image(func() ui.ImageSource { return it.Image }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
					}
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
					if it.Icon != nil {
						ui.Icon(it.Icon()).Style(s.FontSize(14))
					}
					ui.Text(it.Label).Style(s.FontSize(14), s.SingleLine(true))
				})
			})
		}
	}).Style(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(16))
}
