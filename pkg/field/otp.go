package field

import (
	"unicode"
	"unicode/utf8"

	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type InputOTPProps struct {
	// Length is how many characters the code has: 6 when zero.
	Length int
	// Alphanumeric takes letters as well as digits.
	Alphanumeric bool
	// Variant picks the cells' surface, as Input's.
	Variant InputVariant
	// Size sets the cells' height (24, 32 or 40) and font size, as Input's.
	Size theme.Size
	// OnComplete runs with the code once all of its characters are in.
	OnComplete func(code string)
}

// InputOTP edits a one-time code in a row of cells, one character each, which typing fills from the
// first and Backspace empties from the last. It returns the text input behind the cells.
func InputOTP(value *ui.Signal[string], p InputOTPProps) ui.Element {
	tk := theme.SurfaceTokens()
	n := p.Length
	if n <= 0 {
		n = 6
	}
	last := ""
	initialized := false
	ui.Watch(value.Get, func(text, prev string) {
		var filtered []rune
		for _, r := range text {
			if len(filtered) < n && (unicode.IsDigit(r) || p.Alphanumeric && unicode.IsLetter(r)) {
				filtered = append(filtered, r)
			}
		}
		code := string(filtered)
		if text != code {
			value.Set(code)
		}
		changed := code != last
		last = code
		if initialized && changed && len(filtered) == n && p.OnComplete != nil {
			p.OnComplete(code)
		}
		initialized = true
	})
	root := ui.Row().Style(s.Gap(8), s.Align(s.Center), s.AlignSelf(s.Start), s.NoShrink(true))
	var input ui.Element
	root.Children(func() {
		field := ui.TextInputBase(value)
		input = field.Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Opacity(0)).FocusRing(false)
		for i := range n {
			cell := fieldRow(tk, p.Size).Style(s.Width(32), s.Padding(0), s.Justify(s.Center)).IgnoreInput(true)
			styleField(cell, p.Variant, nil, func() bool { return field.Focused() && i == min(n-1, utf8.RuneCountInString(value.Get())) })
			cell.Children(func() {
				ui.Text(func() string {
					r := []rune(value.Get())
					if i < len(r) {
						return string(r[i])
					}
					return ""
				}).Style(s.FontFeatures("tnum"))
			})
		}
	})
	return input
}
