package field

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type SelectOption struct {
	// Value is what choosing the option puts in the selection.
	Value string
	// Label is the option's text, in the popup and in the trigger once chosen.
	Label string
	// Icon shows before the label.
	Icon *ui.SVG
	// Disabled dims the option and keeps it from being chosen.
	Disabled bool
}

type SelectProps struct {
	// Options are the choices, in order.
	Options []SelectOption
	// Placeholder shows in the trigger while nothing is chosen.
	Placeholder string
	// Variant picks the trigger's surface, as Input's.
	Variant InputVariant
	// Size sets the trigger height (24, 32 or 40), padding and font size.
	Size theme.Size
	// Disabled keeps the select from opening.
	Disabled bool
}

var (
	optionTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}, Colors: true})
	arrowTurn        = ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}
)

// Select chooses one of p.Options into selected from a popup below its trigger. The arrows open
// it and move among the options, Enter or Space chooses one and Escape closes it. It returns the
// trigger.
func Select(selected *ui.Signal[string], p SelectProps) ui.Element {
	tk := theme.SurfaceTokens()
	minHeight, fontSize, radius, padX, padY := float32(32), float32(14), tk.BorderRadius, float32(11), float32(4)
	switch p.Size {
	case theme.Small:
		minHeight, fontSize, radius, padX, padY = 24, 12, tk.BorderRadiusSM, 8, 0
	case theme.Large:
		minHeight, fontSize, radius, padX, padY = 40, 16, tk.BorderRadiusLG, 12, 6
	}
	sel := ui.SelectBase(selected)
	tr := sel.Trigger.Style(s.MinHeight(minHeight), s.Padding(padY, padX), s.Gap(8), s.Radius(radius), s.FontSize(fontSize), s.Align(s.Center), s.TextColor(tk.Text), s.Cursor(s.CursorPointer)).Unselectable().Style(fieldTransition)
	if p.Disabled {
		tr.Disabled(true).Style(s.Cursor(s.CursorNotAllowed), s.TextColor(tk.TextDisabled))
	}
	styleField(tr, p.Variant, nil, sel.Open)

	tr.Children(func() {
		ui.Dynamic(func() {
			var current *SelectOption
			for i := range p.Options {
				if p.Options[i].Value == selected.Get() {
					current = &p.Options[i]
				}
			}
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
				switch {
				case current != nil:
					if current.Icon != nil {
						ui.Icon(current.Icon).Style(s.TextColor(tk.TextSecondary))
					}
					ui.Text(current.Label).Style(s.SingleLine(true))
				default:
					ui.Text(p.Placeholder).Style(s.TextColor(tk.TextPlaceholder), s.SingleLine(true))
				}
			})
		})
		ui.Icon(lucide.ChevronDown()).Style(s.FontSize(16), s.TextColor(tk.TextSecondary), s.NoShrink(true), s.Dynamic(func() s.Attr {
			if sel.Open() {
				return s.Rotate(180)
			}
			return s.Rotate(0)
		}), ui.Animate(&ui.Transition{Animation: arrowTurn, Pose: true}))
	})

	sel.Popup(func(panel ui.Element) {
		width := tr.Bounds().W
		panel.Style(s.Margin(4, 0, 0, 0), s.Padding(4), s.Radius(tk.BorderRadius), s.MinWidth(width), s.MaxHeight(256), s.Background(tk.BgElevated), motion.Popup())
		tk.Elevate(panel, theme.BoxShadowSecondary)
		panel.Style(s.Overflow(s.Scroll)).Children(func() {
			for _, o := range p.Options {
				selectOption(tk, sel, o, selected)
			}
		})
	})
	return tr
}

func selectOption(tk *theme.Tokens, sel *ui.SelectParts[string], o SelectOption, selected *ui.Signal[string]) {
	item := sel.Item(o.Value).Label(o.Label).Disabled(o.Disabled).Style(s.Padding(6, 12), s.MinHeight(32), s.Gap(8), s.Align(s.Center), s.Radius(tk.BorderRadiusSM), s.AlignSelf(s.Stretch), s.FontSize(14), s.TextColor(tk.Text), optionTransition)
	if o.Value == selected.Peek() {
		item.ScrollIntoView(ui.ScrollIntoViewOptions{})
	}
	switch {
	case o.Disabled:
		item.Style(s.TextColor(tk.TextDisabled), s.Cursor(s.CursorNotAllowed))

	default:
		item.Style(s.Cursor(s.CursorPointer), s.Checked(s.Background(tk.FillTertiary)))
	}
	item.Children(func() {
		if o.Icon != nil {
			ui.Icon(o.Icon).Style(s.FontSize(14), s.TextColor(tk.TextSecondary))
		}
		ui.Text(o.Label).Style(s.Grow(1), s.SingleLine(true))
		ui.Show(func() bool { return o.Value == selected.Get() }, func() {
			ui.Icon(lucide.Check()).Style(s.FontSize(14), s.TextColor(tk.Primary), s.Margin(0, 0, 0, 8))
		})
	})
}
