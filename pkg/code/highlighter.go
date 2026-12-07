package code

import (
	"strings"
	"time"

	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Variant int

const (
	// Filled sits on a light fill.
	Filled Variant = iota
	// Outlined draws a border instead.
	Outlined
	// Borderless shows only the code.
	Borderless
)

type HighlighterProps struct {
	// Language is the code's language, by name, alias or extension ("go", "ts", "tsx"); code of a
	// language mygo's editor does not know shows plain.
	Language string
	// Variant picks the surface.
	Variant Variant
	// NoCopy leaves out the copy button.
	NoCopy bool
	// HideLanguage leaves out the language: the tag the pointer brings up, or the header's name.
	HideLanguage bool
	// Wrap wraps long lines rather than scrolling them sideways.
	Wrap bool
	// Shadow lifts the block with a soft shadow.
	Shadow bool
	// FullFeatured adds a header with the language or FileName, the actions and a toggle that
	// collapses the code.
	FullFeatured bool
	// FileName replaces the language's name in the full-featured header.
	FileName string
	// DefaultCollapsed starts a full-featured block collapsed.
	DefaultCollapsed bool
	// Actions builds more buttons before the copy button, as a Run or a Download.
	Actions func()
	// FontSize is the code's size in DIPs: 12 when zero.
	FontSize float32
}

var chromeFade = ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOut}

// Highlighter shows src, trimmed of blank lines around it, highlighted in Cogo's code colors. The
// copy button and the language show while the pointer is over the block.
func Highlighter(src string, p HighlighterProps) ui.Element {
	tk := theme.SurfaceTokens()
	src = strings.TrimRight(strings.TrimLeft(src, "\r\n"), " \t\r\n")

	root := ui.Column().Style(s.AlignSelf(s.Stretch), s.Radius(tk.BorderRadius), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(groupLabel(p.Language))
	switch p.Variant {
	case Filled:
		root.Style(s.Background(tk.FillQuaternary))
	case Outlined:
		root.Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary))
	}
	if p.Shadow {
		tk.Elevate(root, theme.BoxShadowSecondary)
	}

	spans := func() []ui.Span { return Spans(Theme(theme.TokensOf()), p.Language, src) }
	if p.FullFeatured {
		fullFeatured(root, src, spans, p, tk)
		return root
	}
	hovered := ui.NewSignal(false)
	root.OnHover(hovered.Set)
	opacity := ui.AnimateTo(func() float32 {
		if hovered.Get() || root.FocusWithin() {
			return 1
		}
		return 0
	}, chromeFade)
	root.Children(func() {
		body(spans, p.Wrap, p.FontSize)
		if !p.NoCopy || p.Actions != nil {
			ui.Row().Style(s.Position(s.Absolute), s.Top(8), s.Right(8), s.Gap(4), s.Align(s.Center), s.Opacity(opacity.Get)).Children(func() {
				actions(src, p)
			})
		}
		if !p.HideLanguage && p.Language != "" {
			display.Tag(LanguageName(p.Language), display.TagProps{}).Style(s.Position(s.Absolute), s.Bottom(8), s.Right(8), s.Font("monospace"), s.TextColor(tk.TextSecondary), s.Background(tk.FillQuaternary), s.Opacity(opacity.Get))
		}
	})
	return root
}

func actions(src string, p HighlighterProps) {
	if p.Actions != nil {
		p.Actions()
	}
	if !p.NoCopy {
		action.CopyButton(src, action.CopyButtonProps{Size: theme.Small})
	}
}

func groupLabel(lang string) string {
	if lang == "" {
		return l10n.Text("code")
	}
	return l10n.Format("codeLanguage", map[string]any{"language": LanguageName(lang)})
}

func fontSize(size float32) float32 {
	if size <= 0 {
		return 12
	}
	return size
}

func body(spans func() []ui.Span, wrap bool, size float32) ui.Element {
	var outer ui.Element
	if wrap {
		outer = ui.Column()
	} else {
		outer = ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX))
	}
	outer.Style(s.AlignSelf(s.Stretch)).Direction(ui.LeftToRight).Style(s.Font("monospace"), s.FontSize(fontSize(size)), s.LineHeight(1.8), s.TabSize(4))
	return outer.Children(func() {
		inner := ui.Column().Style(s.Padding(16))
		if !wrap {
			inner.Style(s.NoShrink(true))
		}
		inner.Children(func() {
			text := ui.Spans(spans)
			if !wrap {
				text.Style(s.NoWrap(true))
			}
		})
	})
}

func fullFeatured(root ui.Element, src string, spans func() []ui.Span, p HighlighterProps, tk *theme.Tokens) {
	open := ui.NewSignal(!p.DefaultCollapsed)
	name := p.FileName
	if name == "" {
		name = LanguageName(p.Language)
	}
	root.Children(func() {
		var col *ui.CollapsibleParts
		head := ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Padding(4), s.AlignSelf(s.Stretch))
		if p.Variant == Borderless {
			head.Style(s.PaddingX(0))
		}
		head.Children(func() {
			col = ui.CollapsibleBase(open)
			col.Trigger.Style(s.Direction(s.Horizontal), s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch), s.Align(s.Center), s.PaddingX(8), s.Cursor(s.CursorPointer)).Label(name).Children(func() {
				if !p.HideLanguage {
					ui.Text(name).Style(s.FontSize(13), s.SingleLine(true), s.TextColor(tk.Text))
				}
			})
			actions(src, p)
			ui.DynamicOn(open.Get, func(isOpen bool) {
				chevron, label := lucide.ChevronDown(), l10n.Text("collapse")
				if !isOpen {
					chevron, label = lucide.ChevronRight(), l10n.Text("expand")
				}
				action.ActionIcon(chevron, action.ActionIconProps{Size: theme.Small}).Label(label).OnClick(func() { open.Set(!open.Peek()) })
			})
		})
		col.Panel(func(panel ui.Element) {
			panel.Style(s.AlignSelf(s.Stretch), ui.Animate(&ui.Transition{Animation: chromeFade}), s.Enter(s.Collapse(true), s.Opacity(0)), s.Exit(s.Collapse(true), s.Opacity(0)))
			if p.Variant != Borderless {
				panel.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(tk.FillQuaternary))
			}
			panel.Children(func() { body(spans, p.Wrap, p.FontSize) })
		})
	})
}
