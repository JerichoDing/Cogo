package display

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type AccordionVariant int

const (
	AccordionBorderless AccordionVariant = iota
	AccordionFilled
	AccordionOutlined
)

type AccordionIndicator int

const (
	AccordionIndicatorStart AccordionIndicator = iota
	AccordionIndicatorEnd
	AccordionIndicatorNone
)

type AccordionItem struct {
	// Key names the section in the open map and to the panel function.
	Key string
	// Title labels the section's header.
	Title string
	// Disabled keeps the section from opening or closing.
	Disabled bool
}

type AccordionProps struct {
	// Items are the sections, in order.
	Items []AccordionItem
	// Variant picks the look: Borderless shows the headers on hover only, Filled tints them,
	// Outlined draws a border around the sections and dividers between them.
	Variant AccordionVariant
	// Single keeps one section open: opening one closes the others.
	Single bool
	// Indicator places the arrow before the title, turning right to down, or after it, turning
	// down to up, or hides it.
	Indicator AccordionIndicator
	// Gap is the space between sections.
	Gap float32
}

// Accordion binds the expanded sections to open; a single-select accordion
// replaces the set when a different section opens.
func Accordion(open *ui.Set[string], p AccordionProps, panel func(string)) ui.Element {
	tk := theme.SurfaceTokens()
	acc := ui.AccordionBase()
	root := acc.Root.Style(s.Width(s.Fill), s.Gap(p.Gap))
	if p.Variant == AccordionOutlined {
		root.Style(s.BorderWidth(1), s.BorderColor(func() s.Color { return theme.TokensOf().BorderSecondary }), s.Radius(tk.BorderRadiusLG), s.Overflow(s.Clip))
	}
	root.Children(func() {
		for i, it := range p.Items {
			if i > 0 && p.Variant == AccordionOutlined {
				ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(func() s.Color { return theme.TokensOf().BorderSecondary }))
			}
			expanded := ui.NewSignal(false)
			ui.Watch(func() bool { return open.Has(it.Key) }, func(v, _ bool) { expanded.Set(v) })
			item := acc.Item(expanded)
			trigger := item.Trigger.Label(it.Title).Disabled(it.Disabled).Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.FontSize(14), s.TextColor(func() s.Color { return theme.TokensOf().Text }), s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				return s.Of(s.Hover(s.Background(tk.FillTertiary)), s.Disabled(s.TextColor(tk.TextDisabled), s.Cursor(s.CursorNotAllowed)))
			}))
			trigger.OnChange(func() {
				if expanded.Peek() && p.Single {
					open.Replace(it.Key)
				} else {
					open.Set(it.Key, expanded.Peek())
				}
			})
			switch p.Variant {
			case AccordionFilled:
				trigger.Style(s.Padding(8, 16), s.Radius(tk.BorderRadius), s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					return s.Of(s.Background(tk.FillTertiary), s.Hover(s.Background(tk.FillSecondary)))
				}))
			case AccordionOutlined:
				trigger.Style(s.Dynamic(func() s.Attr {
					if expanded.Get() {
						return s.Padding(12, 16, 8, 16)
					}
					return s.Padding(12, 16)
				}))
			default:
				trigger.Style(s.Padding(8), s.Margin(0, -8), s.Radius(tk.BorderRadius))
			}
			trigger.Children(func() {
				icon := func(g *ui.SVG, angle float32) {
					ui.Icon(g).Style(s.FontSize(16), s.TextColor(func() s.Color { return theme.TokensOf().TextDescription }), s.NoShrink(true), s.Rotate(func() float32 {
						if expanded.Get() {
							return angle
						}
						return 0
					}), ui.Animate(&ui.Transition{Pose: true, Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}}))
				}
				if p.Indicator == AccordionIndicatorStart {
					icon(lucide.ChevronRight(), 90)
				}
				ui.Text(it.Title).Style(s.Grow(1), s.MinWidth(0))
				if p.Indicator == AccordionIndicatorEnd {
					icon(lucide.ChevronDown(), 180)
				}
			})
			item.Panel(func(content ui.Element) {
				indent := float32(0)
				if p.Indicator == AccordionIndicatorStart {
					indent = 24
				}
				switch p.Variant {
				case AccordionOutlined:
					content.Style(s.Padding(4, 16, 14, 16+indent))
				case AccordionFilled:
					content.Style(s.Padding(8, 16, 12, max(indent, 16)))
				default:
					content.Style(s.Padding(0, 0, 12, indent))
				}
				content.Style(s.FontSize(14), s.LineHeight(1.6), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOut}}), s.Enter(s.Collapse(true), s.Opacity(0)), s.Exit(s.Collapse(true), s.Opacity(0)))
				panel(it.Key)
			})
		}
	})
	return root
}
