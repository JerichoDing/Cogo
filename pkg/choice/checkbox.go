package choice

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type CheckboxShape int

const (
	CheckboxSquare CheckboxShape = iota
	CheckboxCircle
)

type CheckboxProps struct {
	// Indeterminate shows a dash instead of a check, for a box over a partly checked group.
	Indeterminate bool
	// IndeterminateWhen follows the partial selection of a group of values.
	IndeterminateWhen func() bool
	// Shape rounds the box: CheckboxSquare has 4 DIP corners, CheckboxCircle is round.
	Shape CheckboxShape
	// Size is the box's side in DIPs; 0 is 16.
	Size float32
}

var (
	checkGlyph = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
	dashGlyph  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/></svg>`))

	checkboxTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.215, 0.61, 0.355, 1)}, Colors: true})
)

func Checkbox(checked *ui.Signal[bool], label string, p CheckboxProps) ui.Element {
	palette := ui.NewMemo(theme.TokensOf)
	tk := palette.Peek()
	size := p.Size
	if size <= 0 {
		size = 16
	}

	mixed := ui.NewSignal(p.Indeterminate)
	isMixed := func() bool {
		if p.IndeterminateWhen != nil {
			return p.IndeterminateWhen()
		}
		return mixed.Get()
	}
	row := ui.CheckboxBase(checked).AccessMixed(isMixed).Style(s.Gap(8), s.Cursor(s.CursorPointer))
	row.OnChange(func() { mixed.Set(false) })
	hovered := ui.NewSignal(false)
	row.OnHover(hovered.Set)
	radius := float32(4)
	glyphScale := float32(0.75)
	if p.Shape == CheckboxCircle {
		radius, glyphScale = size/2, 0.66
	}

	row.Children(func() {
		box := ui.Box().Style(s.Width(size), s.Height(size), s.Radius(radius), s.BorderWidth(1), s.Dynamic(func() s.Attr {
			tk := palette.Get()
			if isMixed() || checked.Get() {
				return s.Of(s.BorderColor(tk.Primary), s.Background(tk.Primary))
			}
			border := tk.BorderSecondary
			if hovered.Get() {
				border = tk.Border
			}
			return s.Of(s.BorderColor(border), s.Background(tk.BgContainer))
		}), s.TextColor(tk.PrimaryForeground), s.Align(s.Center), s.Justify(s.Center), checkboxTransition)
		box.Children(func() {
			ui.Show(isMixed, func() { ui.Icon(dashGlyph).Style(s.FontSize(size * glyphScale)) }, func() { ui.Show(checked, func() { ui.Icon(checkGlyph).Style(s.FontSize(size * glyphScale)) }) })
		})
		if label != "" {
			ui.Text(label).Style(s.SingleLine(true))
		}
	})
	return row
}
