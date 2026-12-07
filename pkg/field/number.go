package field

import (
	"math"
	"strconv"
	"strings"

	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type InputNumberProps struct {
	// Min and Max bound the value; equal, as both zero, they leave it unbounded.
	Min, Max float64
	// Step is how far the arrows, Up and Down move the value: 1 when zero.
	Step float64
	// Precision fixes the digits shown after the point; 0 shows as many as the value has.
	Precision int
	// NoControls hides the up and down arrows at the end.
	NoControls bool
	// Placeholder shows while the field is empty.
	Placeholder string
	// Variant picks the surface, as Input's.
	Variant InputVariant
	// Size sets the height (24, 32 or 40), padding and font size, as Input's.
	Size theme.Size
}

// InputNumber edits value as a number: typed text takes effect on Enter or when the field loses
// the focus, clamped to the bounds, and the arrows at the end, Up and Down step it. It returns the
// text input.
func InputNumber(value *ui.Signal[float64], p InputNumberProps) *ui.TextInputElement {
	tk := theme.SurfaceTokens()
	step := p.Step
	if step <= 0 {
		step = 1
	}
	format := func(v float64) string {
		if p.Precision > 0 {
			return strconv.FormatFloat(v, 'f', p.Precision, 64)
		}
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	clamp := func(v float64) float64 {
		if p.Min != p.Max {
			v = math.Min(math.Max(v, p.Min), p.Max)
		}
		if p.Precision > 0 {
			k := math.Pow(10, float64(p.Precision))
			v = math.Round(v*k) / k
		}
		return v
	}
	draft := ui.NewSignal(format(value.Peek()))
	ui.Watch(value.Get, func(v, _ float64) { draft.Set(format(v)) })
	commit := func() {
		if n, err := strconv.ParseFloat(strings.TrimSpace(draft.Peek()), 64); err == nil {
			value.Set(clamp(n))
		}
		draft.Set(format(value.Peek()))
	}
	bump := func(n float64) {
		commit()
		value.Set(clamp(value.Peek() + n))
		draft.Set(format(value.Peek()))
	}
	root := fieldRow(tk, p.Size).Style(s.Gap(8))
	var input *ui.TextInputElement
	root.Children(func() {
		input = ui.TextInputBase(draft).Placeholder(p.Placeholder).OnSubmit(commit)
		input.Style(s.Grow(1), s.MinWidth(0), s.PlaceholderColor(tk.TextPlaceholder), s.FontFeatures("tnum")).FocusRing(false).OnFocus(func(f bool) {
			if !f {
				commit()
			}
		}).OnKey(func(ev ui.KeyEvent) bool {
			switch ev.Key {
			case ui.KeyUp:
				bump(step)
			case ui.KeyDown:
				bump(-step)
			default:
				return false
			}
			return true
		})
		if !p.NoControls {
			ui.Column().Style(s.NoShrink(true), s.Margin(0, -6, 0, 0)).Children(func() {
				numberControl(tk, p.Size, lucide.ChevronUp(), l10n.Text("numberIncrease")).OnClick(func() { bump(step) })
				numberControl(tk, p.Size, lucide.ChevronDown(), l10n.Text("numberDecrease")).OnClick(func() { bump(-step) })
			})
		}
	})
	styleField(root, p.Variant, nil, nil)
	return input
}

func numberControl(tk *theme.Tokens, size theme.Size, glyph *ui.SVG, label string) ui.Element {
	w, h, icon, radius := float32(20), float32(13), float32(12), float32(4)
	switch size {
	case theme.Small:
		w, h, icon, radius = 16, 10, 10, 3
	case theme.Large:
		w, h, icon = 22, 15, 13
	}
	b := ui.ButtonBase().Key(label).Label(label).Style(s.Width(w), s.Height(h), s.Radius(radius), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.TextColor(tk.TextTertiary), optionTransition)
	b.Style(s.Hover(s.Background(tk.FillSecondary), s.TextColor(tk.Text)))
	b.Children(func() { ui.Icon(glyph).Style(s.FontSize(icon)) })
	return b
}

// InputPassword is an Input that hides what it holds, with an eye button at the end that shows
// it. It returns the text input.
func InputPassword(value *ui.Signal[string], p InputProps) *ui.TextInputElement {
	tk := theme.SurfaceTokens()
	root := fieldRow(tk, p.Size).Style(s.Gap(8))
	visible := ui.NewSignal(false)
	var input *ui.TextInputElement
	root.Children(func() {
		affix(tk, p.Prefix)
		input = ui.TextInputBase(value).Placeholder(p.Placeholder).Password(func() bool { return !visible.Get() })
		input.Style(s.Grow(1), s.MinWidth(0), s.PlaceholderColor(tk.TextPlaceholder)).FocusRing(false)
		affix(tk, p.Suffix)
		b := ui.ButtonBase().Style(s.Width(20), s.Height(20), s.Cursor(s.CursorPointer), s.TextColor(tk.TextTertiary)).OnClick(func() { visible.Set(!visible.Peek()) })
		b.Children(func() {
			ui.Dynamic(func() {
				icon, title := lucide.EyeOff(), l10n.Text("showPassword")
				if visible.Get() {
					icon, title = lucide.Eye(), l10n.Text("hidePassword")
				}
				b.Label(title)
				ui.Icon(icon).Style(s.FontSize(16))
			})
		})
	})
	invalid := func() bool { return p.Invalid || p.InvalidWhen != nil && p.InvalidWhen() }
	input.Invalid(invalid)
	styleField(root, p.Variant, invalid, nil)
	return input
}
