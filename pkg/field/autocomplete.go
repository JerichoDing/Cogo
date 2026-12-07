package field

import (
	"strings"

	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type AutoCompleteOption struct {
	// Value is what choosing the option writes into the field.
	Value string
	// Label shows in the popup instead of the value.
	Label string
	// Disabled dims the option and keeps it from being chosen.
	Disabled bool
}

type AutoCompleteProps struct {
	// Options are the suggestions; those whose value or label holds what was typed show.
	Options []AutoCompleteOption
	// EmptyText shows in the popup when no option matches; the popup closes without it.
	EmptyText string
	// Placeholder shows while the field is empty.
	Placeholder string
	// Prefix shows an icon before the text.
	Prefix *ui.SVG
	// Variant picks the surface, as Input's.
	Variant InputVariant
	// Size sets the height (24, 32 or 40), padding and font size, as Input's.
	Size theme.Size
}

// AutoComplete is an Input that suggests p.Options below it as the user types, matching what was
// typed, and writes the one chosen into value. It returns the text input.
func AutoComplete(value *ui.Signal[string], p AutoCompleteProps) *ui.TextInputElement {
	tk := theme.SurfaceTokens()
	root := fieldRow(tk, p.Size).Style(s.Gap(8))
	var input *ui.TextInputElement
	root.Children(func() {
		affix(tk, p.Prefix)
		cb := ui.ComboboxBase(value)
		input = cb.Input.Placeholder(p.Placeholder)
		input.Style(s.Grow(1), s.MinWidth(0), s.PlaceholderColor(tk.TextPlaceholder)).FocusRing(false)
		cb.Popup(func(panel ui.Element) {
			field, at := root.Bounds(), input.Bounds()
			panel.Style(s.Translate(field.X-at.X, 0), s.Padding(4), s.Radius(tk.BorderRadius), s.MinWidth(field.W), s.MaxHeight(256), s.Background(tk.BgElevated), motion.Popup())
			tk.Elevate(panel, theme.BoxShadowSecondary)
			panel.Children(func() {
				ui.Dynamic(func() {
					q := strings.ToLower(strings.TrimSpace(cb.Filter()))
					for _, o := range p.Options {
						if q == "" || strings.Contains(strings.ToLower(o.Value), q) || strings.Contains(strings.ToLower(o.Label), q) {
							completeOption(tk, cb, o)
						}
					}
				})
				if p.EmptyText != "" {
					cb.Empty(func() { ui.Text(p.EmptyText).Style(s.FontSize(14), s.TextColor(tk.TextTertiary), s.Padding(6, 12)) })
				}
			})
		})
	})
	styleField(root, p.Variant, nil, input.Focused)
	return input
}

func completeOption(tk *theme.Tokens, cb *ui.ComboboxParts, o AutoCompleteOption) {
	item := cb.Item(o.Value).Disabled(o.Disabled).Style(s.Padding(6, 12), s.MinHeight(32), s.Align(s.Center), s.Radius(tk.BorderRadiusSM), s.AlignSelf(s.Stretch), s.FontSize(14), s.TextColor(tk.Text), optionTransition)
	switch {
	case o.Disabled:
		item.Style(s.TextColor(tk.TextDisabled), s.Cursor(s.CursorNotAllowed))

	default:
		item.Style(s.Cursor(s.CursorPointer), s.Checked(s.Background(tk.FillTertiary)))
	}
	label := o.Label
	if label == "" {
		label = o.Value
	}
	item.Children(func() { ui.Text(label).Style(s.Grow(1), s.SingleLine(true)) })
}
