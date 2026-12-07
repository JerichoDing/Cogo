package field

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type InputVariant int

const (
	InputOutlined InputVariant = iota
	InputFilled
	InputBorderless
)

type InputProps struct {
	// Variant picks the surface: Outlined sits on the container with a border, Filled uses a
	// neutral fill, Borderless has neither.
	Variant InputVariant
	// Size sets the height (24, 32 or 40), padding, font size and corner radius.
	Size theme.Size
	// Placeholder shows while the input is empty.
	Placeholder string
	// Prefix shows an icon before the text.
	Prefix *ui.SVG
	// Suffix shows an icon after the text.
	Suffix *ui.SVG
	// Invalid draws the error border, and the error ring while focused.
	Invalid bool
	// InvalidWhen reacts to validation state while the field is mounted.
	InvalidWhen func() bool
}

type TextAreaProps struct {
	// Variant picks the surface, as Input's.
	Variant InputVariant
	// Placeholder shows while the text area is empty.
	Placeholder string
	// MinRows is the height in lines when empty; 0 is 2.
	MinRows int
	// MaxRows is how many lines it grows to before it scrolls; 0 is 8.
	MaxRows int
	// Invalid draws the error border, and the error ring while focused.
	Invalid bool
	// InvalidWhen reacts to validation state while the field is mounted.
	InvalidWhen func() bool
}

var fieldTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}, Colors: true, Shadow: true})

func Input(value *ui.Signal[string], p InputProps) *ui.TextInputElement {
	tk := theme.SurfaceTokens()
	root := fieldRow(tk, p.Size).Style(s.Gap(8), s.AlignSelf(s.Stretch))
	var input *ui.TextInputElement
	root.Children(func() {
		affix(tk, p.Prefix)
		input = ui.TextInputBase(value).Placeholder(p.Placeholder)
		input.Style(s.Grow(1), s.Width(80), s.MinWidth(0), s.PlaceholderColor(tk.TextPlaceholder)).FocusRing(false)
		affix(tk, p.Suffix)
	})
	invalid := func() bool { return p.Invalid || p.InvalidWhen != nil && p.InvalidWhen() }
	input.Invalid(invalid)
	styleField(root, p.Variant, invalid, nil)
	return input
}

func TextArea(value *ui.Signal[string], p TextAreaProps) *ui.TextAreaElement {
	tk := theme.SurfaceTokens()
	minRows, maxRows := p.MinRows, p.MaxRows
	if minRows <= 0 {
		minRows = 2
	}
	if maxRows <= 0 {
		maxRows = 8
	}
	root := ui.Column().Style(s.AlignSelf(s.Stretch), s.MinWidth(100), s.Padding(8, 12), s.Radius(tk.BorderRadius), s.FontSize(14), s.TextColor(tk.Text), s.Cursor(s.CursorText), fieldTransition)
	var el *ui.TextAreaElement
	root.Children(func() {
		el = ui.TextAreaBase(value).Lines(minRows, maxRows).Placeholder(p.Placeholder)
		el.Style(s.PlaceholderColor(tk.TextPlaceholder)).FocusRing(false)
	})
	invalid := func() bool { return p.Invalid || p.InvalidWhen != nil && p.InvalidWhen() }
	el.Invalid(invalid)
	styleField(root, p.Variant, invalid, nil)
	return el
}

func affix(tk *theme.Tokens, svg *ui.SVG) {
	if svg != nil {
		ui.Icon(svg).Style(s.TextColor(tk.TextTertiary))
	}
}

func styleField(root ui.Element, v InputVariant, invalid, focused func() bool) {
	palette := ui.NewMemo(theme.TokensOf)
	root.Style(s.Dynamic(func() s.Attr {
		tk := palette.Get()
		bg, border, hoverBg, hoverBorder := tk.BgContainer, tk.BorderSecondary, tk.BgContainer, tk.Border
		switch v {
		case InputFilled:
			bg, hoverBg, border, hoverBorder = tk.FillTertiary, tk.FillSecondary, s.Transparent, s.Transparent
		case InputBorderless:
			bg, hoverBg, border, hoverBorder = s.Transparent, s.Transparent, s.Transparent, s.Transparent
		}
		focusBorder, ring := border, s.Transparent
		if v == InputOutlined {
			focusBorder, ring = tk.Info, tk.Info.Alpha(0.2)
		}
		if invalid != nil && invalid() {
			border, hoverBorder, focusBorder, ring = tk.Error, tk.Error, tk.Error, tk.ErrorBg
		}
		focus := s.Of(s.BorderColor(focusBorder), s.Shadow(s.BoxShadow{Spread: 2, Color: ring}))
		if focused != nil && focused() {
			return s.Of(s.Background(bg), s.BorderWidth(1), focus)
		}
		return s.Of(s.Background(bg), s.BorderWidth(1), s.BorderColor(border), s.Hover(s.Background(hoverBg), s.BorderColor(hoverBorder)), s.FocusWithin(focus))
	}))
}

func fieldRow(tk *theme.Tokens, size theme.Size) ui.Element {
	return styleFieldRow(ui.Row(), tk, size)
}

func styleFieldRow(e ui.Element, tk *theme.Tokens, size theme.Size) ui.Element {
	minHeight, fontSize, radius, padding := float32(32), float32(14), tk.BorderRadius, float32(12)
	switch size {
	case theme.Small:
		minHeight, fontSize, radius, padding = 24, 12, tk.BorderRadiusSM, 8
	case theme.Large:
		minHeight, fontSize, radius = 40, 16, tk.BorderRadiusLG
	}
	return e.Style(s.MinHeight(minHeight), s.PaddingX(padding), s.Radius(radius), s.Align(s.Center), s.FontSize(fontSize), s.TextColor(tk.Text), s.Cursor(s.CursorText), fieldTransition)
}
